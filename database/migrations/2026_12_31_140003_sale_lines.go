package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createSaleLineTable(ctx context.Context) error {
	return schema.Create(ctx, "sale_lines", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.BigInteger("business_id").Unsigned().Default(0)
		t.BigInteger("sale_id").Unsigned().Default(0)
		t.BigInteger("variant_id").Unsigned().Default(0)
		t.BigInteger("conversion_id").Unsigned().Default(0)
		t.BigInteger("lot_id").Unsigned().Default(0)
		t.BigInteger("serial_id").Unsigned().Default(0)
		t.String("sku").Length(255).Default("")
		t.String("name").Length(255).Default("")
		t.BigInteger("category_id").Unsigned().Default(0)
		t.Decimal("quantity", 20, 6).Default(0)
		t.Decimal("fulfilled", 20, 6).Default(0)
		t.Decimal("returned", 20, 6).Default(0)
		t.BigInteger("unit_price_minor").Default(0)
		t.BigInteger("discount_minor").Default(0)
		t.Decimal("tax_rate", 20, 6).Default(0)
		t.BigInteger("net_minor").Default(0)
		t.BigInteger("tax_minor").Default(0)
		t.BigInteger("total_minor").Default(0)
		t.Timestamps()
		t.Index("business_id", "sale_id", "id").Name("batch3_3_0_ix")
	})
}
