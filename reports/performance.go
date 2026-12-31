package reports

import (
	"app/models"
	"app/stock"
	"context"
	"go.laravel.com/db"
	"go.laravel.com/numeric"
	"sort"
	"strconv"
	"time"
)

type performanceRow struct {
	VariantID    int64
	SKU          string
	Name         string
	CategoryID   int64
	Quantity     numeric.Decimal
	NetMinor     int64
	Value        numeric.Decimal
	BusinessDate string
}
type metrics struct {
	performanceRow
	Opening      numeric.Decimal
	Incoming     numeric.Decimal
	Available    numeric.Decimal
	DailyValue   numeric.Decimal
	Demand       numeric.Decimal
	LastSale     string
	FirstReceipt string
}

func performance(ctx context.Context, a models.WorkspaceAccess, f Filters) ([]map[string]string, error) {
	sold, err := db.Table("sale_fulfillments as x").Join("sale_lines as l", "l.id", "=", "x.sale_line_id").Join("stock_document_lines as sl", "sl.id", "=", "x.stock_line_id").Join("stock_documents as d", "d.id", "=", "sl.document_id").WhereEq("x.business_id", a.Business.ID).WhereEq("l.business_id", a.Business.ID).WhereEq("d.business_id", a.Business.ID).WhereEq("d.branch_id", f.BranchID).Where("d.business_date", "<=", f.To).WhereEqIf(f.VariantID != 0, "l.variant_id", f.VariantID).WhereEqIf(f.CategoryID != 0, "l.category_id", f.CategoryID).WhereEqIf(f.LocationID != 0, "d.location_id", f.LocationID).WhereRaw("(?=0 OR EXISTS(SELECT id FROM supplier_products sp WHERE sp.business_id=l.business_id AND sp.variant_id=l.variant_id AND sp.supplier_id=?))", f.SupplierID, f.SupplierID).OrderBy("d.business_date").OrderBy("x.id").Select("l.variant_id", "l.sku", "l.name", "l.category_id", "x.quantity", "x.net_minor", "x.value", "d.business_date").Get[performanceRow](ctx)
	if err != nil {
		return nil, err
	}
	returned, err := db.Table("sale_returns as r").Join("sale_fulfillments as x", "x.id", "=", "r.fulfillment_id").Join("sale_lines as l", "l.id", "=", "x.sale_line_id").Join("stock_document_lines as sl", "sl.id", "=", "r.stock_line_id").Join("stock_documents as d", "d.id", "=", "sl.document_id").WhereEq("r.business_id", a.Business.ID).WhereEq("l.business_id", a.Business.ID).WhereEq("d.business_id", a.Business.ID).WhereEq("d.branch_id", f.BranchID).Where("d.business_date", "<=", f.To).WhereEqIf(f.VariantID != 0, "l.variant_id", f.VariantID).WhereEqIf(f.CategoryID != 0, "l.category_id", f.CategoryID).WhereEqIf(f.LocationID != 0, "d.location_id", f.LocationID).WhereRaw("(?=0 OR EXISTS(SELECT id FROM supplier_products sp WHERE sp.business_id=l.business_id AND sp.variant_id=l.variant_id AND sp.supplier_id=?))", f.SupplierID, f.SupplierID).OrderBy("d.business_date").OrderBy("r.id").Select("l.variant_id", "l.sku", "l.name", "l.category_id", "r.quantity", "r.net_minor", "r.value", "d.business_date").Get[performanceRow](ctx)
	if err != nil {
		return nil, err
	}
	stockRows, err := db.Table("stock_entries as e").Join("stock_journals as j", "j.id", "=", "e.journal_id").Join("variants as v", "v.id", "=", "e.variant_id").Join("products as p", "p.id", "=", "v.product_id").WhereEq("e.business_id", a.Business.ID).WhereEq("j.business_id", a.Business.ID).WhereEq("e.branch_id", f.BranchID).Where("j.business_date", "<=", f.To).WhereEqIf(f.VariantID != 0, "e.variant_id", f.VariantID).WhereEqIf(f.CategoryID != 0, "p.category_id", f.CategoryID).WhereEqIf(f.LocationID != 0, "e.location_id", f.LocationID).WhereRaw("(?=0 OR EXISTS(SELECT id FROM supplier_products sp WHERE sp.business_id=e.business_id AND sp.variant_id=e.variant_id AND sp.supplier_id=?))", f.SupplierID, f.SupplierID).OrderBy("j.business_date").OrderBy("e.id").Select("e.variant_id", "v.sku", "p.name", "p.category_id", "e.quantity", "e.value", "j.business_date").Get[performanceRow](ctx)
	if err != nil {
		return nil, err
	}
	corrections, err := db.Table("landed_cost_allocations as a").Join("sale_fulfillments as f", "f.id", "=", "a.fulfillment_id").Join("sale_lines as l", "l.id", "=", "f.sale_line_id").WhereEq("a.business_id", a.Business.ID).WhereEq("a.branch_id", f.BranchID).WhereEq("a.kind", "sale").Where("a.business_date", ">=", f.From).Where("a.business_date", "<=", f.To).WhereEqIf(f.VariantID != 0, "a.variant_id", f.VariantID).WhereEqIf(f.CategoryID != 0, "l.category_id", f.CategoryID).Select("a.variant_id", "l.sku", "l.name", "l.category_id", "a.value", "a.business_date").Get[performanceRow](ctx)
	if err != nil {
		return nil, err
	}
	all := map[int64]*metrics{}
	get := func(r performanceRow) *metrics {
		m := all[r.VariantID]
		if m == nil {
			m = &metrics{performanceRow: performanceRow{VariantID: r.VariantID, SKU: r.SKU, Name: r.Name, CategoryID: r.CategoryID}}
			all[r.VariantID] = m
		}
		return m
	}
	end, _ := time.Parse("2006-01-02", f.To)
	start, _ := time.Parse("2006-01-02", f.From)
	days := int(end.Sub(start).Hours()/24) + 1
	demandFrom := end.AddDate(0, 0, -30).Format("2006-01-02")
	for _, r := range sold {
		m := get(r)
		if r.BusinessDate >= f.From {
			m.Quantity = m.Quantity.Add(r.Quantity)
			m.NetMinor += r.NetMinor
			m.Value = m.Value.Add(r.Value)
		}
		if r.BusinessDate >= demandFrom && r.BusinessDate < f.To {
			m.Demand = m.Demand.Add(r.Quantity)
		}
		if r.BusinessDate > m.LastSale {
			m.LastSale = r.BusinessDate
		}
	}
	for _, r := range returned {
		m := get(r)
		if r.BusinessDate >= f.From {
			m.Quantity = m.Quantity.Sub(r.Quantity)
			m.NetMinor -= r.NetMinor
			m.Value = m.Value.Sub(r.Value)
		}
		if r.BusinessDate >= demandFrom && r.BusinessDate < f.To {
			m.Demand = m.Demand.Sub(r.Quantity)
		}
	}
	for _, r := range corrections {
		m := get(r)
		m.Value = m.Value.Add(r.Value)
	}
	for _, r := range stockRows {
		m := get(r)
		day, _ := time.Parse("2006-01-02", r.BusinessDate)
		contribution := days
		if r.BusinessDate >= f.From {
			contribution = int(end.Sub(day).Hours()/24) + 1
		}
		m.DailyValue = m.DailyValue.Add(r.Value.Mul(numeric.FromInt(int64(contribution))))
		if r.Quantity.Sign() > 0 && (m.FirstReceipt == "" || r.BusinessDate < m.FirstReceipt) {
			m.FirstReceipt = r.BusinessDate
		}
	}
	type opening struct {
		VariantID int64
		Quantity  numeric.Decimal
	}
	openings, err := db.Table("stock_entries as e").Join("stock_journals as j", "j.id", "=", "e.journal_id").WhereEq("e.business_id", a.Business.ID).WhereEq("j.business_id", a.Business.ID).WhereEq("e.branch_id", f.BranchID).WhereEq("e.bucket", "sellable").Where("j.business_date", "<", f.From).WhereEqIf(f.LocationID != 0, "e.location_id", f.LocationID).GroupBy("e.variant_id").Select("e.variant_id").SelectRaw("SUM(e.quantity) AS quantity").Get[opening](ctx)
	if err != nil {
		return nil, err
	}
	for _, o := range openings {
		if m := all[o.VariantID]; m != nil {
			m.Opening = o.Quantity
		}
	}
	type flow struct {
		VariantID int64
		Incoming  numeric.Decimal
	}
	incoming, err := db.Table("stock_entries as e").Join("stock_journals as j", "j.id", "=", "e.journal_id").Join("stock_documents as d", "d.id", "=", "j.document_id").WhereEq("e.business_id", a.Business.ID).WhereEq("j.business_id", a.Business.ID).WhereEq("e.branch_id", f.BranchID).WhereEq("e.bucket", "sellable").WhereEqIf(f.LocationID != 0, "e.location_id", f.LocationID).Where("e.quantity", ">", 0).Where("j.business_date", ">=", f.From).Where("j.business_date", "<=", f.To).WhereRaw("d.kind IN ('goods_receipt','transfer_receipt','opening')").GroupBy("e.variant_id").Select("e.variant_id").SelectRaw("SUM(e.quantity) AS incoming").Get[flow](ctx)
	if err != nil {
		return nil, err
	}
	for _, r := range incoming {
		if m := all[r.VariantID]; m != nil {
			m.Incoming = r.Incoming
		}
	}
	positions, err := position(ctx, a, Filters{Kind: "stock", BranchID: f.BranchID, VariantID: f.VariantID, CategoryID: f.CategoryID, SupplierID: f.SupplierID})
	if err != nil {
		return nil, err
	}
	for _, r := range positions {
		id, _ := strconv.ParseInt(r["variant_id"], 10, 64)
		if m := all[id]; m != nil {
			m.Available = m.Available.Add(numeric.MustParse(r["available"]))
		}
	}
	list := []*metrics{}
	for _, m := range all {
		list = append(list, m)
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].NetMinor == list[j].NetMinor {
			return list[i].VariantID < list[j].VariantID
		}
		return list[i].NetMinor > list[j].NetMinor
	})
	positive := numeric.Decimal{}
	for _, m := range list {
		if m.NetMinor > 0 {
			positive = positive.Add(numeric.FromInt(m.NetMinor))
		}
	}
	cumulative := numeric.Decimal{}
	rows := []map[string]string{}
	for _, m := range list {
		if f.Kind == "dead_stock" && (m.Available.Sign() <= 0 || m.LastSale != "" && m.LastSale > end.AddDate(0, 0, -90).Format("2006-01-02")) {
			continue
		}
		grade := "nonpositive"
		if m.NetMinor > 0 {
			grade = "C"
			if cumulative.Cmp(positive.Mul(numeric.MustParse("0.8"))) < 0 {
				grade = "A"
			} else if cumulative.Cmp(positive.Mul(numeric.MustParse("0.95"))) < 0 {
				grade = "B"
			}
			cumulative = cumulative.Add(numeric.FromInt(m.NetMinor))
		}
		row := map[string]string{"variant_id": stock.Ref(m.VariantID), "sku": m.SKU, "name": m.Name, "net_units": m.Quantity.String(), "net_revenue_minor": stock.Ref(m.NetMinor), "abc": grade, "available": m.Available.String(), "opening_quantity": m.Opening.String(), "incoming_quantity": m.Incoming.String(), "sell_through": "N/A", "cover_days": "N/A", "last_sale": m.LastSale, "first_receipt": m.FirstReceipt}
		if m.FirstReceipt != "" {
			first, _ := time.Parse("2006-01-02", m.FirstReceipt)
			row["age_days"] = stock.Ref(int64(end.Sub(first).Hours() / 24))
		}
		denominator := m.Opening.Add(m.Incoming)
		if denominator.Sign() > 0 {
			row["sell_through"] = m.Quantity.Div(denominator, 6).String()
		}
		if m.Demand.Sign() > 0 {
			row["cover_days"] = m.Available.Mul(numeric.FromInt(30)).Div(m.Demand, 2).String()
		}
		if a.Can("reports.margin.view", f.BranchID) && a.Can("inventory.cost.view", f.BranchID) {
			factor := int64(100)
			if a.Business.Currency == "UGX" {
				factor = 1
			}
			row["cogs"] = m.Value.String()
			row["gross_profit_minor"] = numeric.FromInt(m.NetMinor).Sub(m.Value.Mul(numeric.FromInt(factor))).Round(0).String()
			row["turnover"] = "N/A"
			if m.DailyValue.Sign() > 0 {
				row["turnover"] = m.Value.Mul(numeric.FromInt(int64(days))).Div(m.DailyValue, 6).String()
			}
		}
		rows = append(rows, row)
	}
	if f.Kind == "sales" && f.Rank != "" && f.Rank != "revenue" {
		key := "net_units"
		if f.Rank == "profit" {
			key = "gross_profit_minor"
		}
		sort.SliceStable(rows, func(i, j int) bool {
			left, right := numeric.MustParse(rows[i][key]), numeric.MustParse(rows[j][key])
			if left.Equal(right) {
				return numeric.MustParse(rows[i]["variant_id"]).Cmp(numeric.MustParse(rows[j]["variant_id"])) < 0
			}
			return left.Cmp(right) > 0
		})
	}
	return rows, nil
}
