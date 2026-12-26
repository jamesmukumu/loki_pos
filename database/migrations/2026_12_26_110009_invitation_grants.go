package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createInvitationGrantTable(ctx context.Context) error {
	return schema.Create(ctx, "invitation_grants", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").Constrained()
		t.ForeignID("invitation_id").Constrained()
		t.ForeignID("role_id").Constrained()
		t.BigInteger("branch_id").Unsigned().Default(0)
		t.Unique("invitation_id", "role_id", "branch_id")
		t.Index("business_id", "invitation_id")
		t.Timestamps()
	})
}
