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
func (s *Scheduler) dispatchDue(ctx context.Context, now time.Time) {
	for {
		task := s.popDue(now)
		if task == nil {
			return
		}
		s.dispatch(ctx, task)
	}
}

// dispatch 使用信号量限制并发任务数，并在任务结束后统一更新 runtime 与重新入队。
func (s *Scheduler) dispatch(ctx context.Context, task *schedulerTask) {
	gopool.Go(func() {
		s.sem <- struct{}{}
		defer func() { <-s.sem }()

		logger.SysLog(fmt.Sprintf("定时调度器: dispatch task_config_id=%d user=%d type=%s", task.schedule.TaskConfigID, task.schedule.UserID, task.schedule.TaskType))
		runErr := s.executeTask(ctx, task.schedule)
		s.finishTask(ctx, task, runErr == nil, runErr)
	})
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
	nextRun := s.calculateNextRunAt(task.schedule, now)
	lastError := ""
	if runErr != nil {
		lastError = truncateString(runErr.Error(), 512)
		logger.SysLog(fmt.Sprintf("定时调度器: task_config_id=%d user=%d type=%s: %v", task.schedule.TaskConfigID, task.schedule.UserID, task.schedule.TaskType, runErr))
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
		logger.SysError(fmt.Sprintf("定时调度器: 持久化任务运行状态失败 task_config_id=%d: %v", task.schedule.TaskConfigID, err))
		nextRun = now.Add(time.Minute)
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
