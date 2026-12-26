package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRoleTable(ctx context.Context) error {
	return schema.Create(ctx, "roles", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").Constrained()
		t.String("key").Length(80)
		t.String("name").Length(100)
		t.Boolean("is_owner").Default(false)
		t.BigInteger("revision").Default(1)
		t.Unique("business_id", "key")
		t.Index("business_id", "id")
		t.Timestamps()
	})
}
