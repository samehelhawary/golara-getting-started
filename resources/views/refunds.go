package views

import (
	"github.com/samehelhawary/golara-framework/katana"

	"helpdesk/app/enums"
	"helpdesk/app/models"
)

// refundBadge is the look and the word of a refund's state.
func refundBadge(r *models.Refund) (kind, label string) {
	switch r.Status {
	case models.RefundWaiting:
		return "soon", "Waiting for a manager"
	case models.RefundApproved:
		return "ok", "Approved, paying…"
	case models.RefundPaid:
		return "ok", "Paid"
	case models.RefundDeclined:
		return "late", "Declined"
	case models.RefundExpired:
		return "late", "Nobody decided"
	default:
		return "", "Withdrawn"
	}
}

func refundKind(r *models.Refund) string  { k, _ := refundBadge(r); return k }
func refundLabel(r *models.Refund) string { _, l := refundBadge(r); return l }

// refundLine says who did what: "Asked by Grace Hopper · approved by
// Margaret Hamilton".
func refundLine(r *models.Refund) string {
	line := "Asked by " + nameOf(r.Agent)
	switch r.Status {
	case models.RefundApproved, models.RefundPaid:
		if r.DecidedBy == nil {
			return line + " · approved by Porter: nobody decided in 3 days"
		}
		line += " · approved by " + nameOf(r.Decider)
	case models.RefundExpired:
		line += " · nobody decided in 3 days"
	case models.RefundDeclined:
		line += " · declined by " + nameOf(r.Decider)
	}
	return line
}

func nameOf(u *models.User) string {
	if u == nil {
		return "someone who left"
	}
	return u.Name
}

// canDecide: managers (admins) approve and decline refunds.
func canDecide(w *katana.Writer) bool {
	u := currentUser(w)
	return u != nil && u.Role == enums.RoleAdmin
}

// askedIt says whether the signed-in agent asked for this refund.
func askedIt(w *katana.Writer, r *models.Refund) bool {
	u := currentUser(w)
	return u != nil && r.AgentID != nil && *r.AgentID == u.ID
}

// refundOpen says whether one of the ticket's refunds isn't finished yet:
// then nobody asks for another.
func refundOpen(t *models.Ticket) bool {
	for _, r := range t.Refunds {
		if r.Open() {
			return true
		}
	}
	return false
}
