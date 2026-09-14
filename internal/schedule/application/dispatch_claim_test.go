package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/domye/campus/pkg/apperror"
	userDB "github.com/domye/campus/storage/database/user"
	"github.com/stretchr/testify/require"
)

// newClaimTestScheduler 构造只依赖任务仓储的调度器（任务类型未知 → executeTask 立即返回错误，
// 便于只观测「是否进入执行路径」而不必搭建上游 stub）。
func newClaimTestScheduler(repo *fakeTaskConfigRepo) (*Scheduler, *schedulerTask) {
	s := NewScheduler(SchedulerConfig{}, SchedulerDeps{UserTaskConfigRepo: repo})
	task := &schedulerTask{
		schedule: userDB.UserTaskSchedule{
			TaskConfigID:         1,
			UserID:               10,
			TaskType:             "unknown-type",
			Enabled:              true,
			WindowStartMinute:    8 * 60,
			WindowEndMinute:      20 * 60,
			CheckIntervalMinutes: 30,
		},
		nextRun: time.Now(),
		index:   -1,
	}
	s.mu.Lock()
	s.pushOrReplaceLocked(task)
	s.mu.Unlock()

	// 走与生产一致的「弹出即取材」路径：popDue 会把任务移出 s.tasks 并置 index=-1。
	popped := s.popDue(time.Now().Add(time.Minute))
	if popped == nil {
		panic("测试装置: 任务未被弹出")
	}
	return s, popped
}

// TestDispatchSkipsWhenClaimLost 领取失败（已被其他实例领取）时不得执行任务、不得写运行状态。
// 回归：此前没有执行权概念，多实例部署下同一提醒会被重复执行。
func TestDispatchSkipsWhenClaimLost(t *testing.T) {
	repo := &fakeTaskConfigRepo{claimResult: false}
	s, task := newClaimTestScheduler(repo)
	expectedNextRun := task.nextRun.Unix()

	s.dispatch(context.Background(), task)
	s.wg.Wait()

	require.Equal(t, 1, repo.claimCalls)
	require.Equal(t, expectedNextRun, repo.claimExpected, "领取须以加载时的 next_run_at 为条件")
	require.Greater(t, repo.claimNew, repo.claimExpected, "领取成功后应推进到下一窗口")
	require.Zero(t, repo.runtimeUpdate.TaskConfigID, "未领取到执行权时不得写运行状态")
	require.Len(t, s.queue, 1, "跳过的任务仍须重新入队，否则再也不会被调度")
	require.Greater(t, task.nextRun.Unix(), expectedNextRun)
}

// TestDispatchRequeuesWhenClaimErrors 领取查询出错时同样跳过并重新入队（保持可调度）。
func TestDispatchRequeuesWhenClaimErrors(t *testing.T) {
	repo := &fakeTaskConfigRepo{claimErr: errors.New("db down")}
	s, task := newClaimTestScheduler(repo)

	s.dispatch(context.Background(), task)
	s.wg.Wait()

	require.Equal(t, 1, repo.claimCalls)
	require.Zero(t, repo.runtimeUpdate.TaskConfigID)
	require.Len(t, s.queue, 1)
}

// TestDispatchExecutesWhenClaimWon 领取成功时正常进入执行与落库路径。
func TestDispatchExecutesWhenClaimWon(t *testing.T) {
	repo := &fakeTaskConfigRepo{claimResult: true, updateRuntimeErr: nil}
	s, task := newClaimTestScheduler(repo)

	s.dispatch(context.Background(), task)
	s.wg.Wait()

	require.Equal(t, 1, repo.claimCalls)
	require.Equal(t, 1, repo.runtimeUpdate.TaskConfigID, "领取成功后应写入运行状态")
	require.Len(t, s.queue, 1)
}

// TestSkipClaimedTaskDropsStaleTask 任务版本已被刷新取代时，跳过路径不得把旧任务塞回队列。
func TestSkipClaimedTaskDropsStaleTask(t *testing.T) {
	repo := &fakeTaskConfigRepo{claimResult: false}
	s, task := newClaimTestScheduler(repo)
	s.mu.Lock()
	s.versions[1] = task.version + 1 // 模拟配置刷新（版本号递增）
	s.mu.Unlock()

	s.deferToNextWindow(task, task.nextRun.Add(time.Hour), "已被其他实例领取")

	require.Empty(t, s.queue, "版本已变化的旧任务不得重新入队")
}

// 保证 apperror 依赖被引用（executeTask 错误路径的类型断言场景）。
var _ = apperror.ErrCodeInternal
