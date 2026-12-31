package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createCustomerTable(ctx context.Context) error {
	return schema.Create(ctx, "customers", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.BigInteger("business_id").Unsigned().Default(0)
		t.BigInteger("branch_id").Unsigned().Default(0)
		t.String("name").Length(255).Default("")
		t.String("email").Length(255).Default("")
		t.String("phone").Length(255).Default("")
		t.String("status").Length(255).Default("")
		t.BigInteger("revision").Default(0)
		t.Timestamps()
		t.Index("business_id", "branch_id", "status", "id").Name("batch3_0_0_ix")
	})
}
