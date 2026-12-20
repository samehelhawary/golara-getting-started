package controllers

import "github.com/samehelhawary/golara-framework/http"

// ShowArticle shows one article of the help centre. It has one job, so it
// has one method.
type ShowArticle struct{ Controller }

// Handle handles GET /help/{article}.
func (ShowArticle) Handle(c *http.Ctx) error {
	return c.String(200, "The article: "+c.Param("article"))
}
