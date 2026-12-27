package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createBranchAssortmentTable(ctx context.Context) error {
	return schema.Create(ctx, "branch_assortments", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").References("businesses")
		t.ForeignID("branch_id").References("branches")
		t.ForeignID("variant_id").References("variants")
		t.Boolean("enabled").Default(false)
		t.Decimal("minimum", 20, 6).Default(0)
		t.Decimal("maximum", 20, 6).Default(0)
		t.Decimal("safety_stock", 20, 6).Default(0)
		t.BigInteger("supplier_id").Unsigned().Default(0)
		t.Integer("lead_time_days").Default(0)
		t.Timestamps()
		t.Unique("business_id", "branch_id", "variant_id").Name("inv_8_0_uq")
	})
}
