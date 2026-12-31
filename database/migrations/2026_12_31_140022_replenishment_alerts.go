package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createReplenishmentAlertTable(ctx context.Context) error {
	return schema.Create(ctx, "replenishment_alerts", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.BigInteger("business_id").Unsigned().Default(0)
		t.BigInteger("branch_id").Unsigned().Default(0)
		t.BigInteger("variant_id").Unsigned().Default(0)
		t.String("condition").Length(255).Default("")
		t.String("status").Length(255).Default("")
		t.Decimal("quantity", 20, 6).Default(0)
		t.Timestamps()
		t.Unique("business_id", "branch_id", "variant_id", "condition").Name("batch3_22_0_uq")
	})
}
