package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func stockLineClassification(ctx context.Context) error {
	return schema.Alter(ctx, "stock_document_lines", func(t *schema.Blueprint) {
		t.String("target_bucket").Length(24).Default("")
		t.Decimal("tax_rate", 9, 6).Default(0)
	})
}
