package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createCountSessionTable(ctx context.Context) error {
	return schema.Create(ctx, "count_sessions", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").References("businesses")
		t.ForeignID("assignment_id").References("count_assignments")
		t.ForeignID("member_id").References("memberships")
		t.BigInteger("generation").Default(0)
		t.String("status").Length(24).Default("")
		t.BigInteger("last_sequence").Default(0)
		t.BigInteger("device_id").Unsigned().Default(0)
		t.Timestamps()
		t.Unique("business_id", "assignment_id", "member_id", "generation").Name("inv_33_0_uq")
	})
}
