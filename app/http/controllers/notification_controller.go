package controllers

import (
	"github.com/samehelhawary/golara-framework/errors"
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/notify"
	"github.com/samehelhawary/golara-framework/routing"

	"helpdesk/resources/views"
)

// NotificationController is the bell: the news of the signed-in agent.
type NotificationController struct{ Controller }

// Index lists the news, newest first: GET /notifications.
func (NotificationController) Index(c *http.Ctx) error {
	user, err := currentUser(c)
	if err != nil {
		return err
	}
	news, err := notify.NotificationsOf(c, notify.ModelRoute(user)).Limit(50).Get(c)
	if err != nil {
		return err
	}
	return http.RenderView(c, 200, views.NotificationsIndex, views.NotificationsIndexData{News: news})
}

// Open marks one piece of news read and goes where it points:
// GET /notifications/{id}. Only the user's own news is found.
func (NotificationController) Open(c *http.Ctx) error {
	user, err := currentUser(c)
	if err != nil {
		return err
	}
	n, found, err := notify.NotificationsOf(c, notify.ModelRoute(user)).WhereKey(c.Param("id")).First(c)
	if err != nil {
		return err
	}
	if !found {
		return errors.Abort(404)
	}
	if err := n.MarkAsRead(c); err != nil {
		return err
	}
	link, _ := n.Data.V["link"].(string)
	if link == "" {
		return routing.Redirect(c).Route("notifications.index").Send()
	}
	return routing.Redirect(c).To(link).Send()
}

// ReadAll marks all the news read: POST /notifications/read.
func (NotificationController) ReadAll(c *http.Ctx) error {
	user, err := currentUser(c)
	if err != nil {
		return err
	}
	unread, err := notify.UnreadNotificationsOf(c, notify.ModelRoute(user)).Get(c)
	if err != nil {
		return err
	}
	if err := notify.MarkAllAsRead(c, unread); err != nil {
		return err
	}
	return routing.Redirect(c).Route("notifications.index").Send()
}
