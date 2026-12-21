package manager

import (
	"github.com/samehelhawary/golara-framework/bridge"
	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/routing"
	"github.com/samehelhawary/golara-framework/validation"

	"helpdesk/app/desk"
	"helpdesk/app/http/requests"
	"helpdesk/app/models"
)

// SavedRepliesController is where managers write the saved replies of
// their shop (episode 70): resources/js/Pages/Manager/Replies.jsx.
type SavedRepliesController struct{}

// Index lists the shop's saved replies.
func (SavedRepliesController) Index(c *http.Ctx) error {
	replies, err := strata.Query[*models.SavedReply](c).OrderBy(models.SavedReplyColName).Get(c)
	if err != nil {
		return err
	}
	return bridge.Render(c, "Manager/Replies", bridge.Props{"replies": replies})
}

// Store saves a new one.
func (SavedRepliesController) Store(c *http.Ctx) error {
	req, err := validation.Validated[requests.SavedReplyRequest](c)
	if err != nil {
		return err
	}
	reply := &models.SavedReply{Name: req.Name, Body: req.Body}
	if err := strata.Save(c, reply); err != nil {
		return err
	}
	return routing.Redirect(c).Route("manager.replies").With("status", "Saved. Agents see "+reply.Name+" on every ticket.").Send()
}

// Update changes one.
func (SavedRepliesController) Update(c *http.Ctx) error {
	reply, err := strata.Query[*models.SavedReply](c).FindOrFail(c, c.Param("reply"))
	if err != nil {
		return err
	}
	req, err := validation.Validated[requests.SavedReplyRequest](c)
	if err != nil {
		return err
	}
	reply.Name, reply.Body = req.Name, req.Body
	if err := strata.Save(c, reply); err != nil {
		return err
	}
	return routing.Redirect(c).Route("manager.replies").With("status", "Saved.").Send()
}

// Destroy deletes one.
func (SavedRepliesController) Destroy(c *http.Ctx) error {
	reply, err := strata.Query[*models.SavedReply](c).FindOrFail(c, c.Param("reply"))
	if err != nil {
		return err
	}
	if err := strata.Delete(c, reply); err != nil {
		return err
	}
	return routing.Redirect(c).Route("manager.replies").With("status", reply.Name+" is deleted.").Send()
}

// Preview renders a body for the sample ticket, as the manager types:
// {"text": "..."} or {"error": "Line 1, column 12: ..."}. It never fails
// for a mistake in the template: that is what it is for.
func (SavedRepliesController) Preview(c *http.Ctx) error {
	reply := &models.SavedReply{Name: "reply", Body: c.InputString("body")}
	text, err := desk.RenderReply(c, reply, desk.SampleReplyData(c))
	if err != nil {
		return c.JSON(200, map[string]any{"error": desk.ReplyError(err)})
	}
	return c.JSON(200, map[string]any{"text": text})
}
