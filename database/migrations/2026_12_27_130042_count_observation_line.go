package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func countObservationLine(ctx context.Context) error {
	return schema.Alter(ctx, "count_observations", func(t *schema.Blueprint) {
		t.BigInteger("document_line_id").Unsigned().Default(0)
		t.Index("business_id", "document_line_id", "generation").Name("count_observation_line_index")
	})
}
