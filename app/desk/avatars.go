package desk

import (
	"context"

	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/filesystem"
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/image"

	"helpdesk/app/models"
)

// AvatarDisk is where photos of people go: the public disk, because every
// page shows them. The application serves it at /storage.
const AvatarDisk = "public"

// AvatarSize is the side of an avatar in pixels: twice the largest size a
// page shows (48), so it stays sharp on phone screens.
const AvatarSize = 96

// SetAvatar turns any photo into the user's avatar: upright, cut to a
// square from the middle, small, and a JPEG, whatever was uploaded. The
// previous photo is deleted.
func SetAvatar(ctx context.Context, u *models.User, upload *http.UploadedFile) error {
	path, err := image.FromUpload(upload).Orient().Cover(AvatarSize, AvatarSize).ToJpg().Quality(85).Store(ctx, "avatars", AvatarDisk)
	if err != nil {
		return err
	}
	return replaceAvatar(ctx, u, &path)
}

// RemoveAvatar deletes the user's photo; the initials show again.
func RemoveAvatar(ctx context.Context, u *models.User) error { return replaceAvatar(ctx, u, nil) }

func replaceAvatar(ctx context.Context, u *models.User, path *string) error {
	old := u.AvatarPath
	u.AvatarPath = path
	if err := strata.Save(ctx, u); err != nil {
		return err
	}
	if old == nil {
		return nil
	}
	disk, err := filesystem.Drive(AvatarDisk)
	if err != nil {
		return err
	}
	return disk.Delete(ctx, *old)
}
