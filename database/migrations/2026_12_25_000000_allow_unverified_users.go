package migrations

import (
	"context"

	"go.laravel.com/db"
)

func allowUnverifiedUsers(ctx context.Context) error {
	_, err := db.Exec(ctx, "ALTER TABLE users ALTER COLUMN email_verified_at DROP NOT NULL, ALTER COLUMN remember_token DROP NOT NULL")
	return err
}
