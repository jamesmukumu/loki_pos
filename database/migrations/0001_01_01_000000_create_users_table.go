package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createUsersTable(ctx context.Context) error {
	return schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.String("email").Unique()
		table.Timestamp("email_verified_at")
		table.String("password")
		table.Enum("sex", "male", "female", "bisexual", "rather not say").Default("rather not say")
		table.String("phone_number").Unique()
		table.String("remember_token").Length(100)
		table.Timestamp("created_at")
		table.Timestamp("updated_at")
		table.SoftDeletes()
		table.Boolean("is_admin").Default(false)

	})
}
