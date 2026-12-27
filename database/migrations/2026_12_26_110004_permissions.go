package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPermissionTable(ctx context.Context) error {
	return schema.Create(ctx, "permissions", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.String("key").Length(100).Unique()
		t.String("module").Length(40)
		t.String("description")
		t.Index("module", "key")
		t.Timestamps()
	})
}
