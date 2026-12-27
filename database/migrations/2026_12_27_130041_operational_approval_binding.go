package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func operationalApprovalBinding(ctx context.Context) error {
	return schema.Alter(ctx, "approvals", func(t *schema.Blueprint) {
		t.BigInteger("source_document_id").Unsigned().Default(0)
		t.String("source_hash").Length(64).Default("")
		t.Index("business_id", "source_document_id", "status").Name("approval_source_status_index")
	})
}
