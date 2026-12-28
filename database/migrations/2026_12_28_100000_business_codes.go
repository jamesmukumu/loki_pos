package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBusinessCodeTable(ctx context.Context) error {
	return schema.Create(ctx, "business_codes", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").Constrained()
		t.String("code").Length(11)
		t.Unique("business_id", "code")
	})
}
