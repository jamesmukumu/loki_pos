package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createSaleFulfillmentTable(ctx context.Context) error {
	return schema.Create(ctx, "sale_fulfillments", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.BigInteger("business_id").Unsigned().Default(0)
		t.BigInteger("sale_id").Unsigned().Default(0)
		t.BigInteger("sale_line_id").Unsigned().Default(0)
		t.BigInteger("stock_line_id").Unsigned().Default(0)
		t.Decimal("quantity", 20, 6).Default(0)
		t.Decimal("returned", 20, 6).Default(0)
		t.Decimal("value", 24, 8).Default(0)
		t.Decimal("returned_value", 24, 8).Default(0)
		t.BigInteger("net_minor").Default(0)
		t.BigInteger("tax_minor").Default(0)
		t.BigInteger("total_minor").Default(0)
		t.BigInteger("returned_minor").Default(0)
		t.Timestamps()
		t.Index("business_id", "sale_id", "id").Name("batch3_4_0_ix")
		t.Unique("business_id", "stock_line_id").Name("batch3_4_0_uq")
	})
}
