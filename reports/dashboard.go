package reports

import (
	"app/models"
	"app/stock"
	"context"
	"go.laravel.com/db"
	"go.laravel.com/numeric"
)

func Dashboard(ctx context.Context, a models.WorkspaceAccess, branches []int64) ([]map[string]string, error) {
	result := []map[string]string{}
	for _, id := range branches {
		var branch models.Branch
		for _, b := range a.Branches {
			if b.ID == id {
				branch = b
				break
			}
		}
		row := map[string]string{"branch": branch.Name, "currency": a.Business.Currency, "date": stock.Today(ctx, branch.Timezone)}
		if a.Can("reports.sales.view", id) {
			type total struct {
				Units   numeric.Decimal
				Revenue int64
				Cost    numeric.Decimal
			}
			sold, err := db.Table("sale_fulfillments as f").Join("stock_document_lines as l", "l.id", "=", "f.stock_line_id").Join("stock_documents as d", "d.id", "=", "l.document_id").WhereEq("f.business_id", a.Business.ID).WhereEq("d.business_id", a.Business.ID).WhereEq("d.branch_id", id).WhereEq("d.business_date", row["date"]).SelectRaw("COALESCE(SUM(f.quantity),0) AS units,COALESCE(SUM(f.net_minor),0) AS revenue,COALESCE(SUM(f.value),0) AS cost").First[total](ctx)
			if err != nil {
				return nil, err
			}
			returned, err := db.Table("sale_returns as r").Join("stock_document_lines as l", "l.id", "=", "r.stock_line_id").Join("stock_documents as d", "d.id", "=", "l.document_id").WhereEq("r.business_id", a.Business.ID).WhereEq("d.business_id", a.Business.ID).WhereEq("d.branch_id", id).WhereEq("d.business_date", row["date"]).SelectRaw("COALESCE(SUM(r.quantity),0) AS units,COALESCE(SUM(r.net_minor),0) AS revenue,COALESCE(SUM(r.value),0) AS cost").First[total](ctx)
			if err != nil {
				return nil, err
			}
			row["net_units"] = sold.Units.Sub(returned.Units).String()
			row["net_revenue_minor"] = stock.Ref(sold.Revenue - returned.Revenue)
			if a.Can("reports.margin.view", id) && a.Can("inventory.cost.view", id) {
				type amount struct{ Value numeric.Decimal }
				extra, err := db.Table("landed_cost_allocations").WhereEq("business_id", a.Business.ID).WhereEq("branch_id", id).WhereEq("business_date", row["date"]).WhereEq("kind", "sale").SelectRaw("COALESCE(SUM(value),0) AS value").First[amount](ctx)
				if err != nil {
					return nil, err
				}
				factor := int64(100)
				if a.Business.Currency == "UGX" {
					factor = 1
				}
				row["gross_profit_minor"] = numeric.FromInt(sold.Revenue - returned.Revenue).Sub(sold.Cost.Sub(returned.Cost).Add(extra.Value).Mul(numeric.FromInt(factor))).Round(0).String()
			}
		}
		if a.Can("reports.credit.view", id) {
			type amount struct{ Minor int64 }
			debt, err := db.Table("customer_invoices").WhereEq("business_id", a.Business.ID).WhereEq("branch_id", id).SelectRaw("COALESCE(SUM(balance_minor),0) AS minor").First[amount](ctx)
			if err != nil {
				return nil, err
			}
			row["customer_debt_minor"] = stock.Ref(debt.Minor)
		}
		if len(row) > 3 {
			result = append(result, row)
		}
	}
	return result, nil
}
