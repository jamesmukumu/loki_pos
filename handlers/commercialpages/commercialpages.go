package commercialpages

import (
	"app/access"
	"app/credit"
	"app/handlers/inventoryhttp"
	"app/models"
	"app/reports"
	"app/sales"
	"app/stock"
	"context"
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"
	"strings"
)

type filters struct {
	BranchID   int64  `json:"branch_id,string"`
	RecordID   int64  `json:"record_id,string"`
	Page       int    `json:"page"`
	Kind       string `json:"kind"`
	Rank       string `json:"rank"`
	VariantID  int64  `json:"variant_id,string"`
	CategoryID int64  `json:"category_id,string"`
	SupplierID int64  `json:"supplier_id,string"`
	LocationID int64  `json:"location_id,string"`
	From       string `json:"from"`
	To         string `json:"to"`
}

func Index(r *web.Request) *web.Response {
	businesses, err := access.Workspaces(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	if len(businesses) == 0 {
		return web.Redirect("/admin/activation")
	}
	selected, _ := r.Session().Value[string]("business_id")
	businessID := businesses[0].ID
	for _, b := range businesses {
		if stock.Ref(b.ID) == selected {
			businessID = b.ID
		}
	}
	actor, err := models.LoadWorkspaceAccess(r, models.CurrentUser(r).ID, businessID)
	if err != nil {
		return web.Fail(err)
	}
	f, err := r.Query[filters]()
	if err != nil {
		return web.Fail(err)
	}
	if f.Page < 1 {
		f.Page = 1
	}
	if f.Page > 10000 {
		return web.Abort(422)
	}
	screen := strings.TrimPrefix(r.URL.Path, "/admin/inventory/")
	permission := map[string]string{"sales": "sales.fulfill", "customers": "credit.view", "supplier-finance": "supplier_finance.view", "reports": "reports.inventory.view", "replenishment": "purchasing.view"}[screen]
	if screen == "sales" && !actor.Can("sales.fulfill", f.BranchID) && actor.CanAny("sales.return") {
		permission = "sales.return"
	}
	if screen == "reports" {
		kind := f.Kind
		if kind == "" {
			kind = "stock"
		}
		permission = reports.Permission(kind)
	}
	if permission == "" {
		return web.Abort(404)
	}
	if f.BranchID == 0 {
		for _, b := range actor.Branches {
			if actor.Can(permission, b.ID) {
				f.BranchID = b.ID
				break
			}
		}
	}
	if !actor.Can(permission, f.BranchID) {
		return web.Abort(403)
	}
	data, err := load(r, actor, screen, f)
	if err != nil {
		return inventoryhttp.Reply(nil, err)
	}
	return inertia.Render("Admin/CommercialWorkspace", inertia.Props{"workspace": actor.Visible(), "businesses": businesses, "screen": screen, "filters": f, "data": data, "active_branch_id": stock.Ref(f.BranchID)})
}
func load(ctx context.Context, a models.WorkspaceAccess, screen string, f filters) (map[string]any, error) {
	data := map[string]any{}
	zone := a.Business.Timezone
	for _, b := range a.Branches {
		if b.ID == f.BranchID {
			zone = b.Timezone
		}
	}
	data["today"] = stock.Today(ctx, zone)
	business := a.Business.ID
	offset := (f.Page - 1) * 25
	customers := []models.Customer{}
	if screen == "sales" || screen == "customers" {
		var err error
		customers, err = model.Query[models.Customer]().WhereEq("business_id", business).WhereEq("branch_id", f.BranchID).OrderBy("name").OrderBy("id").Limit(500).Get(ctx)
		if err != nil {
			return nil, err
		}
		if screen == "sales" {
			names := []map[string]string{}
			for _, c := range customers {
				names = append(names, map[string]string{"id": stock.Ref(c.ID), "name": c.Name})
			}
			data["customers"] = names
		} else {
			data["customers"] = customers
		}
	}
	locations, err := model.Query[models.Location]().WhereEq("business_id", business).WhereEq("branch_id", f.BranchID).WhereEq("status", "active").OrderBy("name").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	data["locations"] = locations
	switch screen {
	case "sales":
		items, err := model.Query[models.Sale]().WhereEq("business_id", business).WhereEq("branch_id", f.BranchID).OrderByDesc("id").Offset(offset).Limit(26).Get(ctx)
		if err != nil {
			return nil, err
		}
		data["has_more"] = len(items) > 25
		if len(items) > 25 {
			items = items[:25]
		}
		data["sales"] = items
		variants, err := model.Query[models.Variant]().WhereEq("business_id", business).WhereEq("status", "active").OrderBy("sku").OrderBy("id").Limit(500).Get(ctx)
		if err != nil {
			return nil, err
		}
		data["variants"] = variants
		conversions, err := model.Query[models.UnitConversion]().WhereEq("business_id", business).OrderBy("id").Limit(1000).Get(ctx)
		if err != nil {
			return nil, err
		}
		data["conversions"] = conversions
		lots, err := model.Query[models.InventoryLot]().WhereEq("business_id", business).OrderBy("code").OrderBy("id").Limit(500).Get(ctx)
		if err != nil {
			return nil, err
		}
		data["lots"] = lots
		serials, err := model.Query[models.InventorySerial]().WhereEq("business_id", business).WhereIn("location_id", func() []int64 {
			ids := []int64{}
			for _, l := range locations {
				ids = append(ids, l.ID)
			}
			return ids
		}()).OrderBy("code").OrderBy("id").Limit(500).Get(ctx)
		if err != nil {
			return nil, err
		}
		data["serials"] = serials
		if f.RecordID != 0 {
			sale, err := sales.Find(ctx, business, f.RecordID, false)
			if err != nil {
				return nil, err
			}
			if sale.BranchID != f.BranchID {
				return nil, auth.DenyAsNotFound()
			}
			data["sale"] = sale
			approvals, err := model.Query[models.Approval]().WhereEq("business_id", business).WhereEq("document_ref", "sale:"+stock.Ref(sale.ID)).WhereEq("document_revision", sale.Revision).WhereEq("status", "approved").OrderBy("id").Get(ctx)
			if err != nil {
				return nil, err
			}
			data["approvals"] = approvals
			lines, err := sales.Lines(ctx, business, sale.ID)
			if err != nil {
				return nil, err
			}
			data["lines"] = lines
			fulfillments, err := model.Query[models.SaleFulfillment]().WhereEq("business_id", business).WhereEq("sale_id", sale.ID).OrderBy("id").Get(ctx)
			if err != nil {
				return nil, err
			}
			data["fulfillments"] = fulfillments
		}
	case "customers":
		ids := []int64{}
		for _, c := range customers {
			ids = append(ids, c.ID)
		}
		accounts, err := model.Query[models.CreditAccount]().WhereEq("business_id", business).WhereIn("customer_id", ids).OrderBy("customer_id").Get(ctx)
		if err != nil {
			return nil, err
		}
		data["accounts"] = accounts
		invoices, err := model.Query[models.CustomerInvoice]().WhereEq("business_id", business).WhereEq("branch_id", f.BranchID).OrderByDesc("id").Offset(offset).Limit(25).Get(ctx)
		if err != nil {
			return nil, err
		}
		data["invoices"] = invoices
		receipts, err := model.Query[models.CustomerReceipt]().WhereEq("business_id", business).WhereEq("branch_id", f.BranchID).OrderByDesc("id").Offset(offset).Limit(25).Get(ctx)
		if err != nil {
			return nil, err
		}
		data["receipts"] = receipts
		approvals, err := model.Query[models.Approval]().WhereEq("business_id", business).WhereEq("branch_id", f.BranchID).WhereEq("operation", "credit.writeoff.approve").WhereEq("status", "approved").OrderByDesc("id").Limit(100).Get(ctx)
		if err != nil {
			return nil, err
		}
		data["approvals"] = approvals
		if f.RecordID != 0 {
			if _, err := credit.Customer(ctx, a, f.RecordID, f.BranchID); err != nil {
				return nil, err
			}
			entries, err := model.Query[models.ReceivableEntry]().WhereEq("business_id", business).WhereEq("customer_id", f.RecordID).WhereEq("branch_id", f.BranchID).OrderBy("id").Get(ctx)
			if err != nil {
				return nil, err
			}
			data["statement"] = entries
			deposits, err := model.Query[models.CustomerDepositEntry]().WhereEq("business_id", business).WhereEq("customer_id", f.RecordID).WhereEq("branch_id", f.BranchID).OrderBy("id").Get(ctx)
			if err != nil {
				return nil, err
			}
			data["deposits"] = deposits
		}
	case "supplier-finance":
		suppliers, err := model.Query[models.Supplier]().WhereEq("business_id", business).OrderBy("name").OrderBy("id").Limit(500).Get(ctx)
		if err != nil {
			return nil, err
		}
		data["suppliers"] = suppliers
		invoices, err := model.Query[models.SupplierInvoice]().WhereEq("business_id", business).WhereEq("branch_id", f.BranchID).OrderByDesc("id").Offset(offset).Limit(25).Get(ctx)
		if err != nil {
			return nil, err
		}
		data["invoices"] = invoices
		payments, err := model.Query[models.SupplierPayment]().WhereEq("business_id", business).WhereEq("branch_id", f.BranchID).OrderByDesc("id").Offset(offset).Limit(25).Get(ctx)
		if err != nil {
			return nil, err
		}
		data["payments"] = payments
		credits, err := model.Query[models.SupplierCredit]().WhereEq("business_id", business).WhereEq("branch_id", f.BranchID).OrderByDesc("id").Limit(100).Get(ctx)
		if err != nil {
			return nil, err
		}
		data["credits"] = credits
		returns, err := model.Query[models.StockDocument]().WhereEq("business_id", business).WhereEq("branch_id", f.BranchID).WhereEq("kind", "supplier_return").WhereEq("status", "posted").OrderByDesc("id").Limit(100).Get(ctx)
		if err != nil {
			return nil, err
		}
		data["supplier_returns"] = returns
		receipts, err := model.Query[models.StockDocument]().WhereEq("business_id", business).WhereEq("branch_id", f.BranchID).WhereEq("kind", "goods_receipt").WhereEq("status", "posted").OrderByDesc("id").Limit(100).Get(ctx)
		if err != nil {
			return nil, err
		}
		ids := []int64{}
		for _, d := range receipts {
			ids = append(ids, d.ID)
		}
		lines, err := model.Query[models.StockDocumentLine]().WhereEq("business_id", business).WhereIn("document_id", ids).OrderByDesc("id").Limit(500).Get(ctx)
		if err != nil {
			return nil, err
		}
		data["receipt_lines"] = lines
		entries, err := model.Query[models.PayableEntry]().WhereEq("business_id", business).WhereEq("branch_id", f.BranchID).WhereEqIf(f.RecordID != 0, "supplier_id", f.RecordID).OrderByDesc("id").Limit(100).Get(ctx)
		if err != nil {
			return nil, err
		}
		data["statement"] = entries
	case "reports":
		variants, err := model.Query[models.Variant]().WhereEq("business_id", business).OrderBy("sku").OrderBy("id").Limit(500).Get(ctx)
		if err != nil {
			return nil, err
		}
		data["variants"] = variants
		categories, err := model.Query[models.Category]().WhereEq("business_id", business).OrderBy("name").OrderBy("id").Get(ctx)
		if err != nil {
			return nil, err
		}
		data["categories"] = categories
		suppliers, err := model.Query[models.Supplier]().WhereEq("business_id", business).OrderBy("name").OrderBy("id").Limit(500).Get(ctx)
		if err != nil {
			return nil, err
		}
		data["suppliers"] = suppliers
		report, err := reports.Read(ctx, a, reports.Filters{Kind: f.Kind, Rank: f.Rank, BranchID: f.BranchID, From: f.From, To: f.To, VariantID: f.VariantID, CategoryID: f.CategoryID, SupplierID: f.SupplierID, LocationID: f.LocationID})
		if err != nil {
			return nil, err
		}
		data["report"] = report
		jobs, err := model.Query[models.ReportJob]().WhereEq("business_id", business).WhereEq("requested_by", a.Membership.ID).WhereEq("branch_id", f.BranchID).OrderByDesc("id").Limit(10).Get(ctx)
		if err != nil {
			return nil, err
		}
		for i := range jobs {
			jobs[i].Path = ""
		}
		data["exports"] = jobs
	case "replenishment":
		suggestions, err := reports.Replenishment(ctx, a, f.BranchID)
		if err != nil {
			return nil, err
		}
		data["suggestions"] = suggestions
		branches := stock.VisibleBranches(a, "inventory.view", false)
		warehouses, err := model.Query[models.Location]().WhereEq("business_id", business).WhereIn("branch_id", branches).WhereEq("status", "active").OrderBy("branch_id").OrderBy("name").OrderBy("id").Get(ctx)
		if err != nil {
			return nil, err
		}
		data["warehouse_locations"] = warehouses
	}
	return data, nil
}
