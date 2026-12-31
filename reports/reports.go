package reports

import (
	"app/credit"
	"app/models"
	"app/stock"
	"context"
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"
	"sort"
	"time"
)

type Filters struct {
	Kind       string `json:"kind"`
	Rank       string `json:"rank"`
	BranchID   int64  `json:"branch_id,string"`
	LocationID int64  `json:"location_id,string"`
	VariantID  int64  `json:"variant_id,string"`
	CategoryID int64  `json:"category_id,string"`
	SupplierID int64  `json:"supplier_id,string"`
	From       string `json:"from"`
	To         string `json:"to"`
}
type Report struct {
	Kind        string              `json:"kind"`
	Rows        []map[string]string `json:"rows"`
	GeneratedAt time.Time           `json:"generated_at"`
	DataThrough time.Time           `json:"data_through"`
	Source      string              `json:"source"`
	Timezone    string              `json:"timezone"`
}

func Permission(kind string) string {
	switch kind {
	case "sales", "abc", "sell_through", "turnover", "cover", "dead_stock":
		return "reports.sales.view"
	case "customer_aging":
		return "reports.credit.view"
	case "supplier_aging", "supplier_performance":
		return "supplier_finance.view"
	case "stock", "movements", "valuation", "shrinkage", "expiry", "transit":
		return "reports.inventory.view"
	}
	return ""
}
func Normalize(ctx context.Context, actor models.WorkspaceAccess, f Filters) (Filters, error) {
	if f.Kind == "" {
		f.Kind = "stock"
	}
	permission := Permission(f.Kind)
	if permission == "" {
		return f, stock.Invalid("Unknown report.")
	}
	if f.BranchID == 0 || !actor.Can(permission, f.BranchID) {
		return f, auth.Deny("Choose an authorized branch for this report.")
	}
	if f.Kind == "valuation" && !actor.Can("inventory.valuation.view", f.BranchID) {
		return f, auth.Deny("Valuation permission is required.")
	}
	if f.Rank != "" && f.Rank != "revenue" && f.Rank != "units" && f.Rank != "profit" {
		return f, stock.Invalid("Choose revenue, units or profit ranking.")
	}
	if f.Rank == "profit" && (!actor.Can("reports.margin.view", f.BranchID) || !actor.Can("inventory.cost.view", f.BranchID)) {
		return f, auth.Deny("Margin and cost permissions are required for profit ranking.")
	}
	zone := actor.Business.Timezone
	for _, b := range actor.Branches {
		if b.ID == f.BranchID {
			zone = b.Timezone
		}
	}
	if f.To == "" {
		f.To = stock.Today(ctx, zone)
	}
	end, err := time.Parse("2006-01-02", f.To)
	if err != nil {
		return f, stock.Invalid("Invalid report end date.")
	}
	if f.From == "" {
		f.From = end.AddDate(0, 0, -29).Format("2006-01-02")
	}
	if err := credit.Date(f.From); err != nil {
		return f, err
	}
	start, _ := time.Parse("2006-01-02", f.From)
	if f.From > f.To || end.Sub(start) > 366*24*time.Hour {
		return f, stock.Invalid("Choose a report range of up to 367 days.")
	}
	return f, nil
}
func Read(ctx context.Context, actor models.WorkspaceAccess, input Filters) (Report, error) {
	f, err := Normalize(ctx, actor, input)
	if err != nil {
		return Report{}, err
	}
	result := Report{Kind: f.Kind, Rows: []map[string]string{}, GeneratedAt: date.Now(ctx), DataThrough: date.Now(ctx), Source: "live", Timezone: actor.Business.Timezone}
	for _, b := range actor.Branches {
		if b.ID == f.BranchID {
			result.Timezone = b.Timezone
		}
	}
	if f.Kind == "customer_aging" || f.Kind == "supplier_aging" {
		result.Rows, err = aging(ctx, actor, f)
		return result, err
	}
	if f.Kind == "supplier_performance" {
		result.Rows, err = suppliers(ctx, actor, f)
		return result, err
	}
	if f.Kind == "transit" {
		result.Rows, err = transitAging(ctx, actor, f)
		return result, err
	}
	if f.Kind == "stock" || f.Kind == "expiry" {
		result.Rows, err = position(ctx, actor, f)
		return result, err
	}
	if f.Kind == "movements" || f.Kind == "shrinkage" || f.Kind == "valuation" {
		result.Rows, err = movements(ctx, actor, f)
		return result, err
	}
	result.Rows, err = performance(ctx, actor, f)
	return result, err
}

type positionRow struct {
	VariantID  int64
	LocationID int64
	TransitID  int64
	SKU        string
	Name       string
	Bucket     string
	Quantity   numeric.Decimal
	Reserved   numeric.Decimal
	Value      numeric.Decimal
	ExpiresOn  string
	LotStatus  string
}

