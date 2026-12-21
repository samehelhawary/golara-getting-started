package jobs

import (
	"context"
	"strconv"
	"time"

	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/log"
	"github.com/samehelhawary/golara-framework/queue"
	"github.com/samehelhawary/golara-framework/queue/middleware"

	"helpdesk/app/desk"
	"helpdesk/app/models"
)

func init() { queue.Register[MakeAvatar]("jobs.MakeAvatar") }

// MakeAvatar makes a user's avatar from the photo they uploaded, on the
// queue: dispatch it with bus.Dispatch(ctx, jobs.MakeAvatar{...}). The job
// is stored as JSON, so it keeps the user's number and the photo's path,
// not the user or the photo.
type MakeAvatar struct {
	UserID int64  `json:"user_id"`
	Photo  string `json:"photo"` // on desk.UploadDisk
}

// Options: a job that waits for the lock below is put back and counts an
// attempt, so it gets a few.
func (MakeAvatar) Options() queue.Options {
	return queue.Options{Tries: 3, Backoff: []time.Duration{5 * time.Second}}
}

// Middleware: never two avatars of one person at once. Each one replaces
// the previous photo, so two quick uploads running together could delete
// the photo the other just saved. The second waits five seconds instead.
func (j MakeAvatar) Middleware() []queue.Middleware {
	return []queue.Middleware{
		middleware.WithoutOverlapping(strconv.FormatInt(j.UserID, 10)).ReleaseAfter(5 * time.Second).ExpireAfter(time.Minute),
	}
}

// Handle makes the avatar. A user who deleted their account meanwhile
// needs none: their photo just goes.
func (j MakeAvatar) Handle(ctx context.Context) error {
	user, found, err := strata.Query[*models.User](ctx).Find(ctx, j.UserID)
	if err != nil {
		return err
	}
	if !found {
		log.Info(ctx, "avatar: the user is gone", "user", j.UserID)
		return desk.DropUpload(ctx, j.Photo)
	}
	return desk.MakeAvatar(ctx, user, j.Photo)
}
