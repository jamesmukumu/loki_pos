package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createSupplierProductTable(ctx context.Context) error {
	return schema.Create(ctx, "supplier_products", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").References("businesses")
		t.ForeignID("supplier_id").References("suppliers")
		t.ForeignID("variant_id").References("variants")
		t.String("supplier_sku").Length(128).Default("")
		t.ForeignID("conversion_id").References("unit_conversions")
		t.Decimal("unit_cost", 24, 8).Default(0)
		t.Decimal("moq", 20, 6).Default(0)
		t.Decimal("order_multiple", 20, 6).Default(0)
		t.Integer("lead_time_days").Default(0)
		t.Timestamps()
		t.Unique("business_id", "supplier_id", "variant_id").Name("inv_10_0_uq")
	})
}
