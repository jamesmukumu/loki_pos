package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLocationTable(ctx context.Context) error {
	return schema.Create(ctx, "locations", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").Constrained()
		t.ForeignID("branch_id").Constrained()
		t.String("code").Length(40)
		t.String("name")
		t.String("kind").Length(24)
		t.String("status").Length(24)
		t.Unique("branch_id", "code")
		t.Index("business_id", "branch_id", "status", "id")
		t.Timestamps()
	})
}
