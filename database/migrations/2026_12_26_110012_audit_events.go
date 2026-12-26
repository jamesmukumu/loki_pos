package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAuditEventTable(ctx context.Context) error {
	return schema.Create(ctx, "audit_events", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").Constrained()
		t.BigInteger("branch_id").Unsigned().Default(0)
		t.ForeignID("actor_id").References("memberships")
		t.String("operation").Length(80)
		t.String("resource_type").Length(80)
		t.String("resource_ref").Length(100)
		t.Text("reason")
		t.Text("changes")
		t.String("correlation_id").Length(100)
		t.Index("business_id", "created_at", "id")
		t.Index("business_id", "actor_id", "created_at", "id")
		t.Index("business_id", "resource_type", "resource_ref", "id")
		t.Timestamps()
	})
}
