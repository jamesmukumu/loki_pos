package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createStockEvidenceTable(ctx context.Context) error {
	return schema.Create(ctx, "stock_evidences", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").References("businesses")
		t.ForeignID("document_id").References("stock_documents")
		t.ForeignID("asset_id").References("media_assets")
		t.String("kind").Length(32).Default("")
		t.Timestamp("retain_until")
		t.Timestamps()
		t.Unique("business_id", "document_id", "asset_id").Name("inv_39_0_uq")
	})
}
