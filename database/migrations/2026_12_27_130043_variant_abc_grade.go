package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func variantABCGrade(ctx context.Context) error {
	return schema.Alter(ctx, "variants", func(t *schema.Blueprint) {
		t.String("abc_grade").Length(1).Default("")
		t.Index("business_id", "abc_grade", "id").Name("variant_abc_index")
	})
}
