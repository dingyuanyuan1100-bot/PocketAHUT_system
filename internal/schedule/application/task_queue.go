package application

import (
	"container/heap"
	"fmt"
	"time"

	userDB "github.com/domye/campus/storage/database/user"
)

type schedulerTask struct {
	schedule userDB.UserTaskSchedule
	nextRun  time.Time
	index    int
	version  int64
}

type schedulerTaskHeap []*schedulerTask

func (h schedulerTaskHeap) Len() int { return len(h) }

func (h schedulerTaskHeap) Less(i, j int) bool {
	if h[i].nextRun.Equal(h[j].nextRun) {
		return h[i].schedule.TaskConfigID < h[j].schedule.TaskConfigID
	}
	return h[i].nextRun.Before(h[j].nextRun)
}

func (h schedulerTaskHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
	h[i].index = i
	h[j].index = j
}

func (h *schedulerTaskHeap) Push(x any) {
	task, ok := x.(*schedulerTask)
	if !ok {
		panic(fmt.Sprintf("schedulerTaskHeap.Push: 期望 *schedulerTask，实际 %T", x))
	}
	task.index = len(*h)
	*h = append(*h, task)
}

func (h *schedulerTaskHeap) Pop() any {
	old := *h
	n := len(old)
	task := old[n-1]
	task.index = -1
	*h = old[:n-1]
	return task
}

// pushOrReplaceLocked 插入或替换任务。调用方必须已持有 s.mu。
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

// peekNextRun 返回当前堆顶任务的下一次执行时间。
func (s *Scheduler) peekNextRun() (time.Time, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.queue) == 0 {
		return time.Time{}, false
	}
	return s.queue[0].nextRun, true
}

// popDue 弹出一个已到期任务；未到期或队列为空时返回 nil。
func (s *Scheduler) popDue(now time.Time) *schedulerTask {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.queue) == 0 || s.queue[0].nextRun.After(now) {
		return nil
	}
	task, ok := heap.Pop(&s.queue).(*schedulerTask)
	if !ok {
		panic("schedulerTaskHeap: 堆中元素非 *schedulerTask")
	}
	delete(s.tasks, task.schedule.TaskConfigID)
	return task
}
