package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func createLabelTemplateTable(ctx context.Context) error {
	return schema.Create(ctx, "label_templates", func(t *schema.Blueprint) {
		t.BigInteger("id").Unsigned().Primary()
		t.ForeignID("business_id").References("businesses")
		t.String("name").Length(120).Default("")
		t.BigInteger("version").Default(0)
		t.Decimal("width_mm", 8, 3).Default(0)
		t.Decimal("height_mm", 8, 3).Default(0)
		t.Boolean("sheet").Default(false)
		t.Decimal("margin_mm", 8, 3).Default(0)
		t.Decimal("gap_mm", 8, 3).Default(0)
		t.Integer("dpi").Default(0)
		t.String("orientation").Length(16).Default("")
		t.Text("fields")
		t.String("status").Length(24).Default("")
		t.Timestamps()
		t.Unique("business_id", "name", "version").Name("inv_18_0_uq")
	})
}
