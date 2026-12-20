package deadline

import (
	"context"
	"errors"
	"testing"
	"time"
)

// The week of Christmas 2026: the 25th is a Friday.
func day(d, hour int) time.Time {
	return time.Date(2026, time.December, d, hour, 0, 0, 0, time.UTC)
}

func TestSetDue(t *testing.T) {
	tests := []struct {
		name     string
		priority string
		created  time.Time
		want     time.Time
	}{
		{"urgent, the same morning", "urgent", day(21, 9), day(21, 11)},
		{"exactly at closing time", "urgent", day(21, 16), day(21, 18)},
		{"the rest goes to the next day", "urgent", day(21, 17), day(22, 9)},
		{"one working day", "normal", day(21, 9), day(22, 9)},
		{"before we open", "urgent", day(21, 5), day(21, 10)},
		{"after we close", "urgent", day(21, 20), day(22, 10)},
		{"over Christmas and the weekend", "urgent", day(24, 17), day(28, 9)},
		{"sent on a Sunday", "high", day(20, 12), day(21, 16)},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ticket := Ticket{Priority: test.priority, Created: test.created}
			if err := Default.SetDue(&ticket); err != nil {
				t.Fatal(err)
			}
			if !ticket.Due.Equal(test.want) {
				t.Errorf("due %v, want %v", ticket.Due, test.want)
			}
		})
	}
}

func TestUnknownPriority(t *testing.T) {
	err := Default.SetDue(&Ticket{Priority: "asap"})
	if !errors.Is(err, ErrUnknownPriority) {
		t.Errorf("got %v, want ErrUnknownPriority", err)
	}
}

func TestNeverOpen(t *testing.T) {
	closed := Policy{Urgent: 2}
	err := closed.SetDue(&Ticket{Priority: "urgent", Created: day(21, 9)})
	if !errors.Is(err, ErrNeverOpen) {
		t.Errorf("got %v, want ErrNeverOpen", err)
	}
}

// stoppedClock always shows the same time.
type stoppedClock struct{ at time.Time }

func (c stoppedClock) Now() time.Time { return c.at }

func TestLate(t *testing.T) {
	ticket := Ticket{Due: day(21, 11)}
	if ticket.Late(stoppedClock{day(21, 10)}) {
		t.Error("late an hour before it is due")
	}
	if !ticket.Late(stoppedClock{day(21, 12)}) {
		t.Error("not late an hour after it was due")
	}
}

// A web server answers many people at once, so the policy must work for all
// of them at the same time.
func TestManyAtOnce(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	results := make(chan time.Time)
	for range 20 {
		go func() {
			ticket := Ticket{Priority: "urgent", Created: day(21, 9)}
			_ = Default.SetDue(&ticket)
			results <- ticket.Due
		}()
	}

	for range 20 {
		select {
		case due := <-results:
			if !due.Equal(day(21, 11)) {
				t.Errorf("due %v, want %v", due, day(21, 11))
			}
		case <-ctx.Done():
			t.Fatal("it took too long:", ctx.Err())
		}
	}
}
