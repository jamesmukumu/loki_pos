package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createStockReservationTable(ctx context.Context) error {
	return schema.Create(ctx, "stock_reservations", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").References("businesses")
		t.ForeignID("document_id").References("stock_documents")
		t.String("purpose").Length(32).Default("")
		t.String("status").Length(24).Default("")
		t.Timestamp("expires_at")
		t.BigInteger("revision").Default(0)
		t.Timestamps()
		t.Unique("business_id", "document_id", "purpose").Name("inv_29_0_uq")
		t.Index("business_id", "status", "expires_at", "id").Name("inv_29_1_ix")
	})
}
