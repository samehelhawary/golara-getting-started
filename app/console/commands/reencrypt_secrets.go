package commands

import (
	"context"
	"fmt"

	"github.com/samehelhawary/golara-framework/console"
	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/support/str"

	"helpdesk/app/models"
)

// ReencryptSecrets saves the encrypted secrets again (episode 71). After a
// key change, with the old key in APP_PREVIOUS_KEYS, saving encrypts them
// with the new key; then the old key can go.
type ReencryptSecrets struct{}

// Signature is the name of the command.
func (ReencryptSecrets) Signature() string { return "secrets:reencrypt" }

// Description is what the command does, in the list of commands.
func (ReencryptSecrets) Description() string {
	return "Encrypt the stored secrets again with the current APP_KEY"
}

// Handle saves every agent who has a chat room, in every shop.
func (ReencryptSecrets) Handle(ctx context.Context, io *console.IO) error {
	users, err := strata.Query[*models.User](ctx).WithoutGlobalScopes("shop").
		WhereNotNull(models.UserColChatWebhookURL).Get(ctx)
	if err != nil {
		return err
	}
	for _, u := range users {
		if err := strata.Save(ctx, u); err != nil {
			return fmt.Errorf("user %d: %w", u.ID, err)
		}
	}
	io.Components().Info(fmt.Sprintf("%d %s encrypted with the current key.", len(users), str.Plural("secret", len(users))))
	return nil
}
