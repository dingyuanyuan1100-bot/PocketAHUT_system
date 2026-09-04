package application

import (
	"container/heap"
	"context"
	"fmt"
	"time"

	"github.com/domye/campus/pkg/gopool"
	"github.com/domye/campus/pkg/logger"
	userDB "github.com/domye/campus/storage/database/user"
)

// Start 启动调度器，初始化内存任务队列后按队首任务时间驱动 timer。
// 启动加载失败时指数退避重试，避免 DB 瞬时故障导致调度器空转丢任务。
func (s *Scheduler) Start(ctx context.Context) {
	defer close(s.done)
	logger.SysLog("定时任务调度器已启动")
	if err := s.loadSchedulesWithRetry(ctx); err != nil {
		logger.SysError("定时调度器初始化任务队列失败: " + err.Error())
		return
	}

	timer := time.NewTimer(time.Hour)
	if !timer.Stop() {
		<-timer.C
	}
	defer timer.Stop()

	for {
		// 每轮循环都重新读取堆顶时间，保证 RefreshTask/RemoveTask 唤醒后能立即调整 timer。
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
			logger.SysLog("定时调度器已停止，等待在途任务完成")
			s.drainInFlight()
			logger.SysLog("定时调度器已停止")
			return
		case <-s.wakeCh:
			// 内存队列发生变更，仅重算下一次触发时间，不直接执行任务。
			continue
		case <-timer.C:
			s.dispatchDue(ctx, time.Now())
		}
	}
}

// loadSchedulesWithRetry 指数退避重试加载调度配置，直到成功或 ctx 取消。
func (s *Scheduler) loadSchedulesWithRetry(ctx context.Context) error {
	backoff := []time.Duration{5 * time.Second, 30 * time.Second, 2 * time.Minute, 5 * time.Minute}
	attempt := 0
	for {
		err := s.loadSchedules(ctx)
		if err == nil {
			return nil
		}
		if attempt >= len(backoff) {
			attempt = len(backoff) - 1
		}
		wait := backoff[attempt]
		logger.SysError(fmt.Sprintf("定时调度器初始化任务队列失败(%v), %v 后重试", err, wait))
		select {
		case <-ctx.Done():
			return err
		case <-time.After(wait):
		}
		attempt++
	}
}

// drainInFlight 等待在途任务完成，最多等待 30 秒，保证 finishTask 的 runtime 落库尽量完成。
func (s *Scheduler) drainInFlight() {
	done := make(chan struct{})
	gopool.Go(func() {
		s.wg.Wait()
		close(done)
	})
	select {
	case <-done:
	case <-time.After(30 * time.Second):
		logger.SysError("定时调度器: 等待在途任务超时(30s)，部分运行状态可能未落库")
	}
}

// loadSchedules 将数据库中所有启用任务加载到内存最小堆。
// 如果任务还没有 runtime 记录，会按当前配置计算首次执行时间并补齐持久化数据。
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
			// 历史任务或新任务可能没有 next_run_at，这里即时补种，避免启动后立即全部执行。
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
	// 重新构建整棵堆，确保启动阶段不会继承旧的内存状态。
	s.queue = schedulerTaskHeap{}
	s.tasks = make(map[int]*schedulerTask, len(tasks))
	s.versions = make(map[int]int64, len(tasks))
	heap.Init(&s.queue)
	for _, task := range tasks {
		s.pushOrReplaceLocked(task)
	}
	s.mu.Unlock()
	s.wake()
	logger.SysLog(fmt.Sprintf("定时调度器: 已加载 %d 个启用任务", len(tasks)))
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
	// RefreshTask 只在配置变更后调用，必须按最新窗口/间隔重算 next_run_at，避免沿用旧配置的执行时间。
	nextRun := s.calculateNextRunAt(*schedule, now)
	if err := s.userTaskConfigRepo.UpdateTaskRuntimeNextRunAt(ctx, taskConfigID, nextRun.Unix()); err != nil {
		return err
	}
	schedule.NextRunAt = nextRun.Unix()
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
	// 递增版本号，使已经弹出并正在执行的旧任务完成后不会重新入队。
	s.versions[taskConfigID]++
	s.mu.Unlock()
	s.wake()
}

// wake 非阻塞通知 Start 重新计算 timer，通道满时说明已有唤醒信号待处理。
func (s *Scheduler) wake() {
	select {
	case s.wakeCh <- struct{}{}:
	default:
	}
}
