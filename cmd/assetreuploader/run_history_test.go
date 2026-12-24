package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kartFr/Asset-Reuploader/internal/app/request"
	"github.com/kartFr/Asset-Reuploader/internal/app/response"
)

func TestJournalRecoversOnlyKnownResults(t *testing.T) {
	dir := t.TempDir()
	id := "0123456789abcdef0123456789abcdef"
	j, err := newRunJournal(dir, id, 42, request.RawRequest{AssetType: "Animation", IDs: []int64{1, 2, 3}}, "")
	if err != nil {
		t.Fatal(err)
	}
	o := newOutcomes([]int64{1, 2, 3})
	o.journal = j
	if !o.begin(1) {
		t.Fatal("begin")
	}
	o.success(response.ResponseItem{OldID: 1, NewID: 10})
	if !o.begin(2) {
		t.Fatal("begin")
	}
	if err := j.file.Close(); err != nil {
		t.Fatal(err)
	}
	run, err := readRun(dir, id)
	if err != nil {
		t.Fatal(err)
	}
	if run.State != "interrupted" || run.Items[0].NewID != 10 || run.Items[1].State != "unknown" || run.Items[2].State != "pending" {
		t.Fatalf("unexpected recovery: %+v", run)
	}
	data, err := os.ReadFile(filepath.Join(dir, id+".jsonl"))
	if err != nil || strings.Contains(string(data), "cookie") {
		t.Fatal("unexpected journal contents", err)
	}
	if _, err := readRun(dir, "../escape"); err == nil {
		t.Fatal("accepted invalid path")
	}
}
