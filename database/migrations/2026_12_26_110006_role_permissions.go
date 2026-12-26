package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRolePermissionTable(ctx context.Context) error {
	return schema.Create(ctx, "role_permissions", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").Constrained()
		t.ForeignID("role_id").Constrained()
		t.String("permission_key").Length(100)
		t.Foreign("permission_key").References("permissions", "key")
		t.Unique("role_id", "permission_key")
		t.Index("business_id", "role_id")
		t.Index("permission_key", "role_id")
		t.Timestamps()
	})
}
