package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRoleAssignmentTable(ctx context.Context) error {
	return schema.Create(ctx, "role_assignments", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").Constrained()
		t.ForeignID("membership_id").Constrained()
		t.ForeignID("role_id").Constrained()
		t.BigInteger("branch_id").Unsigned().Default(0)
		t.Unique("membership_id", "role_id", "branch_id")
		t.Index("business_id", "membership_id", "branch_id")
		t.Index("role_id", "membership_id")
		t.Timestamps()
	})
}
