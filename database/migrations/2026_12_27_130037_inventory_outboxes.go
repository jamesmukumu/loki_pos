package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createInventoryOutboxTable(ctx context.Context) error {
	return schema.Create(ctx, "inventory_outboxes", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").References("businesses")
		t.BigInteger("aggregate_id").Unsigned().Default(0)
		t.BigInteger("aggregate_revision").Default(0)
		t.String("event_type").Length(80).Default("")
		t.Integer("version").Default(0)
		t.Text("payload")
		t.String("status").Length(24).Default("")
		t.Integer("attempts").Default(0)
		t.Timestamp("next_attempt_at")
		t.String("last_error").Length(255).Default("")
		t.Timestamps()
		t.Index("status", "next_attempt_at", "id").Name("inv_37_0_ix")
		t.Index("business_id", "aggregate_id", "aggregate_revision").Name("inv_37_1_ix")
	})
}
