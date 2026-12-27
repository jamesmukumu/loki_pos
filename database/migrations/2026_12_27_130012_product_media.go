package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createProductMediaTable(ctx context.Context) error {
	return schema.Create(ctx, "product_media", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").References("businesses")
		t.ForeignID("product_id").References("products")
		t.ForeignID("asset_id").References("media_assets")
		t.Integer("position").Default(0)
		t.Boolean("primary").Default(false)
		t.String("alt").Length(255).Default("")
		t.Timestamps()
		t.Unique("business_id", "product_id", "asset_id").Name("inv_12_0_uq")
		t.Index("business_id", "product_id", "position", "id").Name("inv_12_1_ix")
	})
}
