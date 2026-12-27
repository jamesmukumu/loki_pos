package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createVariantMediaTable(ctx context.Context) error {
	return schema.Create(ctx, "variant_media", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").References("businesses")
		t.ForeignID("variant_id").References("variants")
		t.ForeignID("asset_id").References("media_assets")
		t.Integer("position").Default(0)
		t.Boolean("primary").Default(false)
		t.String("alt").Length(255).Default("")
		t.Timestamps()
		t.Unique("business_id", "variant_id", "asset_id").Name("inv_13_0_uq")
		t.Index("business_id", "variant_id", "position", "id").Name("inv_13_1_ix")
	})
}
