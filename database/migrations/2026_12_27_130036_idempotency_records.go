package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createIdempotencyRecordTable(ctx context.Context) error {
	return schema.Create(ctx, "idempotency_records", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").References("businesses")
		t.String("operation").Length(100).Default("")
		t.String("request_key").Length(100).Default("")
		t.String("payload_hash").Length(64).Default("")
		t.Text("result")
		t.ForeignID("actor_id").References("memberships")
		t.Timestamps()
		t.Unique("business_id", "operation", "request_key").Name("inv_36_0_uq")
	})
}
