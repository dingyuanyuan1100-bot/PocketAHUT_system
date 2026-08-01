package application

import (
	"context"
	"fmt"
	"time"

	"github.com/domye/campus/pkg/gopool"
	"github.com/domye/campus/pkg/logger"
	userDB "github.com/domye/campus/storage/database/user"
)

// dispatchDue 连续弹出所有已到期任务，避免多个任务同一时间到期时只处理一个。
// dispatchDue 分批发弹所有已到期任务(每轮不超过 sem 容量)，避免同刻大量到期时无界堆积。
// 剩余到期任务留在堆顶，主循环 timer.Reset(0) 下轮继续。
func (s *Scheduler) dispatchDue(ctx context.Context, now time.Time) {
	for i := 0; i < s.semCap; i++ {
		task := s.popDue(now)
		if task == nil {
			return
		}
		s.dispatch(ctx, task)
	}
}

// dispatch 使用信号量限制并发任务数，并在任务结束后统一更新 runtime 与重新入队。
// 支持并发调用；通过 wg 跟踪在途任务供优雅关闭等待。
func (s *Scheduler) dispatch(ctx context.Context, task *schedulerTask) {
	s.wg.Add(1)
	gopool.Go(func() {
		defer s.wg.Done()
		s.sem <- struct{}{}
		defer func() { <-s.sem }()

		logger.SysLog(fmt.Sprintf("定时调度器: dispatch task_config_id=%d user=%d type=%s", task.schedule.TaskConfigID, task.schedule.UserID, task.schedule.TaskType))
		runErr := s.executeTask(ctx, task.schedule)
		s.finishTask(ctx, task, runErr == nil, runErr)
	})
}

// maybeAutoDisable 连续失败达阈值时禁用任务并移出队列；返回 true 表示已处理(调用方无需继续入队)。
func (s *Scheduler) maybeAutoDisable(ctx context.Context, task *schedulerTask) bool {
	disableCount := s.disableCountFor(task.schedule.TaskType)
	// 配置为 0 表示不启用自动禁用
	if disableCount <= 0 {
		return false
	}
	// FailCount 在下方统一递增；此处用“本次失败后”的计数值判断
	nextFailCount := task.schedule.FailCount + 1
	if nextFailCount < disableCount {
		return false
	}

	if err := s.userTaskConfigRepo.DisableTaskConfig(ctx, task.schedule.TaskConfigID); err != nil {
		logger.SysError(fmt.Sprintf("定时调度器: 自动禁用落库失败 task_config_id=%d: %v", task.schedule.TaskConfigID, err))
	}
	// 内存侧始终移除，避免失效任务继续重试；版本号递增使在途旧任务结果被丢弃。
	s.RemoveTask(task.schedule.TaskConfigID)
	logger.SysLog(fmt.Sprintf("定时调度器: 连续失败 %d 次达阈值，已自动禁用 task_config_id=%d user=%d type=%s",
		nextFailCount, task.schedule.TaskConfigID, task.schedule.UserID, task.schedule.TaskType))
	return true
}

// disableCountFor 返回指定任务类型的自动禁用阈值(连续失败次数)，配置为 0 时禁用该特性。
func (s *Scheduler) disableCountFor(taskType string) int {
	switch taskType {
	case userDB.TaskTypeElectricity:
		return s.elecDisableCount
	case userDB.TaskTypeGrade:
		return s.gradeDisableCount
	default:
		return 0
	}
}
// executeTask 根据任务类型匹配具体执行器并执行任务。
func (s *Scheduler) executeTask(ctx context.Context, schedule userDB.UserTaskSchedule) error {
	switch schedule.TaskType {
	case userDB.TaskTypeElectricity:
		return s.executeElectricity(ctx, schedule)
	case userDB.TaskTypeGrade:
		return s.executeGrade(ctx, schedule)
	default:
		return fmt.Errorf("不支持的任务类型: %s", schedule.TaskType)
	}
}

// finishTask 负责落库任务执行结果，并根据最新调度窗口计算下一次执行时间。
func (s *Scheduler) finishTask(ctx context.Context, task *schedulerTask, success bool, runErr error) {
	now := time.Now()
	// 以计划执行时间(而非实际完成时间)为基准计算下一次,避免执行延迟累积漂移/跳周期
	nextRun := s.calculateNextRunAt(task.schedule, task.nextRun)
	lastError := ""
	if runErr != nil {
		lastError = truncateString(runErr.Error(), 512)
		logger.SysLog(fmt.Sprintf("定时调度器: task_config_id=%d user=%d type=%s: %v", task.schedule.TaskConfigID, task.schedule.UserID, task.schedule.TaskType, runErr))
		// 连续失败达阈值后自动禁用任务，避免对已失效配置(解绑/系统故障)无限重试。
		if s.maybeAutoDisable(ctx, task) {
			return
		}
	}

	update := userDB.TaskRuntimeUpdate{
		TaskConfigID: task.schedule.TaskConfigID,
		LastRunAt:    now.Unix(),
		NextRunAt:    nextRun.Unix(),
		Success:      success,
		LastError:    lastError,
	}
	if success {
		update.LastSuccessAt = now.Unix()
	}

	s.mu.Lock()
	current := s.versions[task.schedule.TaskConfigID] == task.version
	s.mu.Unlock()
	if !current {
		logger.SysLog(fmt.Sprintf("定时调度器: 丢弃已过期任务执行结果 task_config_id=%d", task.schedule.TaskConfigID))
		return
	}

	if err := s.userTaskConfigRepo.UpdateTaskRuntimeAfterRun(ctx, update); err != nil {
		// 瞬时抖动自愈:重试 1 次;仍失败则内存 1 分钟后重试,DB 旧值由重启后 loadSchedules 兜底
		logger.SysError(fmt.Sprintf("定时调度器: 持久化任务运行状态失败 task_config_id=%d: %v", task.schedule.TaskConfigID, err))
		time.Sleep(time.Second)
		if retryErr := s.userTaskConfigRepo.UpdateTaskRuntimeAfterRun(ctx, update); retryErr != nil {
			logger.SysError(fmt.Sprintf("定时调度器: 重试持久化任务运行状态仍失败 task_config_id=%d: %v", task.schedule.TaskConfigID, retryErr))
		}
	}

	task.schedule.LastRunAt = update.LastRunAt
	task.schedule.NextRunAt = nextRun.Unix()
	if success {
		task.schedule.LastSuccessAt = update.LastSuccessAt
		task.schedule.LastError = ""
		task.schedule.FailCount = 0
	} else {
		task.schedule.LastError = lastError
		task.schedule.FailCount++
	}
	task.nextRun = nextRun
	task.index = -1

	s.mu.Lock()
	// 如果任务执行期间配置被刷新/删除，版本号会变化，此时丢弃旧任务，避免覆盖新状态。
	if s.versions[task.schedule.TaskConfigID] == task.version {
		s.pushOrReplaceLocked(task)
	}
	s.mu.Unlock()
	s.wake()
}
