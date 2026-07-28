package application

import (
	"container/heap"
	"testing"
	"time"

	userDB "github.com/domye/campus/storage/database/user"
	"github.com/stretchr/testify/require"
)

func TestSchedulerTaskHeapOrdersByNextRunThenID(t *testing.T) {
	now := time.Now()
	h := schedulerTaskHeap{}
	heap.Init(&h)
	heap.Push(&h, &schedulerTask{schedule: userDB.UserTaskSchedule{TaskConfigID: 3}, nextRun: now.Add(time.Minute)})
	heap.Push(&h, &schedulerTask{schedule: userDB.UserTaskSchedule{TaskConfigID: 2}, nextRun: now})
	heap.Push(&h, &schedulerTask{schedule: userDB.UserTaskSchedule{TaskConfigID: 1}, nextRun: now})

	first := heap.Pop(&h).(*schedulerTask)
	second := heap.Pop(&h).(*schedulerTask)
	third := heap.Pop(&h).(*schedulerTask)

	require.Equal(t, 1, first.schedule.TaskConfigID)
	require.Equal(t, 2, second.schedule.TaskConfigID)
	require.Equal(t, 3, third.schedule.TaskConfigID)
	require.Equal(t, -1, first.index)
}

func TestPushOrReplaceLockedReplacesExistingTaskAndBumpsVersion(t *testing.T) {
	s := NewScheduler(SchedulerConfig{}, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	oldTime := time.Now().Add(time.Hour)
	newTime := time.Now().Add(time.Minute)

	s.mu.Lock()
	s.pushOrReplaceLocked(&schedulerTask{schedule: userDB.UserTaskSchedule{TaskConfigID: 10}, nextRun: oldTime, index: -1})
	s.pushOrReplaceLocked(&schedulerTask{schedule: userDB.UserTaskSchedule{TaskConfigID: 10}, nextRun: newTime, index: -1})
	s.mu.Unlock()

	require.Len(t, s.queue, 1)
	require.Len(t, s.tasks, 1)
	require.Equal(t, int64(2), s.versions[10])
	next, ok := s.peekNextRun()
	require.True(t, ok)
	require.Equal(t, newTime, next)
}

func TestPopDueAndRemoveTask(t *testing.T) {
	s := NewScheduler(SchedulerConfig{}, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	now := time.Now()

	s.mu.Lock()
	s.pushOrReplaceLocked(&schedulerTask{schedule: userDB.UserTaskSchedule{TaskConfigID: 1}, nextRun: now.Add(-time.Second), index: -1})
	s.pushOrReplaceLocked(&schedulerTask{schedule: userDB.UserTaskSchedule{TaskConfigID: 2}, nextRun: now.Add(time.Hour), index: -1})
	s.mu.Unlock()

	due := s.popDue(now)
	require.NotNil(t, due)
	require.Equal(t, 1, due.schedule.TaskConfigID)
	require.Nil(t, s.tasks[1])
	require.Nil(t, s.popDue(now))

	s.RemoveTask(2)
	require.Empty(t, s.queue)
	require.Nil(t, s.tasks[2])
	require.Equal(t, int64(2), s.versions[2])
}
