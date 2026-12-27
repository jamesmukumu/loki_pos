package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createMediaAssetTable(ctx context.Context) error {
	return schema.Create(ctx, "media_assets", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").References("businesses")
		t.ForeignID("uploader_id").References("memberships")
		t.String("storage_key").Length(255).Default("")
		t.String("mime").Length(80).Default("")
		t.BigInteger("size").Default(0)
		t.Integer("width").Default(0)
		t.Integer("height").Default(0)
		t.String("checksum").Length(64).Default("")
		t.String("status").Length(24).Default("")
		t.String("error").Length(255).Default("")
		t.Timestamp("expires_at")
		t.Timestamp("deleted_at").Nullable()
		t.Timestamps()
		t.Index("business_id", "status", "id").Name("inv_11_0_ix")
		t.Index("status", "expires_at", "id").Name("inv_11_1_ix")
	})
}
