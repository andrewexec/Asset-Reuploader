package assetutils

import (
	"context"
	"errors"
	"testing"
	"time"

	appcontext "github.com/kartFr/Asset-Reuploader/internal/app/context"
	"github.com/kartFr/Asset-Reuploader/internal/taskqueue"
)

func TestQueueUploadRequiresRecordedStart(t *testing.T) {
	ctx := appcontext.New(nil, nil)
	queue := taskqueue.New[int64](time.Minute, 60000)
	began := false
	ctx.Begin = func(id int64) bool { began = id == 12; return began }
	result := QueueUpload(ctx, 12, queue, func() (int64, error) {
		if !began {
			t.Error("provider called before recording start")
		}
		return 34, nil
	})
	if result.Error != nil || result.Result != 34 {
		t.Fatal(result)
	}
	ctx.Begin = func(int64) bool { return false }
	result = QueueUpload(ctx, 13, queue, func() (int64, error) { t.Error("rejected upload ran"); return 0, nil })
	if !errors.Is(result.Error, context.Canceled) {
		t.Fatal(result.Error)
	}
}
