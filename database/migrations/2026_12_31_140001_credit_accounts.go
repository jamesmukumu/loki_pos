package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createCreditAccountTable(ctx context.Context) error {
	return schema.Create(ctx, "credit_accounts", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.BigInteger("business_id").Unsigned().Default(0)
		t.BigInteger("customer_id").Unsigned().Default(0)
		t.BigInteger("limit_minor").Default(0)
		t.BigInteger("balance_minor").Default(0)
		t.BigInteger("deposit_minor").Default(0)
		t.BigInteger("held_minor").Default(0)
		t.BigInteger("terms_days").Default(0)
		t.String("status").Length(255).Default("")
		t.BigInteger("revision").Default(0)
		t.BigInteger("held_deposit_minor").Default(0)
		t.Timestamps()
		t.Unique("business_id", "customer_id").Name("batch3_1_0_uq")
	})
}
