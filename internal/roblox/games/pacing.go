package games

import (
	"github.com/kartFr/Asset-Reuploader/internal/taskqueue"
	"time"
)

// Share pagination pacing between user and group discovery.
var gamePagePacer = taskqueue.NewUniformPacer(500 * time.Millisecond)
