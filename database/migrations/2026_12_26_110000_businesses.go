package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBusinessTable(ctx context.Context) error {
	return schema.Create(ctx, "businesses", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("source_application_id").References("applications")
		t.Unique("source_application_id")
		t.String("name")
		t.String("currency").Length(3)
		t.String("timezone").Length(80)
		t.String("status").Length(24)
		t.String("entitlement_status").Length(24)
		t.ForeignID("plan_id").Nullable().References("plans")
		t.BigInteger("authz_revision").Default(1)
		t.Index("status", "id")
		t.Timestamps()
	})
}
