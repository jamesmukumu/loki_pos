package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createBarcodeTable(ctx context.Context) error {
	return schema.Create(ctx, "barcodes", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").References("businesses")
		t.ForeignID("variant_id").References("variants")
		t.String("value").Length(128).Default("")
		t.String("format").Length(24).Default("")
		t.String("lookup_key").Length(128).Default("")
		t.ForeignID("conversion_id").References("unit_conversions")
		t.BigInteger("version").Default(0)
		t.String("status").Length(24).Default("")
		t.Timestamps()
		t.Index("business_id", "variant_id", "status", "id").Name("inv_7_0_ix")
		t.Index("business_id", "lookup_key", "version").Name("inv_7_1_ix")
	})
}
