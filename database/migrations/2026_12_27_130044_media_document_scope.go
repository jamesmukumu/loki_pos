package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func mediaDocumentScope(ctx context.Context) error {
	return schema.Alter(ctx, "media_assets", func(t *schema.Blueprint) {
		t.BigInteger("document_id").Default(0)
		t.Index("business_id", "document_id", "id").Name("media_document_scope_index")
	})
}
