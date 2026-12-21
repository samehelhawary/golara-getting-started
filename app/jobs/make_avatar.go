package jobs

import (
	"context"

	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/log"
	"github.com/samehelhawary/golara-framework/queue"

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
