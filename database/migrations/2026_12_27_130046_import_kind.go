package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func catalogueImportKind(ctx context.Context) error {
	return schema.Alter(ctx, "catalogue_imports", func(t *schema.Blueprint) {
		t.String("kind").Length(24).Default("products")
		t.Index("business_id", "kind", "status", "id").Name("catalogue_import_kind_index")
	})
}
