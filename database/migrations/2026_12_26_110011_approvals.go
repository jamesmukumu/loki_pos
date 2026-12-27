package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createApprovalTable(ctx context.Context) error {
	return schema.Create(ctx, "approvals", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").Constrained()
		t.BigInteger("branch_id").Unsigned().Default(0)
		t.String("operation").Length(80)
		t.String("document_ref").Length(100)
		t.BigInteger("document_revision")
		t.BigInteger("amount_minor")
		t.BigInteger("policy_revision")
		t.ForeignID("requested_by").References("memberships")
		t.ForeignID("decided_by").Nullable().References("memberships")
		t.String("status").Length(24)
		t.Text("reason")
		t.Timestamp("decided_at").Nullable()
		t.Unique("business_id", "operation", "document_ref", "document_revision").Name("approvals_document_revision_unique")
		t.Index("business_id", "status", "id")
		t.Index("business_id", "decided_by", "status", "id")
		t.Timestamps()
	})
}
