package taskqueue

import (
	"context"
	"testing"
	"time"
)

func TestQueuedTasksCancelWithoutWaitingForPacing(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	q := New[int](time.Minute, 1)
	<-q.QueueTask(func() (int, error) { return 1, nil })
	result := q.QueueTaskContext(ctx, func() (int, error) { t.Error("cancelled task ran"); return 0, nil })
	cancel()
	select {
	case r := <-result:
		if r.Error != context.Canceled {
			t.Fatal(r.Error)
		}
	case <-time.After(time.Second):
		t.Fatal("cancellation blocked on rate limit")
	}
}
