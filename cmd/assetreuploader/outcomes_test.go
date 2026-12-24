package main

import (
	"github.com/kartFr/Asset-Reuploader/internal/app/response"
	"testing"
)

func TestOutcomeSafety(t *testing.T) {
	o := newOutcomes([]int64{1, 2, 3, 4})
	if !o.begin(1) || o.begin(1) {
		t.Fatal("duplicate begin")
	}
	o.success(response.ResponseItem{OldID: 1, NewID: 9})
	o.fail(2, "Download failed")
	if !o.begin(3) {
		t.Fatal("begin failed")
	}
	o.fail(3, "Network error")
	o.finish()
	items := o.snapshot()
	for i, want := range []string{"success", "failed", "unknown", "skipped"} {
		if items[i].State != want {
			t.Fatalf("item %d: %s", i, items[i].State)
		}
	}
}