func position(ctx context.Context, a models.WorkspaceAccess, f Filters) ([]map[string]string, error) {
	q := db.Table("stock_balances as b").Join("variants as v", "v.id", "=", "b.variant_id").Join("products as p", "p.id", "=", "v.product_id").LeftJoin("inventory_lots as l", "l.id", "=", "b.lot_id").WhereEq("b.business_id", a.Business.ID).WhereEq("v.business_id", a.Business.ID).WhereEq("p.business_id", a.Business.ID).WhereEq("b.branch_id", f.BranchID).WhereEqIf(f.LocationID != 0, "b.location_id", f.LocationID).WhereEqIf(f.VariantID != 0, "b.variant_id", f.VariantID).WhereEqIf(f.CategoryID != 0, "p.category_id", f.CategoryID).WhereRaw("(? = 0 OR EXISTS (SELECT id FROM supplier_products sp WHERE sp.business_id=b.business_id AND sp.variant_id=b.variant_id AND sp.supplier_id=?))", f.SupplierID, f.SupplierID).OrderBy("b.variant_id").OrderBy("b.location_id").OrderBy("b.id").Select("b.variant_id", "b.location_id", "b.transit_id", "v.sku", "p.name", "b.bucket", "b.quantity", "b.reserved", "b.value").SelectRaw("COALESCE(l.expires_on, '') AS expires_on, COALESCE(l.status, '') AS lot_status")
	if f.Kind == "expiry" {
		q = q.WhereRaw("l.expires_on <> ''")
	}
	if f.Kind == "transit" {
		q = q.WhereEq("b.bucket", "transit")
	}
	items, err := q.Get[positionRow](ctx)
	if err != nil {
		return nil, err
	}
	rows := []map[string]string{}
	zone := a.Business.Timezone
	for _, branch := range a.Branches {
		if branch.ID == f.BranchID {
			zone = branch.Timezone
		}
	}
	for _, b := range items {
		available := b.Quantity.Sub(b.Reserved)
		if b.Bucket != "sellable" || b.LotStatus != "" && b.LotStatus != "active" || b.ExpiresOn != "" && b.ExpiresOn <= stock.Today(ctx, zone) {
			available = numeric.Decimal{}
		}
		row := map[string]string{"variant_id": stock.Ref(b.VariantID), "sku": b.SKU, "name": b.Name, "location_id": stock.Ref(b.LocationID), "transfer_id": stock.Ref(b.TransitID), "bucket": b.Bucket, "quantity": b.Quantity.String(), "reserved": b.Reserved.String(), "available": available.String(), "expires_on": b.ExpiresOn}
		if a.Can("inventory.cost.view", f.BranchID) {
			row["value"] = b.Value.String()
		}
		rows = append(rows, row)
	}
	if f.Kind == "stock" {
		type pending struct {
			VariantID int64
			SKU       string
			Name      string
			Quantity  numeric.Decimal
		}
		items, err := db.Table("stock_document_lines as l").Join("stock_documents as d", "d.id", "=", "l.document_id").WhereEq("l.business_id", a.Business.ID).WhereEq("d.business_id", a.Business.ID).WhereEq("d.branch_id", f.BranchID).WhereEq("d.kind", "purchase_order").WhereIn("d.status", []string{"issued", "partially_received"}).WhereEqIf(f.VariantID != 0, "l.variant_id", f.VariantID).OrderBy("l.id").Select("l.variant_id", "l.sku", "l.name").SelectRaw("l.quantity-l.completed-l.cancelled AS quantity").Get[pending](ctx)
		if err != nil {
			return nil, err
		}
		for _, p := range items {
			rows = append(rows, map[string]string{"variant_id": stock.Ref(p.VariantID), "sku": p.SKU, "name": p.Name, "bucket": "on_order", "quantity": p.Quantity.String(), "reserved": "0", "available": "0"})
		}
	}
	return rows, nil
}

type movementRow struct {
	VariantID    int64
	SKU          string
	Name         string
	Quantity     numeric.Decimal
	Value        numeric.Decimal
	BusinessDate string
	Kind         string
	Reason       string
	DocumentID   int64
}

