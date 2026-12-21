package migrations

import (
	"context"

	"github.com/samehelhawary/golara-framework/crypt"
	"github.com/samehelhawary/golara-framework/database"
	"github.com/samehelhawary/golara-framework/database/migrate"
	"github.com/samehelhawary/golara-framework/database/query"
	"github.com/samehelhawary/golara-framework/database/schema"
	"github.com/samehelhawary/golara-framework/foundation"
)

// The agents' chat room addresses are secrets: anyone who has one can post
// in the room. From episode 71 they are stored encrypted.
func init() {
	migrate.Register("2026_12_21_151105_encrypt_chat_webhook_url_in_users_table",
		// Run the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			// An encrypted address is about 200 characters longer than the
			// address: the column becomes text.
			if err := s.Table(ctx, "users", func(t *schema.Blueprint) {
				t.Text("chat_webhook_url").Nullable().Change()
			}); err != nil {
				return err
			}
			// The addresses saved before are plain text, and the model can't
			// read them: encrypt them here.
			return eachChatRoom(ctx, s, (*crypt.Encrypter).EncryptString)
		},
		// Reverse the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			if err := eachChatRoom(ctx, s, (*crypt.Encrypter).DecryptString); err != nil {
				return err
			}
			return s.Table(ctx, "users", func(t *schema.Blueprint) {
				t.String("chat_webhook_url").Nullable().Change()
			})
		},
	)
}

// eachChatRoom rewrites every saved chat room address with change: encrypt
// or decrypt, with the application's key.
func eachChatRoom(ctx context.Context, s *schema.Builder, change func(*crypt.Encrypter, string) (string, error)) error {
	enc, err := foundation.FromContext(ctx).Encrypter()
	if err != nil {
		return err
	}
	conn := s.Connection()
	_, err = query.Table(conn, "users").WhereNotNull("chat_webhook_url").
		EachByID(ctx, func(r database.Record, _ int) error {
			url, err := change(enc, r.Value("chat_webhook_url").(string))
			if err != nil {
				return err
			}
			_, err = query.Table(conn, "users").Where("id", r.Value("id")).Update(ctx, map[string]any{"chat_webhook_url": url})
			return err
		}, 100, "id", "id")
	return err
}
