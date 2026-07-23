package application

import (
	"container/heap"
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/domye/campus/common"
	userDB "github.com/domye/campus/storage/database/user"
)

// Start 启动调度器，初始化内存任务队列后按队首任务时间驱动 timer。
func (s *Scheduler) Start(ctx context.Context) {
	common.SysLog(fmt.Sprintf("scheduler: 已启动（空调阈值=%.1f度, 房间阈值=%.1f度）", s.airThreshold, s.roomThreshold))
	if err := s.loadSchedules(ctx); err != nil {
		common.SysError("scheduler: 初始化任务队列失败: " + err.Error())
	}

	timer := time.NewTimer(time.Hour)
	if !timer.Stop() {
		<-timer.C
	}
	defer timer.Stop()

	for {
		next, ok := s.peekNextRun()
		if ok {
			d := time.Until(next)
			if d < 0 {
				d = 0
			}
			resetTimer(timer, d)
		} else {
			stopTimer(timer)
		}

		select {
		case <-ctx.Done():
			common.SysLog("scheduler: 已停止")
			return
		case <-s.wakeCh:
			continue
		case <-timer.C:
			s.dispatchDue(ctx, time.Now())
		}
	}
}

func (s *Scheduler) loadSchedules(ctx context.Context) error {
	now := time.Now()
	schedules, err := s.userTaskConfigRepo.ListEnabledTaskSchedules(ctx)
	if err != nil {
		return err
	}

	seeds := make([]userDB.TaskRuntimeSeed, 0)
	tasks := make([]*schedulerTask, 0, len(schedules))
	for _, schedule := range schedules {
		nextRun := time.Unix(schedule.NextRunAt, 0)
		if schedule.NextRunAt <= 0 {
			nextRun = s.calculateNextRunAt(schedule, now)
			seeds = append(seeds, userDB.TaskRuntimeSeed{
				TaskConfigID: schedule.TaskConfigID,
				NextRunAt:    nextRun.Unix(),
			})
			schedule.NextRunAt = nextRun.Unix()
		}
		tasks = append(tasks, &schedulerTask{
			schedule: schedule,
			nextRun:  nextRun,
			index:    -1,
		})
	}

	if len(seeds) > 0 {
		if err := s.userTaskConfigRepo.EnsureTaskRuntimes(ctx, seeds); err != nil {
			return err
		}
	}

	s.mu.Lock()
	s.queue = schedulerTaskHeap{}
	s.tasks = make(map[int]*schedulerTask, len(tasks))
	s.versions = make(map[int]int64, len(tasks))
	heap.Init(&s.queue)
	for _, task := range tasks {
		s.pushOrReplaceLocked(task)
	}
	s.mu.Unlock()
	s.wake()
	common.SysLog(fmt.Sprintf("scheduler: 已加载 %d 个启用任务", len(tasks)))
	return nil
}

// RefreshTask 从数据库重载单个任务配置并刷新内存队列，供配置变更后调用。
func (s *Scheduler) RefreshTask(ctx context.Context, taskConfigID int) error {
	schedule, err := s.userTaskConfigRepo.GetTaskScheduleByID(ctx, taskConfigID)
	if err != nil {
		return err
	}
	if !schedule.Enabled {
		s.RemoveTask(taskConfigID)
		return nil
	}
	now := time.Now()
	nextRun := time.Unix(schedule.NextRunAt, 0)
	if schedule.NextRunAt <= 0 {
		nextRun = s.calculateNextRunAt(*schedule, now)
		if err := s.userTaskConfigRepo.EnsureTaskRuntime(ctx, taskConfigID, nextRun.Unix()); err != nil {
			return err
		}
		schedule.NextRunAt = nextRun.Unix()
	}
	s.mu.Lock()
	s.pushOrReplaceLocked(&schedulerTask{schedule: *schedule, nextRun: nextRun, index: -1})
	s.mu.Unlock()
	s.wake()
	return nil
}

// RemoveTask 从内存队列移除任务，数据库级联删除由仓储负责。
func (s *Scheduler) RemoveTask(taskConfigID int) {
	s.mu.Lock()
	if old := s.tasks[taskConfigID]; old != nil && old.index >= 0 {
		heap.Remove(&s.queue, old.index)
	}
	delete(s.tasks, taskConfigID)
	s.versions[taskConfigID]++
	s.mu.Unlock()
	s.wake()
}

