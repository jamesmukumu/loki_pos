package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func allowUnverifiedUsers(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Timestamp("email_verified_at").Nullable().Change()
		table.String("remember_token").Length(100).Nullable().Change()
	})
}
