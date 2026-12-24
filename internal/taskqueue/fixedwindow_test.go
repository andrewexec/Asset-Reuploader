package taskqueue

import (
	"testing"
	"time"
)

func TestFixedWindowWaitsForReset(t *testing.T) {
	w := newFixedWindow(40*time.Millisecond, 1)
	w.Wait()
	start := time.Now()
	w.Wait()
	if time.Since(start) < 25*time.Millisecond {
		t.Fatal("window did not wait")
	}
}