func movements(ctx context.Context, a models.WorkspaceAccess, f Filters) ([]map[string]string, error) {
	q := db.Table("stock_entries as e").Join("stock_journals as j", "j.id", "=", "e.journal_id").Join("stock_documents as d", "d.id", "=", "j.document_id").Join("variants as v", "v.id", "=", "e.variant_id").WhereEq("e.business_id", a.Business.ID).WhereEq("j.business_id", a.Business.ID).WhereEq("d.business_id", a.Business.ID).WhereEq("e.branch_id", f.BranchID).Where("j.business_date", "<=", f.To).WhereEqIf(f.LocationID != 0, "e.location_id", f.LocationID).WhereEqIf(f.VariantID != 0, "e.variant_id", f.VariantID).WhereRaw("(?=0 OR EXISTS(SELECT id FROM products p WHERE p.id=v.product_id AND p.business_id=e.business_id AND p.category_id=?))", f.CategoryID, f.CategoryID).WhereRaw("(?=0 OR EXISTS(SELECT id FROM supplier_products sp WHERE sp.business_id=e.business_id AND sp.variant_id=e.variant_id AND sp.supplier_id=?))", f.SupplierID, f.SupplierID)
	if f.Kind != "valuation" {
		q = q.Where("j.business_date", ">=", f.From)
	}
	if f.Kind == "shrinkage" {
		q = q.WhereRaw("e.quantity < 0 AND d.kind IN ('adjustment', 'count', 'transfer_loss')")
	}
	items, err := q.OrderBy("j.business_date").OrderBy("e.id").Select("e.variant_id", "e.quantity", "e.value", "j.business_date", "d.kind", "d.reason", "d.id as document_id").SelectRaw("COALESCE((SELECT NULLIF(l.sku, '') FROM stock_document_lines l WHERE l.business_id=e.business_id AND l.document_id=d.id AND l.variant_id=e.variant_id ORDER BY l.id LIMIT 1),v.sku) AS sku, COALESCE((SELECT NULLIF(l.name,'') FROM stock_document_lines l WHERE l.business_id=e.business_id AND l.document_id=d.id AND l.variant_id=e.variant_id ORDER BY l.id LIMIT 1),v.name) AS name").Get[movementRow](ctx)
	if err != nil {
		return nil, err
	}
	rows := []map[string]string{}
	totals := map[int64]movementRow{}
	for _, item := range items {
		if f.Kind == "valuation" {
			r := totals[item.VariantID]
			r.SKU = item.SKU
			r.Name = item.Name
			r.Quantity = r.Quantity.Add(item.Quantity)
			r.Value = r.Value.Add(item.Value)
			totals[item.VariantID] = r
			continue
		}
		row := map[string]string{"sku": item.SKU, "name": item.Name, "date": item.BusinessDate, "kind": item.Kind, "document_id": stock.Ref(item.DocumentID), "reason": item.Reason, "quantity": item.Quantity.String()}
		if a.Can("inventory.cost.view", f.BranchID) {
			row["value"] = item.Value.String()
		}
		rows = append(rows, row)
	}
	if f.Kind == "valuation" {
		ids := []int64{}
		for id := range totals {
			ids = append(ids, id)
		}
		sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
		for _, id := range ids {
			v := totals[id]
			rows = append(rows, map[string]string{"variant_id": stock.Ref(id), "sku": v.SKU, "name": v.Name, "quantity": v.Quantity.String(), "value": v.Value.String()})
		}
	}
	return rows, nil
}

type agingRow struct {
	ID           int64
	PartyID      int64
	Name         string
	DueOn        string
	BalanceMinor int64
}

func aging(ctx context.Context, a models.WorkspaceAccess, f Filters) ([]map[string]string, error) {
	table, party, foreign, ledger := "customer_invoices", "customers", "customer_id", "receivable_entries"
	if f.Kind == "supplier_aging" {
		table, party, foreign, ledger = "supplier_invoices", "suppliers", "supplier_id", "payable_entries"
	}
	items, err := db.Table(table+" as i").Join(party+" as p", "p.id", "=", "i."+foreign).WhereEq("i.business_id", a.Business.ID).WhereEq("p.business_id", a.Business.ID).WhereEq("i.branch_id", f.BranchID).WhereRaw("(SELECT COALESCE(SUM(e.amount_minor),0) FROM "+ledger+" e WHERE e.business_id=i.business_id AND e.invoice_id=i.id AND e.document_date<=?) > 0", f.To).Where("i.document_date", "<=", f.To).OrderBy("i.due_on").OrderBy("i.id").Select("i.id", "p.id as party_id", "p.name", "i.due_on").SelectRaw("(SELECT COALESCE(SUM(e.amount_minor),0) FROM "+ledger+" e WHERE e.business_id=i.business_id AND e.invoice_id=i.id AND e.document_date<=?) AS balance_minor", f.To).Get[agingRow](ctx)
	if err != nil {
		return nil, err
	}
	rows := []map[string]string{}
	cutoff, _ := time.Parse("2006-01-02", f.To)
	for _, item := range items {
		due, _ := time.Parse("2006-01-02", item.DueOn)
		days := int(cutoff.Sub(due).Hours() / 24)
		bucket := "not_due"
		switch {
		case days > 90:
			bucket = "over_90"
		case days > 60:
			bucket = "61_90"
		case days > 30:
			bucket = "31_60"
		case days > 0:
			bucket = "1_30"
		}
		rows = append(rows, map[string]string{"invoice_id": stock.Ref(item.ID), "party_id": stock.Ref(item.PartyID), "name": item.Name, "due_on": item.DueOn, "balance_minor": stock.Ref(item.BalanceMinor), "bucket": bucket})
	}
	return rows, nil
}
