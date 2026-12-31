package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createInventoryPeriodTable(ctx context.Context) error {
	return schema.Create(ctx, "inventory_periods", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.BigInteger("business_id").Unsigned().Default(0)
		t.BigInteger("branch_id").Unsigned().Default(0)
		t.String("closed_through").Length(10).Default("")
		t.BigInteger("closed_by").Unsigned().Default(0)
		t.Timestamps()
		t.Unique("business_id", "branch_id").Name("batch3_18_0_uq")
	})
}
