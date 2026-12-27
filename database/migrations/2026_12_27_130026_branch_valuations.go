package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createBranchValuationTable(ctx context.Context) error {
	return schema.Create(ctx, "branch_valuations", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").References("businesses")
		t.ForeignID("branch_id").References("branches")
		t.ForeignID("variant_id").References("variants")
		t.Decimal("quantity", 20, 6).Default(0)
		t.Decimal("value", 24, 8).Default(0)
		t.BigInteger("revision").Default(0)
		t.Timestamps()
		t.Unique("business_id", "branch_id", "variant_id").Name("inv_26_0_uq")
	})
}
