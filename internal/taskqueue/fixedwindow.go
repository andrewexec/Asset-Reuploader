package taskqueue

import (
	"context"
	"sync"
	"time"
)

type fixedWindow struct {
	requests int
	window   time.Duration
	limit    int
	start    time.Time
	mu       sync.Mutex
}

func newFixedWindow(window time.Duration, limit int) *fixedWindow {
	return &fixedWindow{
		window: window,
		limit:  limit,
		start:  time.Now(),
	}
}

func (w *fixedWindow) Increment() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	now := time.Now()
	if !now.Before(w.start.Add(w.window)) {
		w.start = now
		w.requests = 0
	}
	if w.requests >= w.limit {
		return false
	}
	w.requests++
	return true
}

func (w *fixedWindow) Decrement() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.requests > 0 {
		w.requests--
	}
}

func (w *fixedWindow) Wait() { w.WaitContext(context.Background()) }
func (w *fixedWindow) WaitContext(ctx context.Context) bool {
	for {
		if ctx.Err() != nil {
			return false
		}
		if w.Increment() {
			return true
		}
		w.mu.Lock()
		ready := w.start.Add(w.window)
		w.mu.Unlock()
		if delay := time.Until(ready); delay > 0 {
			if !waitContext(ctx, delay) {
				return false
			}
		}
	}
}
