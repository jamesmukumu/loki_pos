package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func commercialDateIndex(ctx context.Context) error {
	return schema.Alter(ctx, "stock_documents", func(t *schema.Blueprint) {
		t.Index("business_id", "kind", "branch_id", "business_date", "id").Name("stock_commercial_date_ix")
	})
}
