package feature

import (
	"bytes"
	stdimage "image"
	"image/color"
	"image/jpeg"
	_ "image/png"
	"strings"
	"testing"

	"github.com/samehelhawary/golara-framework/bus"
	"github.com/samehelhawary/golara-framework/database/strata"
	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/app/jobs"
	"helpdesk/app/models"
	"helpdesk/bootstrap"
)

// bigPhoto is a JPEG of w by h pixels, like one from a phone.
func bigPhoto(t *testing.T, w, h int) *gtest.File {
	t.Helper()
	img := stdimage.NewRGBA(stdimage.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.Set(x, y, color.RGBA{R: uint8(x), G: uint8(y), B: 120, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	return gtest.FakeFile("me.jpg", buf.Bytes())
}

func reload(t *testing.T, app *gtest.App, u *models.User) *models.User {
	t.Helper()
	fresh, err := strata.Query[*models.User](app.Context()).FindOrFail(app.Context(), u.ID)
	if err != nil {
		t.Fatal(err)
	}
	return fresh
}

// Any photo becomes a small square JPEG on the public disk, and the old
// one goes.
func TestAPhotoBecomesASmallSquareAvatar(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	disk := gtest.FakeStorage(app, "public")
	me := signIn(t, app)

	app.Post("/profile/avatar", map[string]any{"avatar": bigPhoto(t, 1200, 800)}).
		AssertSessionHasNoErrors().AssertRedirect("/profile")
	// The job made the avatar on its own copy of the user (the tests run
	// jobs at once, on the "sync" connection): sign in with a fresh one,
	// as every real request does.
	me = reload(t, app, me)
	app.ActingAs(me)
	if me.AvatarPath == nil {
		t.Fatal("no avatar_path")
	}
	first := *me.AvatarPath
	disk.AssertExists(t, first)
	b, err := disk.Get(app.Context(), first)
	if err != nil {
		t.Fatal(err)
	}
	cfg, format, err := stdimage.DecodeConfig(bytes.NewReader(b))
	if err != nil || format != "jpeg" || cfg.Width != 96 || cfg.Height != 96 {
		t.Errorf("the avatar is %s %dx%d (%v)", format, cfg.Width, cfg.Height, err)
	}
	app.Get("/profile").AssertSee(me.AvatarURL(), "Remove photo")

	app.Post("/profile/avatar", map[string]any{"avatar": photo(t, "small.png")}).AssertSessionHasErrors(
		map[string]any{"avatar": "The photo needs at least 96 by 96 pixels."})
	app.Post("/profile/avatar", map[string]any{"avatar": receipt()}).AssertSessionHasErrors(
		map[string]any{"avatar": "That isn't a photo. Choose a JPG, PNG, GIF or WebP."})

	app.Post("/profile/avatar", map[string]any{"avatar": bigPhoto(t, 300, 600)}).AssertSessionHasNoErrors()
	disk.AssertMissing(t, first)
	disk.AssertCount(t, "avatars", 1)

	app.ActingAs(reload(t, app, me)).Delete("/profile/avatar", nil).AssertRedirect("/profile")
	if reload(t, app, me).AvatarPath != nil {
		t.Error("the photo is still set")
	}
	disk.AssertCount(t, "avatars", 0)
}

// The team sees the photo next to the agent's replies.
func TestTheConversationShowsPhotos(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	gtest.FakeStorage(app, "public")
	gtest.FakeStorage(app, "")
	app.Seed("StorySeeder")
	me := signIn(t, app)
	app.Post("/profile/avatar", map[string]any{"avatar": bigPhoto(t, 400, 400)}).AssertSessionHasNoErrors()
	bent := ticketURL(t, app, "Front wheel arrived bent")
	app.Post(bent+"/replies", map[string]any{"message": "A new wheel is on its way."}).AssertSessionHasNoErrors()
	app.Get(bent).AssertSee("A new wheel is on its way.", reload(t, app, me).AvatarURL())
}

// The photo goes to the queue: the page answers before the avatar exists,
// and the job knows whose photo it is and where it waits.
func TestAPhotoGoesToTheQueue(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase())
	gtest.FakeStorage(app, "local")
	jobsBus := gtest.FakeBus(app)
	me := signIn(t, app)

	app.Post("/profile/avatar", map[string]any{"avatar": bigPhoto(t, 1200, 800)}).
		AssertSessionHas("status", "Thanks! Your photo shows in a moment.")

	bus.AssertDispatched(t, jobsBus, func(j jobs.MakeAvatar) bool {
		return j.UserID == me.ID && strings.HasPrefix(j.Photo, "uploads/avatars/")
	})
	if reload(t, app, me).AvatarPath != nil {
		t.Error("the avatar was made during the request")
	}
}
