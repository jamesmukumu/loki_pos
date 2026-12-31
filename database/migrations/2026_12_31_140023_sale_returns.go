package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createSaleReturnTable(ctx context.Context) error {
	return schema.Create(ctx, "sale_returns", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.BigInteger("business_id").Unsigned()
		t.BigInteger("fulfillment_id").Unsigned()
		t.BigInteger("stock_line_id").Unsigned()
		t.Decimal("quantity", 20, 6)
		t.Decimal("value", 24, 8)
		t.BigInteger("net_minor")
		t.BigInteger("total_minor")
		t.Timestamps()
		t.Unique("business_id", "stock_line_id")
		t.Index("business_id", "fulfillment_id", "id")
	})
}
