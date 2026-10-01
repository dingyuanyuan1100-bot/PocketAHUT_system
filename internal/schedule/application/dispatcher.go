package application

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/domye/campus/pkg/gopool"
	"github.com/domye/campus/pkg/logger"
	userDB "github.com/domye/campus/storage/database/user"
)

// dispatchDue 弹出所有已到期任务并分发执行。
// 并发上限由 dispatch 内部的 sem 信号量控制，此处不做硬编码限制。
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
	// 关闭期间不再分发：任务已从堆中弹出，下次启动由 DB 重新装载。
	select {
	case s.sem <- struct{}{}:
	case <-ctx.Done():
		return
	}

	s.wg.Add(1)
	if !gopool.Go(func() {
		defer s.wg.Done()
		defer func() { <-s.sem }()

		if !s.claimRun(ctx, task) {
			return
		}

		logger.SysLog(fmt.Sprintf("定时调度器: dispatch task_config_id=%d user=%d type=%s", task.schedule.TaskConfigID, task.schedule.UserID, task.schedule.TaskType))
		runErr := s.executeTask(ctx, task.schedule)
		s.finishTask(ctx, task, runErr == nil, runErr)
	}) {
		// 协程池配额已满：闭包不会执行，必须自行回滚本地配额，
		// 否则 sem 泄漏满 10 次后调度器会永久阻塞在获取信号量上。
		s.wg.Done()
		<-s.sem
		s.deferToNextWindow(task, s.calculateNextRunAt(task.schedule, task.nextRun), "协程池并发已达上限")
	}
}

// claimRun 领取本次执行权：把 next_run_at 原子推进到下一窗口。
// 多实例部署下只有一个实例能领取成功，其余实例直接跳过本次执行，避免重复提醒。
// 领取失败（含查询出错）时不写任何运行状态，仅按同一窗口推迟到下次并重新入队。
func (s *Scheduler) claimRun(ctx context.Context, task *schedulerTask) bool {
	expected := task.nextRun.Unix()
	nextRun := s.calculateNextRunAt(task.schedule, task.nextRun)

	claimed, err := s.userTaskConfigRepo.ClaimTaskRun(ctx, task.schedule.TaskConfigID, expected, nextRun.Unix())
	if err != nil {
		s.deferToNextWindow(task, nextRun, fmt.Sprintf("领取执行权失败: %v", err))
		return false
	}
	if !claimed {
		s.deferToNextWindow(task, nextRun, "已被其他实例领取")
		return false
	}
	return true
}

// deferToNextWindow 未领取到执行权时的统一处理：记录原因、推迟内存下次执行时间并重新入队。
// 不写 DB——next_run_at 由领取成功的实例或原有状态决定。
func (s *Scheduler) deferToNextWindow(task *schedulerTask, nextRun time.Time, reason string) {
	logger.SysLog(fmt.Sprintf("定时调度器: 跳过本次执行 task_config_id=%d: %s", task.schedule.TaskConfigID, reason))
	task.nextRun = nextRun
	task.schedule.NextRunAt = nextRun.Unix()
	task.index = -1
	s.requeueIfCurrent(task)
}

// autoDisableFailCount 连续失败达到该次数后自动禁用任务。
const autoDisableFailCount = 3

