package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMembershipTable(ctx context.Context) error {
	return schema.Create(ctx, "memberships", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").Constrained()
		t.ForeignID("user_id").Constrained()
		t.String("status").Length(24)
		t.BigInteger("authz_revision").Default(1)
		t.Unique("business_id", "user_id")
		t.Index("user_id", "status", "business_id")
		t.Index("business_id", "status", "id")
		t.Timestamps()
	})
}
