package inventorypages

import (
	"app/access"
	"app/catalogue"
	"app/handlers/inventoryhttp"
	"app/models"
	"app/reports"
	"app/stock"
	"context"
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"
	"strconv"
	"strings"
)

type Filters struct {
	Search string `json:"search"`
	Status string `json:"status"`
	Page   int    `json:"page"`
	Branch string `json:"branch"`
	Record string `json:"record"`
	View   string `json:"view"`
}

func Index(r *web.Request) *web.Response {
	businesses, err := access.Workspaces(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	if len(businesses) == 0 {
		return inertia.Render("Admin/InventoryWorkspace", inertia.Props{"businesses": businesses, "screen": "overview", "data": map[string]any{}})
	}
	selected, _ := r.Session().Value[string]("business_id")
	businessID := businesses[0].ID
	for _, business := range businesses {
		if selected == stock.Ref(business.ID) {
			businessID = business.ID
		}
	}
	actor, err := models.LoadWorkspaceAccess(r, models.CurrentUser(r).ID, businessID)
	if err != nil {
		return web.Fail(err)
	}
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	if filters.Page < 1 {
		filters.Page = 1
	}
	if filters.Page > 10000 || len(filters.Search) > 100 {
		return web.Abort(422)
	}
	if filters.Branch == "" {
		filters.Branch = access.SelectedBranch(r, actor)
	}
	for _, value := range []string{filters.Branch, filters.Record} {
		if value != "" {
			id, err := strconv.ParseInt(value, 10, 64)
			if err != nil || id < 0 {
				return web.Abort(422)
			}
		}
	}
	screen := strings.TrimPrefix(r.URL.Path, "/admin/inventory/")
	if r.URL.Path == "/admin" {
		screen = "overview"
	}
	allowed := map[string]bool{"overview": true, "products": true, "stock": true, "purchasing": true, "transfers": true, "stocktaking": true, "adjustments": true, "tracking": true, "reports": true}
	if !allowed[screen] {
		return web.Abort(404)
	}
	data, err := load(r, actor, screen, filters)
	if err != nil {
		return inventoryhttp.Reply(nil, err)
	}
	return inertia.Render("Admin/InventoryWorkspace", inertia.Props{"workspace": actor.Visible(), "businesses": businesses, "active_branch_id": filters.Branch, "screen": screen, "filters": filters, "data": data})
}

type part struct {
	data map[string]any
	err  error
}

func load(ctx context.Context, actor models.WorkspaceAccess, screen string, f Filters) (map[string]any, error) {
	tasks := []func() (map[string]any, error){func() (map[string]any, error) { return options(ctx, actor) }, func() (map[string]any, error) { return records(ctx, actor, screen, f) }}
	channel := make(chan part, len(tasks))
	for _, task := range tasks {
		go func() { data, err := task(); channel <- part{data, err} }()
	}
	result := map[string]any{}
	var first error
	for range tasks {
		p := <-channel
		if p.err != nil && first == nil {
			first = p.err
		}
		for key, value := range p.data {
			result[key] = value
		}
	}
	if first != nil {
		return nil, first
	}
	if f.Record != "" {
		id, _ := strconv.ParseInt(f.Record, 10, 64)
		details, err := stock.DocumentDetails(ctx, actor, id)
		if err != nil {
			return nil, err
		}
		result["detail"] = details
		if err := put(ctx, result, "media", model.Query[models.MediaAsset]().WhereEq("business_id", actor.Business.ID).WhereEq("document_id", id).OrderByDesc("id").Limit(100)); err != nil {
			return nil, err
		}
		if err := put(ctx, result, "evidence", model.Query[models.StockEvidence]().WhereEq("business_id", actor.Business.ID).WhereEq("document_id", id).OrderBy("id")); err != nil {
			return nil, err
		}
	}
	return result, nil
}
func put[T any](ctx context.Context, result map[string]any, key string, query *model.Builder[T]) error {
	items, err := query.Get(ctx)
	result[key] = items
	return err
}
func options(ctx context.Context, a models.WorkspaceAccess) (map[string]any, error) {
	result := map[string]any{}
	biz := a.Business.ID
	if a.CanAny("catalogue.view") || a.Can("catalogue.manage", 0) {
		variants, err := model.Query[models.Variant]().WhereEq("business_id", biz).WhereEq("status", "active").OrderBy("sku").Limit(500).Get(ctx)
		if err != nil {
			return nil, err
		}
		result["variant_options"] = variants
		ids := []int64{}
		for _, v := range variants {
			ids = append(ids, v.ID)
		}
		if err := put(ctx, result, "conversion_options", model.Query[models.UnitConversion]().WhereEq("business_id", biz).WhereIn("variant_id", ids).WhereEq("status", "active").OrderBy("code")); err != nil {
			return nil, err
		}
		if err := put(ctx, result, "categories", model.Query[models.Category]().WhereEq("business_id", biz).OrderBy("name").Limit(500)); err != nil {
			return nil, err
		}
		if err := put(ctx, result, "brands", model.Query[models.Brand]().WhereEq("business_id", biz).OrderBy("name").Limit(500)); err != nil {
			return nil, err
		}
	}
	branches := stock.VisibleBranches(a, "business.view", false)
	if err := put(ctx, result, "locations", model.Query[models.Location]().WhereEq("business_id", biz).WhereIn("branch_id", branches).WhereEq("status", "active").OrderBy("name")); err != nil {
		return nil, err
	}
	if a.CanAny("suppliers.view") || a.Can("suppliers.manage", 0) {
		if err := put(ctx, result, "supplier_options", model.Query[models.Supplier]().WhereEq("business_id", biz).WhereEq("status", "active").OrderBy("name").Limit(500)); err != nil {
			return nil, err
		}
	}
	if a.CanAny("barcode.print") {
		if err := put(ctx, result, "label_templates", model.Query[models.LabelTemplate]().WhereEq("business_id", biz).WhereEq("status", "active").OrderBy("name")); err != nil {
			return nil, err
		}
	}
	if a.CanAny("counts.assign") {
		members, err := model.Query[models.Membership]().WhereEq("business_id", biz).WhereEq("status", "active").Limit(500).Get(ctx)
		if err != nil {
			return nil, err
		}
		rows := []map[string]string{}
		for _, member := range members {
			user, err := model.Find[models.User](ctx, member.UserID)
			if err != nil {
				return nil, err
			}
			rows = append(rows, map[string]string{"id": stock.Ref(member.ID), "name": user.Name})
		}
		result["members"] = rows
	}
	return result, nil
}
func records(ctx context.Context, a models.WorkspaceAccess, screen string, f Filters) (map[string]any, error) {
	result := map[string]any{}
	biz := a.Business.ID
	offset := (f.Page - 1) * 25
	switch screen {
	case "products":
		if !a.CanAny("catalogue.view") {
			return nil, auth.Deny("Catalogue access is required.")
		}
		productQuery := model.Query[models.Product]().WhereEq("business_id", biz).WhereEqIf(f.Status != "", "status", f.Status)
		if f.Search != "" {
			productQuery = productQuery.WhereRaw("(products.name LIKE ? OR EXISTS (SELECT v.id FROM variants v WHERE v.business_id=products.business_id AND v.product_id=products.id AND v.sku LIKE ?))", "%"+f.Search+"%", "%"+f.Search+"%")
		}
		products, err := productQuery.OrderByDesc("id").Offset(offset).Limit(26).Get(ctx)
		if err != nil {
			return nil, err
		}
		result["has_more"] = len(products) > 25
		if len(products) > 25 {
			products = products[:25]
		}
		result["products"] = products
		ids := []int64{}
		for _, p := range products {
			ids = append(ids, p.ID)
		}
		variants, err := model.Query[models.Variant]().WhereEq("business_id", biz).WhereIn("product_id", ids).OrderBy("sku").Get(ctx)
		if err != nil {
			return nil, err
		}
		rows := []map[string]any{}
		variantIDs := []int64{}
		for _, v := range variants {
			row := stock.Public(v)
			row["image_url"] = catalogue.ThumbnailURL(ctx, biz, v.ProductID, v.ID)
			rows = append(rows, row)
			variantIDs = append(variantIDs, v.ID)
		}
		result["variants"] = rows
		if err := put(ctx, result, "product_media", model.Query[models.ProductMedia]().WhereEq("business_id", biz).WhereIn("product_id", ids).OrderBy("position")); err != nil {
			return nil, err
		}
		if err := put(ctx, result, "variant_media", model.Query[models.VariantMedia]().WhereEq("business_id", biz).WhereIn("variant_id", variantIDs).OrderBy("position")); err != nil {
			return nil, err
		}
		if err := put(ctx, result, "barcodes", model.Query[models.Barcode]().WhereEq("business_id", biz).WhereIn("variant_id", variantIDs).OrderBy("id")); err != nil {
			return nil, err
		}
		if a.Can("catalogue.manage", 0) {
			if err := put(ctx, result, "media", model.Query[models.MediaAsset]().WhereEq("business_id", biz).WhereEq("document_id", 0).OrderByDesc("id").Limit(100)); err != nil {
				return nil, err
			}
			if err := put(ctx, result, "imports", model.Query[models.CatalogueImport]().WhereEq("business_id", biz).OrderByDesc("id").Limit(10)); err != nil {
				return nil, err
			}
			jobs, err := model.Query[models.CatalogueImport]().WhereEq("business_id", biz).OrderByDesc("id").Limit(1).Get(ctx)
			if err != nil {
				return nil, err
			}
			if len(jobs) > 0 {
				if err := put(ctx, result, "import_rows", model.Query[models.CatalogueImportRow]().WhereEq("business_id", biz).WhereEq("import_id", jobs[0].ID).OrderBy("row_number").Limit(100)); err != nil {
					return nil, err
				}
			}
			if err := put(ctx, result, "assortments", model.Query[models.BranchAssortment]().WhereEq("business_id", biz).OrderBy("branch_id").Limit(500)); err != nil {
				return nil, err
			}
		}
	case "stock", "overview", "reports":
		branches := stock.VisibleBranches(a, "inventory.view", f.View == "availability")
		if f.Branch != "" && f.Branch != "0" {
			filtered := []int64{}
			for _, id := range branches {
				if stock.Ref(id) == f.Branch {
					filtered = append(filtered, id)
				}
			}
			branches = filtered
		}
		if screen == "overview" {
			summary, err := reports.Dashboard(ctx, a, branches)
			if err != nil {
				return nil, err
			}
			result["commercial_summary"] = summary
		}
		items, err := model.Query[models.StockBalance]().WhereEq("business_id", biz).WhereIn("branch_id", branches).WhereEqIf(f.Status != "", "bucket", f.Status).WhereRaw("(? = '' OR EXISTS (SELECT v.id FROM variants v WHERE v.business_id = stock_balances.business_id AND v.id=stock_balances.variant_id AND (v.sku LIKE ? OR v.name LIKE ?)))", f.Search, "%"+f.Search+"%", "%"+f.Search+"%").OrderByDesc("id").Offset(offset).Limit(26).Get(ctx)
		if err != nil {
			return nil, err
		}
		result["has_more"] = len(items) > 25
		if len(items) > 25 {
			items = items[:25]
		}
		rows := []map[string]any{}
		for _, item := range items {
			row := stock.Public(item)
			row["available"] = item.Quantity.Sub(item.Reserved).String()
			if item.LotID != 0 {
				lot, err := model.Query[models.InventoryLot]().WhereEq("business_id", biz).WhereEq("id", item.LotID).First(ctx)
				if err != nil {
					return nil, err
				}
				branch, err := model.Query[models.Branch]().WhereEq("business_id", biz).WhereEq("id", item.BranchID).First(ctx)
				if err != nil {
					return nil, err
				}
				if lot.Status != "active" || lot.ExpiresOn != "" && lot.ExpiresOn <= stock.Today(ctx, branch.Timezone) {
					row["available"] = "0"
					row["availability_hold"] = true
				}
			}
			variant, err := model.Find[models.Variant](ctx, item.VariantID)
			if err != nil {
				return nil, err
			}
			row["sku"] = variant.SKU
			row["name"] = variant.Name
			if f.Search != "" && !strings.Contains(strings.ToLower(variant.SKU+" "+variant.Name), strings.ToLower(f.Search)) {
				continue
			}
			if a.Can("inventory.cost.view", item.BranchID) {
				row["value"] = item.Value.String()
			}
			rows = append(rows, row)
		}
		result["balances"] = rows
		values, err := model.Query[models.BranchValuation]().WhereEq("business_id", biz).WhereIn("branch_id", branches).OrderBy("variant_id").Limit(500).Get(ctx)
		if err != nil {
			return nil, err
		}
		valuation := []map[string]any{}
		for _, v := range values {
			if a.Can("inventory.valuation.view", v.BranchID) {
				row := stock.Public(v)
				row["value"] = v.Value.String()
				if v.Quantity.Sign() > 0 {
					row["average_cost"] = v.Value.Div(v.Quantity, 8).String()
				}
				valuation = append(valuation, row)
			}
		}
		result["valuations"] = valuation
		entries, err := model.Query[models.StockEntry]().WhereEq("business_id", biz).WhereIn("branch_id", branches).OrderByDesc("id").Offset(offset).Limit(25).Get(ctx)
		if err != nil {
			return nil, err
		}
		movements := []map[string]any{}
		for _, e := range entries {
			row := stock.Public(e)
			if a.Can("inventory.cost.view", e.BranchID) {
				row["value"] = e.Value.String()
			}
			movements = append(movements, row)
		}
		result["movements"] = movements
	case "purchasing":
		if !a.CanAny("purchasing.view") && !a.CanAny("receiving.post") && !a.CanAny("suppliers.view") {
			return nil, auth.Deny("Procurement access is required.")
		}
		if a.CanAny("suppliers.view") {
			if err := put(ctx, result, "suppliers", model.Query[models.Supplier]().WhereEq("business_id", biz).WhereContainsIf(f.Search != "", "name", f.Search).OrderBy("name").Offset(offset).Limit(25)); err != nil {
				return nil, err
			}
		}
	case "tracking":
		branches := stock.VisibleBranches(a, "inventory.trace.view", false)
		balances, err := model.Query[models.StockBalance]().WhereEq("business_id", biz).WhereIn("branch_id", branches).Get(ctx)
		if err != nil {
			return nil, err
		}
		lots, serials := []int64{}, []int64{}
		for _, b := range balances {
			if b.LotID != 0 {
				lots = append(lots, b.LotID)
			}
			if b.SerialID != 0 {
				serials = append(serials, b.SerialID)
			}
		}
		if err := put(ctx, result, "lots", model.Query[models.InventoryLot]().WhereEq("business_id", biz).WhereIn("id", lots).WhereContainsIf(f.Search != "", "code", f.Search).OrderBy("expires_on").Offset(offset).Limit(25)); err != nil {
			return nil, err
		}
		if err := put(ctx, result, "serials", model.Query[models.InventorySerial]().WhereEq("business_id", biz).WhereIn("id", serials).WhereContainsIf(f.Search != "", "code", f.Search).OrderBy("code").Offset(offset).Limit(25)); err != nil {
			return nil, err
		}
	}
	if screen == "purchasing" || screen == "transfers" || screen == "stocktaking" || screen == "adjustments" || screen == "overview" {
		kinds := map[string][]string{"purchasing": {"purchase_order", "goods_receipt", "supplier_return"}, "transfers": {"transfer", "transfer_loss"}, "stocktaking": {"count"}, "adjustments": {"opening", "adjustment", "reclassification"}, "overview": {"opening", "purchase_order", "goods_receipt", "transfer", "count", "adjustment", "supplier_return"}}[screen]
		items, err := model.Query[models.StockDocument]().WhereEq("business_id", biz).WhereIn("kind", kinds).WhereContainsIf(f.Search != "", "reference", f.Search).WhereEqIf(f.Status != "", "status", f.Status).WhereRaw("(? IN ('', '0') OR branch_id = ? OR destination_branch_id = ?)", f.Branch, f.Branch, f.Branch).OrderByDesc("id").Offset(offset).Limit(26).Get(ctx)
		if err != nil {
			return nil, err
		}
		result["has_more"] = len(items) > 25
		if len(items) > 25 {
			items = items[:25]
		}
		rows := []map[string]any{}
		for _, doc := range items {
			if stock.CanReadDocument(ctx, a, doc) {
				rows = append(rows, stock.Public(doc))
			}
		}
		result["documents"] = rows
	}
	if a.CanAny("devices.manage") {
		scanners, err := model.Query[models.ScannerProfile]().WhereEq("business_id", biz).OrderBy("name").Limit(100).Get(ctx)
		if err != nil {
			return nil, err
		}
		visible := []models.ScannerProfile{}
		for _, s := range scanners {
			if a.Can("devices.manage", s.BranchID) {
				visible = append(visible, s)
			}
		}
		result["scanners"] = visible
		if a.Can("devices.manage", 0) {
			if err := put(ctx, result, "parsers", model.Query[models.BarcodeParser]().WhereEq("business_id", biz).OrderBy("name").Limit(100)); err != nil {
				return nil, err
			}
		}
	}
	if screen == "products" && a.Can("catalogue.manage", 0) {
		if err := put(ctx, result, "failed_jobs", model.Query[models.InventoryOutbox]().WhereEq("business_id", biz).WhereEq("status", "failed").WhereIn("event_type", []string{"media.process", "labels.render", "catalogue.import"}).OrderBy("id").Limit(25)); err != nil {
			return nil, err
		}
	}
	if a.CanAny("barcode.print") {
		jobs, err := model.Query[models.LabelJob]().WhereEq("business_id", biz).OrderByDesc("id").Limit(25).Get(ctx)
		if err != nil {
			return nil, err
		}
		visible := []models.LabelJob{}
		for _, j := range jobs {
			if a.Can("barcode.print", j.BranchID) {
				visible = append(visible, j)
			}
		}
		result["label_jobs"] = visible
	}
	return result, nil
}
