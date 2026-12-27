package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createStockDocumentLineTable(ctx context.Context) error {
	return schema.Create(ctx, "stock_document_lines", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").References("businesses")
		t.ForeignID("document_id").References("stock_documents")
		t.ForeignID("variant_id").References("variants")
		t.ForeignID("conversion_id").References("unit_conversions")
		t.Decimal("factor", 20, 6).Default(0)
		t.Decimal("quantity", 20, 6).Default(0)
		t.Decimal("accepted", 20, 6).Default(0)
		t.Decimal("quarantined", 20, 6).Default(0)
		t.Decimal("rejected", 20, 6).Default(0)
		t.Decimal("completed", 20, 6).Default(0)
		t.Decimal("cancelled", 20, 6).Default(0)
		t.Decimal("unit_cost", 24, 8).Default(0)
		t.Decimal("landed_cost", 24, 8).Default(0)
		t.Decimal("expected_quantity", 20, 6).Default(0)
		t.Decimal("counted_quantity", 20, 6).Default(0)
		t.BigInteger("source_line_id").Unsigned().Default(0)
		t.BigInteger("location_id").Unsigned().Default(0)
		t.BigInteger("destination_location_id").Unsigned().Default(0)
		t.BigInteger("lot_id").Unsigned().Default(0)
		t.BigInteger("serial_id").Unsigned().Default(0)
		t.String("lot_code").Length(100).Default("")
		t.String("serial_code").Length(128).Default("")
		t.String("expires_on").Length(10).Default("")
		t.String("bucket").Length(24).Default("")
		t.Text("reason")
		t.String("sku").Length(64).Default("")
		t.String("name").Length(255).Default("")
		t.Timestamps()
		t.Index("business_id", "document_id", "id").Name("inv_21_0_ix")
		t.Index("business_id", "source_line_id", "id").Name("inv_21_1_ix")
	})
}
