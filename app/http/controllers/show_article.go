package controllers

import (
	"github.com/samehelhawary/golara-framework/errors"
	"github.com/samehelhawary/golara-framework/http"

	"helpdesk/app/help"
	"helpdesk/resources/views"
)

// ShowArticle shows one article of the help centre. It has one job, so it
// has one method.
type ShowArticle struct{ Controller }

// Handle handles GET /help/{article}.
func (ShowArticle) Handle(c *http.Ctx) error {
	article, found, err := help.Find(c, c.Param("article"))
	if err != nil {
		return err
	}
	if !found {
		return errors.Abort(404)
	}
	return http.RenderView(c, 200, views.HelpShow, views.HelpShowData{Article: article})
}
