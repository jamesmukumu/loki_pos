package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createStockReservationLineTable(ctx context.Context) error {
	return schema.Create(ctx, "stock_reservation_lines", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").References("businesses")
		t.ForeignID("reservation_id").References("stock_reservations")
		t.ForeignID("document_line_id").References("stock_document_lines")
		t.ForeignID("balance_id").References("stock_balances")
		t.Decimal("quantity", 20, 6).Default(0)
		t.Decimal("remaining", 20, 6).Default(0)
		t.Timestamps()
		t.Unique("business_id", "reservation_id", "document_line_id", "balance_id").Name("inv_30_0_uq")
	})
}
