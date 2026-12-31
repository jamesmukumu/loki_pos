package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createReceiptAllocationTable(ctx context.Context) error {
	return schema.Create(ctx, "receipt_allocations", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.BigInteger("business_id").Unsigned().Default(0)
		t.BigInteger("receipt_id").Unsigned().Default(0)
		t.BigInteger("invoice_id").Unsigned().Default(0)
		t.BigInteger("amount_minor").Default(0)
		t.Timestamps()
		t.Index("business_id", "invoice_id", "id").Name("batch3_8_0_ix")
		t.Unique("business_id", "receipt_id", "invoice_id").Name("batch3_8_0_uq")
	})
}