// maybeAutoDisable 连续失败达阈值时禁用任务并移出队列；返回 true 表示已处理(调用方无需继续入队)。
func (s *Scheduler) maybeAutoDisable(ctx context.Context, task *schedulerTask) bool {
	// FailCount 在下方统一递增；此处用“本次失败后”的计数值判断
	nextFailCount := task.schedule.FailCount + 1
	if nextFailCount < autoDisableFailCount {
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
	if s.isStaleTask(task) {
		logger.SysLog(fmt.Sprintf("定时调度器: 丢弃已过期任务执行结果 task_config_id=%d", task.schedule.TaskConfigID))
		return
	}

	// Scheduler 生命周期取消只表示进程正在关闭，不应计入任务自身失败次数。
	if ctx.Err() != nil && (errors.Is(runErr, context.Canceled) || errors.Is(runErr, context.DeadlineExceeded)) {
		logger.SysLog(fmt.Sprintf("定时调度器: 关闭期间取消任务，不计入失败次数 task_config_id=%d", task.schedule.TaskConfigID))
		return
	}

	// 任务已经产生业务结果后，finalization 不再继承 Scheduler 的取消信号；
	// 仍使用短超时，避免数据库异常让优雅关闭无限阻塞。
	finalCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()

	// 以计划执行时间(而非实际完成时间)为基准计算下一次,避免执行延迟累积漂移/跳周期
	nextRun := s.calculateNextRunAt(task.schedule, task.nextRun)
	lastError, autoDisabled := s.recordRunError(finalCtx, task, runErr)
	if autoDisabled {
		return
	}

	update := userDB.TaskRuntimeUpdate{
		TaskConfigID: task.schedule.TaskConfigID,
		LastRunAt:    time.Now().Unix(),
		NextRunAt:    nextRun.Unix(),
		Success:      success,
		LastError:    lastError,
	}
	if success {
		update.LastSuccessAt = update.LastRunAt
	}

	if s.isStaleTask(task) {
		logger.SysLog(fmt.Sprintf("定时调度器: 丢弃已过期任务执行结果 task_config_id=%d", task.schedule.TaskConfigID))
		return
	}

	s.persistTaskRuntime(finalCtx, task, update)
	s.applyTaskState(task, update, nextRun, success, lastError)
}

// isStaleTask 判断任务版本是否已被配置刷新/删除取代。
func (s *Scheduler) isStaleTask(task *schedulerTask) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.versions[task.schedule.TaskConfigID] != task.version
}

// recordRunError 记录本次失败信息，并在连续失败达阈值时自动禁用任务。
// autoDisabled=true 表示任务已被禁用，调用方应放弃本次落库。
func (s *Scheduler) recordRunError(ctx context.Context, task *schedulerTask, runErr error) (lastError string, autoDisabled bool) {
	if runErr == nil {
		return "", false
	}

	lastError = truncateString(runErr.Error(), 512)
	logger.SysLog(fmt.Sprintf("定时调度器: task_config_id=%d user=%d type=%s: %v", task.schedule.TaskConfigID, task.schedule.UserID, task.schedule.TaskType, runErr))
	// 连续失败达阈值后自动禁用任务，避免对已失效配置(解绑/系统故障)无限重试。
	return lastError, s.maybeAutoDisable(ctx, task)
}

// persistTaskRuntime 持久化任务运行状态，瞬时抖动时短间隔重试 2 次；
// 仍失败则内存下次循环重试，DB 旧值由重启后 loadSchedules 兜底。
func (s *Scheduler) persistTaskRuntime(ctx context.Context, task *schedulerTask, update userDB.TaskRuntimeUpdate) {
	err := s.userTaskConfigRepo.UpdateTaskRuntimeAfterRun(ctx, update)
	if err == nil {
		return
	}

	logger.SysError(fmt.Sprintf("定时调度器: 持久化任务运行状态失败 task_config_id=%d: %v", task.schedule.TaskConfigID, err))
	for retry := range 2 {
		time.Sleep(100 * time.Millisecond)
		retryErr := s.userTaskConfigRepo.UpdateTaskRuntimeAfterRun(ctx, update)
		if retryErr == nil {
			return
		}
		logger.SysError(fmt.Sprintf("定时调度器: 重试(%d)持久化任务运行状态仍失败 task_config_id=%d: %v", retry+1, task.schedule.TaskConfigID, retryErr))
	}
}

// applyTaskState 把本次执行结果写回内存中的任务快照，并按需重新入队。
func (s *Scheduler) applyTaskState(task *schedulerTask, update userDB.TaskRuntimeUpdate, nextRun time.Time, success bool, lastError string) {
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
	s.requeueIfCurrent(task)
}

// requeueIfCurrent 在任务版本未被配置刷新/删除取代时重新入队并唤醒调度循环。
// 版本已变化（任务已被新配置替换）时丢弃旧任务，避免覆盖新状态。
func (s *Scheduler) requeueIfCurrent(task *schedulerTask) {
	s.mu.Lock()
	if s.versions[task.schedule.TaskConfigID] == task.version {
		s.pushOrReplaceLocked(task)
	}
	s.mu.Unlock()
	s.wake()
}
