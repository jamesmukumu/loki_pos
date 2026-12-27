package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createStockAllocationTable(ctx context.Context) error {
	return schema.Create(ctx, "stock_allocations", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").References("businesses")
		t.ForeignID("document_line_id").References("stock_document_lines")
		t.ForeignID("source_line_id").References("stock_document_lines")
		t.ForeignID("balance_id").References("stock_balances")
		t.Decimal("quantity", 20, 6).Default(0)
		t.Decimal("received", 20, 6).Default(0)
		t.Decimal("lost", 20, 6).Default(0)
		t.Decimal("value", 24, 8).Default(0)
		t.Decimal("received_value", 24, 8).Default(0)
		t.Decimal("lost_value", 24, 8).Default(0)
		t.BigInteger("lot_id").Unsigned().Default(0)
		t.BigInteger("serial_id").Unsigned().Default(0)
		t.String("tracking_key").Length(100).Default("")
		t.BigInteger("receipt_line_id").Unsigned().Default(0)
		t.Timestamps()
		t.Index("business_id", "source_line_id", "id").Name("inv_31_0_ix")
		t.Index("business_id", "document_line_id", "id").Name("inv_31_1_ix")
	})
}
