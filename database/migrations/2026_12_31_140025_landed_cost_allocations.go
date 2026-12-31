package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createLandedCostAllocationTable(ctx context.Context) error {
	return schema.Create(ctx, "landed_cost_allocations", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.BigInteger("business_id").Unsigned()
		t.BigInteger("correction_id").Unsigned()
		t.BigInteger("branch_id").Unsigned()
		t.BigInteger("variant_id").Unsigned()
		t.BigInteger("balance_id").Unsigned().Default(0)
		t.BigInteger("fulfillment_id").Unsigned().Default(0)
		t.String("kind").Length(16)
		t.Decimal("quantity", 20, 6).Default(0)
		t.Decimal("returned", 20, 6).Default(0)
		t.Decimal("value", 24, 8)
		t.Decimal("returned_value", 24, 8).Default(0)
		t.String("business_date").Length(10)
		t.Timestamps()
		t.Index("business_id", "fulfillment_id", "id")
		t.Index("business_id", "branch_id", "business_date", "id").Name("lc_branch_date_ix")
	})
}
