package manager

import (
	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/feature"
	"github.com/samehelhawary/golara-framework/http"
	"github.com/samehelhawary/golara-framework/routing"

	"helpdesk/app/desk"
	"helpdesk/app/enums"
	"helpdesk/app/models"
)

// FeaturesController turns suggested replies on and off for agents, from
// the agents page (episode 68): no deploy, the database keeps it.
type FeaturesController struct{}

// Agent turns them on or off for one agent:
// PUT /manager/agents/2/suggestions with {"on": true}.
func (FeaturesController) Agent(c *http.Ctx) error {
	agent, err := strata.Query[*models.User](c).WhereIn(models.UserColRole, []any{enums.RoleAgent, enums.RoleAdmin}).FindOrFail(c, c.Param("user"))
	if err != nil {
		return err
	}
	if c.Boolean("on") {
		err = feature.For(agent).Activate(c, desk.SuggestedReplies)
	} else {
		err = feature.For(agent).Deactivate(c, desk.SuggestedReplies)
	}
	if err != nil {
		return err
	}
	return routing.Redirect(c).Route("manager.agents").Send()
}

// Desk turns them on for the whole desk team: every agent and admin.
func (FeaturesController) Desk(c *http.Ctx) error {
	staff, err := strata.Query[*models.User](c).WhereIn(models.UserColRole, []any{enums.RoleAgent, enums.RoleAdmin}).Get(c)
	if err != nil {
		return err
	}
	for _, u := range staff {
		if err := feature.For(u).Activate(c, desk.SuggestedReplies); err != nil {
			return err
		}
	}
	return routing.Redirect(c).Route("manager.agents").Send()
}
