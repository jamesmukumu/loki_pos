package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createDailyFactTable(ctx context.Context) error {
	return schema.Create(ctx, "daily_facts", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.BigInteger("business_id").Unsigned().Default(0)
		t.BigInteger("branch_id").Unsigned().Default(0)
		t.BigInteger("variant_id").Unsigned().Default(0)
		t.String("business_date").Length(10).Default("")
		t.Decimal("net_units", 20, 6).Default(0)
		t.BigInteger("net_revenue_minor").Default(0)
		t.Decimal("cogs", 24, 8).Default(0)
		t.Decimal("owned_value", 24, 8).Default(0)
		t.Timestamps()
		t.Unique("business_id", "branch_id", "variant_id", "business_date").Name("batch3_21_0_uq")
	})
}
