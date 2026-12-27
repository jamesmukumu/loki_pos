package inventoryexports

import (
	"app/access"
	"app/catalogue"
	"bytes"
	"encoding/csv"
	"go.laravel.com/db"
	"go.laravel.com/web"
	"net/http"
)

type exportRow struct {
	ID       int64
	Name     string
	Variant  string
	SKU      string
	BaseUnit string
	Tracking string
}

func Show(r *web.Request) *web.Response {
	actor := access.From(r)
	resource := r.PathValue("resource")
	var content bytes.Buffer
	writer := csv.NewWriter(&content)
	switch resource {
	case "template":
		if !actor.Can("catalogue.import", 0) {
			return web.Abort(403)
		}
		_ = writer.Write([]string{"name", "variant", "sku", "base_unit", "tracking", "barcode", "format"})
		_ = writer.Write([]string{"Example product", "Default", "EXAMPLE-001", "each", "none", "", "CODE128"})
	case "media-template":
		if !actor.Can("catalogue.media.manage", 0) {
			return web.Abort(403)
		}
		_ = writer.Write([]string{"sku", "asset_id", "filename", "alt", "primary"})
	case "catalogue":
		if !actor.Can("catalogue.export", 0) || !actor.Can("catalogue.view", 0) {
			return web.Abort(403)
		}
		_ = writer.Write([]string{"name", "variant", "sku", "base_unit", "tracking"})
		cursor := int64(0)
		for {
			items, err := db.Table("variants as v").Join("products as p", "p.id", "=", "v.product_id").Join("inventory_units as u", "u.id", "=", "v.base_unit_id").WhereEq("v.business_id", actor.Business.ID).WhereEq("p.business_id", actor.Business.ID).Where("v.id", ">", cursor).OrderBy("v.id").Limit(500).Select("v.id", "p.name", "v.name as variant", "v.sku", "u.code as base_unit", "v.tracking").Get[exportRow](r)
			if err != nil {
				return web.Fail(err)
			}
			if len(items) == 0 {
				break
			}
			for _, item := range items {
				_ = writer.Write([]string{catalogue.EscapeCSV(item.Name), catalogue.EscapeCSV(item.Variant), catalogue.EscapeCSV(item.SKU), item.BaseUnit, item.Tracking})
				cursor = item.ID
			}
			if content.Len() > 20*1024*1024 {
				return web.Abort(422)
			}
		}
	default:
		return web.Abort(404)
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return web.Fail(err)
	}
	return (&web.Response{Status: 200, Body: content.Bytes(), Header: make(http.Header)}).WithHeader("Content-Type", "text/csv; charset=utf-8").WithHeader("Content-Disposition", "attachment; filename="+resource+".csv").WithHeader("Cache-Control", "private, no-store")
}
