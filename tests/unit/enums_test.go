package unit

import (
	"testing"
	"time"

	"helpdesk/app/casts"
	"helpdesk/app/deadline"
	"helpdesk/app/enums"
	"helpdesk/app/models"
)

func TestEnumsKnowWhatTheyMean(t *testing.T) {
	if enums.PriorityUrgent.Label() != "Urgent" || enums.StatusWaiting.Label() != "Waiting for customer" {
		t.Errorf("labels: %q, %q", enums.PriorityUrgent.Label(), enums.StatusWaiting.Label())
	}
	if enums.StatusNew.Badge() != "ok" || enums.StatusOpen.Badge() != "" {
		t.Error("only new tickets get the green badge")
	}
	if h, err := enums.PriorityHigh.Hours(); err != nil || h != 8 {
		t.Errorf("high: %d hours, %v", h, err)
	}
	if _, err := enums.Priority("someday").Hours(); err == nil {
		t.Error("an unknown priority has hours")
	}
}

func TestATicketKnowsWhenItIsDue(t *testing.T) {
	// Friday 16:00: two working hours left that day, so a high ticket
	// (8 hours) is due on Monday at 14:00.
	friday := time.Date(2027, 1, 8, 16, 0, 0, 0, time.UTC)
	ticket := &models.Ticket{Subject: "Gears skip", Priority: enums.PriorityHigh}
	if err := ticket.ScheduleFrom(deadline.Default, friday); err != nil {
		t.Fatal(err)
	}
	if want := time.Date(2027, 1, 11, 14, 0, 0, 0, time.UTC); !ticket.DueAt.Equal(want) {
		t.Errorf("due %v, want %v", ticket.DueAt, want)
	}
}

func TestThePhoneCast(t *testing.T) {
	for typed, want := range map[string]string{
		"0031 6-12345678":     "+31612345678",
		"+31 (0)6 1234 5678":  "+31612345678",
		"+44 (0)20 7946 0018": "+442079460018",
	} {
		p := casts.ParsePhone(typed)
		if p.Number != want {
			t.Errorf("%q: %q, want %q", typed, p.Number, want)
		}
	}
	if s := casts.ParsePhone("0031 6-12345678").String(); s != "+31 612 345 678" {
		t.Errorf("shown as %q", s)
	}
	c := &models.Customer{}
	c.SetPhone("  ")
	if c.Phone != nil {
		t.Error("an empty number is no number (NULL)")
	}
}
