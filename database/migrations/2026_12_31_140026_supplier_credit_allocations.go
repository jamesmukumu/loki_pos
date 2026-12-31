package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createSupplierCreditAllocationTable(ctx context.Context) error {
	return schema.Create(ctx, "supplier_credit_allocations", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.BigInteger("business_id").Unsigned()
		t.BigInteger("credit_id").Unsigned()
		t.BigInteger("invoice_id").Unsigned()
		t.BigInteger("amount_minor")
		t.Timestamps()
		t.Index("business_id", "credit_id", "id").Name("sup_credit_alloc_ix")
	})
}
