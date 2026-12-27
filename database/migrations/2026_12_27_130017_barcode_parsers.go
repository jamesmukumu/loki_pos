package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createBarcodeParserTable(ctx context.Context) error {
	return schema.Create(ctx, "barcode_parsers", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").References("businesses")
		t.String("name").Length(120).Default("")
		t.String("prefix").Length(16).Default("")
		t.Integer("variant_start").Default(0)
		t.Integer("variant_length").Default(0)
		t.Integer("quantity_start").Default(0)
		t.Integer("quantity_length").Default(0)
		t.Integer("decimal_places").Default(0)
		t.String("mode").Length(24).Default("")
		t.Text("fixtures")
		t.Boolean("enabled").Default(false)
		t.BigInteger("revision").Default(0)
		t.Timestamps()
		t.Unique("business_id", "prefix").Name("inv_17_0_uq")
	})
}
