package assetutils

import (
	"context"

	appcontext "github.com/kartFr/Asset-Reuploader/internal/app/context"
	"github.com/kartFr/Asset-Reuploader/internal/taskqueue"
)

// UploadQueue is implemented by both paced and fixed-window upload queues.
type UploadQueue interface {
	QueueTaskContext(context.Context, func() (int64, error)) chan taskqueue.TaskResult[int64]
}

// QueueUpload records the start only when a worker is ready to create an asset.
// Cancelled or rejected work never calls the provider.
func QueueUpload(ctx *appcontext.Context, id int64, queue UploadQueue, upload func() (int64, error)) taskqueue.TaskResult[int64] {
	return <-queue.QueueTaskContext(ctx.RunContext, func() (int64, error) {
		if !ctx.BeginAsset(id) {
			return 0, context.Canceled
		}
		if err := ctx.RunContext.Err(); err != nil {
			return 0, err
		}
		return upload()
	})
}
