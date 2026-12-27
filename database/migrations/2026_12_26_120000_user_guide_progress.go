package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createUserGuideProgressTable(ctx context.Context) error {
	return schema.Create(ctx, "user_guide_progresses", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").Constrained()
		t.ForeignID("user_id").Constrained()
		t.String("guide_key").Length(60)
		t.Integer("version")
		t.String("step_key").Length(40)
		t.String("status").Length(20)
		t.Unique("business_id", "user_id", "guide_key", "version").Name("user_guide_scope_unique")
		t.Timestamps()
	})
}
