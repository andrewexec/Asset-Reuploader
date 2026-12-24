package taskqueue

import (
	"container/list"
	"context"
	"sync"
	"time"
)

type TaskResult[R any] struct {
	Result R
	Error  error
}

type task[R any] struct {
	Ctx  context.Context
	Func func() (R, error)
	Chan chan TaskResult[R]
}

type Queue[R any] struct {
	Limiter *fixedWindow

	interval           time.Duration
	next               time.Time
	isSchedulerRunning bool
	mutex              sync.Mutex
	tasks              *list.List
}

func New[R any](window time.Duration, limit int) *Queue[R] {
	return &Queue[R]{
		Limiter: newFixedWindow(window, limit),

		interval: window / time.Duration(limit),
		tasks:    list.New(),
	}
}

func (q *Queue[R]) QueueTask(f func() (R, error)) chan TaskResult[R] {
	return q.QueueTaskContext(context.Background(), f)
}
func (q *Queue[R]) QueueTaskContext(ctx context.Context, f func() (R, error)) chan TaskResult[R] {
	c := make(chan TaskResult[R], 1)

	q.mutex.Lock()
	defer q.mutex.Unlock()

	q.tasks.PushBack(task[R]{
		Func: f,
		Ctx:  ctx,
		Chan: c,
	})

	if !q.isSchedulerRunning {
		q.isSchedulerRunning = true
		go q.scheduler()
	}

	return c
}

func (q *Queue[R]) scheduler() {
	for {
		q.mutex.Lock()
		if q.tasks.Len() == 0 {
			q.isSchedulerRunning = false
			q.mutex.Unlock()
			return
		}

		e := q.tasks.Front()
		t := e.Value.(task[R])

		q.tasks.Remove(e)
		q.mutex.Unlock()

		if delay := time.Until(q.next); delay > 0 && !waitContext(t.Ctx, delay) {
			t.Chan <- TaskResult[R]{Error: t.Ctx.Err()}
			continue
		}
		if !q.Limiter.WaitContext(t.Ctx) {
			t.Chan <- TaskResult[R]{Error: t.Ctx.Err()}
			continue
		}
		go func() {
			res, err := t.Func()
			t.Chan <- TaskResult[R]{
				Result: res,
				Error:  err,
			}
		}()

		q.next = time.Now().Add(q.interval)
	}
}

func waitContext(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
