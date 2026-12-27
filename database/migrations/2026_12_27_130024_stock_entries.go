package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createStockEntryTable(ctx context.Context) error {
	return schema.Create(ctx, "stock_entries", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").References("businesses")
		t.ForeignID("journal_id").References("stock_journals")
		t.ForeignID("variant_id").References("variants")
		t.ForeignID("branch_id").References("branches")
		t.BigInteger("location_id").Unsigned().Default(0)
		t.BigInteger("transit_id").Unsigned().Default(0)
		t.String("tracking_key").Length(100).Default("")
		t.BigInteger("lot_id").Unsigned().Default(0)
		t.BigInteger("serial_id").Unsigned().Default(0)
		t.String("bucket").Length(24).Default("")
		t.Decimal("quantity", 20, 6).Default(0)
		t.Decimal("value", 24, 8).Default(0)
		t.Decimal("unit_cost", 24, 8).Default(0)
		t.BigInteger("receipt_line_id").Unsigned().Default(0)
		t.Timestamps()
		t.Index("business_id", "variant_id", "created_at", "id").Name("inv_24_0_ix")
		t.Index("business_id", "branch_id", "location_id", "id").Name("inv_24_1_ix")
		t.Index("business_id", "journal_id", "id").Name("inv_24_2_ix")
	})
}
