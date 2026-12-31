package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createPostingBlockTable(ctx context.Context) error {
	return schema.Create(ctx, "posting_blocks", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.BigInteger("business_id").Unsigned().Default(0)
		t.BigInteger("branch_id").Unsigned().Default(0)
		t.String("reason").Length(255).Default("")
		t.Boolean("active").Default(false)
		t.Timestamps()
		t.Unique("business_id", "branch_id").Name("batch3_19_0_uq")
	})
}
