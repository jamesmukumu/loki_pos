package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func countAcknowledgements(ctx context.Context) error {
	if err := schema.Alter(ctx, "count_observations", func(t *schema.Blueprint) { t.Decimal("acknowledged_total", 20, 6).Default(0) }); err != nil {
		return err
	}
	return schema.Alter(ctx, "stock_document_lines", func(t *schema.Blueprint) { t.Boolean("cost_reviewed").Default(false) })
}
