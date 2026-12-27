package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createSupplierTable(ctx context.Context) error {
	return schema.Create(ctx, "suppliers", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").References("businesses")
		t.String("name").Length(255).Default("")
		t.String("code").Length(64).Default("")
		t.String("email").Length(255).Default("")
		t.String("phone").Length(80).Default("")
		t.Text("address")
		t.Integer("terms_days").Default(0)
		t.String("status").Length(24).Default("")
		t.BigInteger("revision").Default(0)
		t.Timestamps()
		t.Unique("business_id", "code").Name("inv_9_0_uq")
		t.Index("business_id", "status", "id").Name("inv_9_1_ix")
	})
}
