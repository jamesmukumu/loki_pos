package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createInvitationTable(ctx context.Context) error {
	return schema.Create(ctx, "invitations", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").Constrained()
		t.String("email")
		t.String("token_digest").Length(64).Unique()
		t.String("status").Length(24)
		t.ForeignID("invited_by").References("memberships")
		t.Timestamp("expires_at")
		t.Timestamp("accepted_at").Nullable()
		t.String("delivery_status").Length(24)
		t.Index("business_id", "email", "status")
		t.Index("status", "expires_at", "id")
		t.Timestamps()
	})
}
