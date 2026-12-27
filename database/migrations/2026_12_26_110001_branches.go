package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBranchTable(ctx context.Context) error {
	return schema.Create(ctx, "branches", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").Constrained()
		t.String("code").Length(40)
		t.String("name")
		t.String("timezone").Length(80)
		t.String("status").Length(24)
		t.Unique("business_id", "code")
		t.Index("business_id", "status", "id")
		t.Timestamps()
	})
}
