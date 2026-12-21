package feature

import (
	"fmt"
	"testing"
	"time"

	"github.com/samehelhawary/golara-framework/http/client"
	gtest "github.com/samehelhawary/golara-framework/testing"

	"helpdesk/bootstrap"
)

// A bad day: the chat tool is down for every attempt of an urgent ticket's
// message. The job is retried after 10 seconds, 30 seconds and a minute,
// fails after the fifth attempt, and waits in failed_jobs; queue:retry
// sends it once the chat tool is back. The jobs go through the database
// queue and a real worker, and the clock moves between the attempts.
func TestTheRoomHearsAfterABadDay(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase(), withRoom,
		gtest.Config("queue.default", "database"),
		gtest.Config("queue.failed.driver", "database-uuids"))
	gtest.FakeMail(app)
	gtest.FakeSleep(app)
	down := client.Sequence()
	for range 5 * 3 { // five attempts, and the channel's three tries in each
		down.PushStatus(503)
	}
	room := gtest.FakeHTTP(app, client.FakeMap{"chat.test/hooks/*": down.Push("ok")}).PreventStrayRequests()
	app.FreezeTime()

	app.Post("/tickets", urgent()).AssertSessionHasNoErrors()
	room.AssertNothingSent(t) // the worker sends it, not the request

	for i, wait := range []time.Duration{0, 10 * time.Second, 30 * time.Second, time.Minute, time.Minute} {
		app.Travel(wait)
		app.Command("queue:work --stop-when-empty").AssertExitCode(0)
		room.AssertSentCount(t, 3*(i+1))
		if i < 4 {
			app.AssertDatabaseCount("failed_jobs", 0)
		}
	}
	app.AssertDatabaseCount("failed_jobs", 1).AssertDatabaseCount("jobs", 0)

	app.Command("queue:retry all").AssertExitCode(0)
	app.Command("queue:work --stop-when-empty").AssertExitCode(0)
	room.AssertSentCount(t, 16)
	app.AssertDatabaseCount("failed_jobs", 0)
}

// Two avatars of one person never run at once: while one holds the lock,
// the other is put back for five seconds, then runs.
func TestOneAvatarAtATime(t *testing.T) {
	app := gtest.NewApp(t, bootstrap.App, gtest.RefreshDatabase(),
		gtest.Config("queue.default", "database"))
	gtest.FakeStorage(app, "local")
	gtest.FakeStorage(app, "public")
	me := signIn(t, app)
	app.FreezeTime()

	store, err := app.Cache().Store()
	if err != nil {
		t.Fatal(err)
	}
	busy := store.Lock(fmt.Sprintf("laravel-queue-overlap:jobs.MakeAvatar:%d", me.ID), time.Minute)
	if ok, err := busy.Get(app.Context()); !ok || err != nil {
		t.Fatalf("lock: %v %v", ok, err)
	}

	app.Post("/profile/avatar", map[string]any{"avatar": bigPhoto(t, 1200, 800)}).AssertSessionHasNoErrors()
	app.Command("queue:work --stop-when-empty").AssertExitCode(0)
	app.AssertDatabaseCount("jobs", 1) // put back, not failed
	if reload(t, app, me).AvatarPath != nil {
		t.Fatal("the avatar was made while another one ran")
	}

	if _, err := busy.Release(app.Context()); err != nil {
		t.Fatal(err)
	}
	app.Travel(5 * time.Second)
	app.Command("queue:work --stop-when-empty").AssertExitCode(0)
	app.AssertDatabaseCount("jobs", 0)
	if reload(t, app, me).AvatarPath == nil {
		t.Fatal("no avatar after the lock was free")
	}
}
