package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func actionInvitationIndex(ctx context.Context) error {
	return schema.Alter(ctx, "invitations", func(t *schema.Blueprint) {
		t.Index("business_id", "status", "expires_at", "id").Name("invitations_action_expiry_index")
		t.Index("business_id", "status", "delivery_status", "expires_at").Name("invitations_action_delivery_index")
	})
}

func actionLocationIndex(ctx context.Context) error {
	return schema.Alter(ctx, "locations", func(t *schema.Blueprint) {
		t.Index("business_id", "status", "branch_id").Name("locations_active_branch_index")
	})
}