func (s *Scheduler) dispatchDue(ctx context.Context, now time.Time) {
	for {
		task := s.popDue(now)
		if task == nil {
			return
		}
		s.dispatch(ctx, task)
	}
}

func (s *Scheduler) dispatch(ctx context.Context, task *schedulerTask) {
	s.sem <- struct{}{}
	common.Go(func() {
		defer func() { <-s.sem }()

		// 幂等锁：同用户同任务同天只执行一次
		lockKey := fmt.Sprintf("task:lock:%d:%s:%s", task.schedule.UserID, task.schedule.TaskType, time.Now().Format("2006-01-02"))
		ok, err := s.kvRepo.SetNX(ctx, lockKey, "1", 2*time.Hour)
		if err != nil {
			s.finishTask(ctx, task, false, err)
			return
		}
		if !ok {
			s.finishTask(ctx, task, true, nil)
			return
		}

		// 任务具体执行逻辑后续接入；当前先搭建调度、持久化和重新入队框架。
		common.SysLog(fmt.Sprintf("scheduler: dispatch task_config_id=%d user=%d type=%s", task.schedule.TaskConfigID, task.schedule.UserID, task.schedule.TaskType))
		s.finishTask(ctx, task, true, nil)
	})
}

func (s *Scheduler) finishTask(ctx context.Context, task *schedulerTask, success bool, runErr error) {
	now := time.Now()
	nextRun := s.calculateNextRunAt(task.schedule, now)
	lastError := ""
	if runErr != nil {
		lastError = truncateString(runErr.Error(), 512)
		common.SysLog(fmt.Sprintf("scheduler: task_config_id=%d user=%d type=%s: %v", task.schedule.TaskConfigID, task.schedule.UserID, task.schedule.TaskType, runErr))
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

	if err := s.userTaskConfigRepo.UpdateTaskRuntimeAfterRun(ctx, update); err != nil {
		common.SysError(fmt.Sprintf("scheduler: 持久化任务运行状态失败 task_config_id=%d: %v", task.schedule.TaskConfigID, err))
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
	if s.versions[task.schedule.TaskConfigID] == task.version {
		s.pushOrReplaceLocked(task)
	}
	s.mu.Unlock()
	s.wake()
}

func (s *Scheduler) calculateNextRunAt(schedule userDB.UserTaskSchedule, now time.Time) time.Time {
	base := now.Add(time.Duration(schedule.CheckIntervalMinutes) * time.Minute)
	return clampToWindow(base, schedule.WindowStartMinute, schedule.WindowEndMinute)
}

func clampToWindow(t time.Time, startMinute, endMinute int) time.Time {
	dayStart := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
	windowStart := dayStart.Add(time.Duration(startMinute) * time.Minute)
	windowEnd := dayStart.Add(time.Duration(endMinute) * time.Minute)
	if t.Before(windowStart) {
		return windowStart
	}
	if !t.Before(windowEnd) {
		return dayStart.AddDate(0, 0, 1).Add(time.Duration(startMinute) * time.Minute)
	}
	return t
}

func (s *Scheduler) pushOrReplaceLocked(task *schedulerTask) {
	id := task.schedule.TaskConfigID
	if old := s.tasks[id]; old != nil && old.index >= 0 {
		heap.Remove(&s.queue, old.index)
	}
	s.versions[id]++
	task.version = s.versions[id]
	s.tasks[id] = task
	heap.Push(&s.queue, task)
}

func (s *Scheduler) peekNextRun() (time.Time, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.queue) == 0 {
		return time.Time{}, false
	}
	return s.queue[0].nextRun, true
}

func (s *Scheduler) popDue(now time.Time) *schedulerTask {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.queue) == 0 || s.queue[0].nextRun.After(now) {
		return nil
	}
	task := heap.Pop(&s.queue).(*schedulerTask)
	delete(s.tasks, task.schedule.TaskConfigID)
	return task
}

func (s *Scheduler) wake() {
	select {
	case s.wakeCh <- struct{}{}:
	default:
	}
}

func resetTimer(timer *time.Timer, d time.Duration) {
	stopTimer(timer)
	timer.Reset(d)
}

func stopTimer(timer *time.Timer) {
	if !timer.Stop() {
		select {
		case <-timer.C:
		default:
		}
	}
}

func truncateString(s string, max int) string {
	if max <= 0 || len(s) <= max {
		return s
	}
	return strings.TrimSpace(s[:max])
}
