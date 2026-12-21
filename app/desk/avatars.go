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

// UploadDisk keeps a new photo until the worker has made the avatar: the
// private local disk, which the worker shares with the application.
const UploadDisk = "local"

// KeepUpload keeps a new photo as it came, for MakeAvatar, and returns
// its path on UploadDisk. Making the avatar happens on the queue, so the
// page answers at once.
func KeepUpload(ctx context.Context, upload *http.UploadedFile) (string, error) {
	disk, err := filesystem.Drive(UploadDisk)
	if err != nil {
		return "", err
	}
	return disk.PutFile(ctx, "uploads/avatars", upload)
}

// MakeAvatar turns a kept photo into the user's avatar: upright, cut to a
// square from the middle, small, and a JPEG, whatever was uploaded. The
// previous avatar and the kept photo are deleted.
func MakeAvatar(ctx context.Context, u *models.User, kept string) error {
	path, err := image.FromStorage(kept, UploadDisk).Orient().Cover(AvatarSize, AvatarSize).ToJpg().Quality(85).Store(ctx, "avatars", AvatarDisk)
	if err != nil {
		return err
	}
	if err := replaceAvatar(ctx, u, &path); err != nil {
		return err
	}
	return DropUpload(ctx, kept)
}

// DropUpload deletes a kept photo.
func DropUpload(ctx context.Context, kept string) error {
	disk, err := filesystem.Drive(UploadDisk)
	if err != nil {
		return err
	}
	return disk.Delete(ctx, kept)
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
