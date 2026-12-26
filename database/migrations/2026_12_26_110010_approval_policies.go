package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createApprovalPolicyTable(ctx context.Context) error {
	return schema.Create(ctx, "approval_policies", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").Constrained()
		t.String("operation").Length(80)
		t.BigInteger("threshold_minor").Default(0)
		t.Boolean("independent").Default(true)
		t.BigInteger("revision").Default(1)
		t.Unique("business_id", "operation")
		t.Timestamps()
	})
}
