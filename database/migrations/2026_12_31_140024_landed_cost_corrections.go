package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createLandedCostCorrectionTable(ctx context.Context) error {
	return schema.Create(ctx, "landed_cost_corrections", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.BigInteger("business_id").Unsigned()
		t.BigInteger("receipt_line_id").Unsigned()
		t.BigInteger("document_id").Unsigned()
		t.Decimal("amount", 24, 8)
		t.String("reason").Length(255)
		t.String("source_reference").Length(100)
		t.Unique("business_id", "source_reference")
		t.Timestamps()
		t.Unique("business_id", "document_id")
		t.Index("business_id", "receipt_line_id", "id")
	})
}
