package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createVariantTable(ctx context.Context) error {
	return schema.Create(ctx, "variants", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").References("businesses")
		t.ForeignID("product_id").References("products")
		t.String("name").Length(255).Default("")
		t.String("sku").Length(64).Default("")
		t.Text("attributes")
		t.ForeignID("base_unit_id").References("inventory_units")
		t.String("tracking").Length(16).Default("")
		t.Boolean("stock_tracked").Default(false)
		t.String("status").Length(24).Default("")
		t.BigInteger("revision").Default(0)
		t.Timestamps()
		t.Unique("business_id", "sku").Name("inv_4_0_uq")
		t.Index("business_id", "product_id", "status", "id").Name("inv_4_1_ix")
	})
}
