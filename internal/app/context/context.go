package context

import (
	"context"
	"sync/atomic"

	"github.com/kartFr/Asset-Reuploader/internal/app/response"
	"github.com/kartFr/Asset-Reuploader/internal/roblox"
	"github.com/kartFr/Asset-Reuploader/internal/roblox/develop"
	"github.com/kartFr/Asset-Reuploader/internal/taskqueue"
)

type Context struct {
	RunContext         context.Context
	Client             *roblox.Client
	Logger             *logger
	PauseController    *pauseController
	Response           *response.Response
	Animations         AnimationUploads
	OnProcessed        func(int)
	OnStage            func(string)
	Begin              func(int64) bool
	Failure            func(int64, string)
	processed          atomic.Int32
	AnimationQueue     *taskqueue.SmoothQueue[int64]
	AnimationRate      *taskqueue.AdaptiveRate
	AnimationInfoQueue *taskqueue.SmoothQueue[develop.GetAssetsInfoResponse]
	AnimationInfoRate  *taskqueue.AdaptiveRate
}

func New(c *roblox.Client, resp *response.Response) *Context {
	return &Context{
		RunContext:      context.Background(),
		Client:          c,
		Logger:          newLogger(),
		PauseController: newPauseController(),
		Response:        resp,
	}
}

// AddProcessed counts IDs that finished, failed, or required no replacement.
func (c *Context) AddProcessed(n int32) int32 {
	total := c.processed.Add(n)
	if n > 0 && c.OnProcessed != nil {
		c.OnProcessed(int(n))
	}
	return total
}

func (c *Context) BeginAsset(id int64) bool {
	if c.RunContext.Err() != nil {
		return false
	}
	if c.Begin == nil {
		return true
	}
	return c.Begin(id)
}

func (c *Context) FailAsset(id int64, reason string) {
	if c.Failure != nil {
		c.Failure(id, reason)
	}
}

func (c *Context) Stage(stage string) {
	if c.OnStage != nil {
		c.OnStage(stage)
	}
}
