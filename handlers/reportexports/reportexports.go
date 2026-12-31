package reportexports

import (
	"app/access"
	"app/handlers/inventoryhttp"
	"app/models"
	"app/reports"
	"app/stock"
	"go.laravel.com/web"
	"net/http"
)

func Store(r *web.Request) *web.Response {
	return inventoryhttp.Form[reports.Filters](r, func(f reports.Filters) (stock.Result, error) {
		return reports.RequestExport(r, models.CurrentUser(r).ID, access.From(r).Business.ID, r.Header.Get("Idempotency-Key"), f)
	})
}
func Show(r *web.Request) *web.Response {
	data, err := reports.Download(r, access.From(r), inventoryhttp.ID(r, "export"))
	if err != nil {
		return inventoryhttp.Reply(nil, err)
	}
	return (&web.Response{Status: 200, Body: data, Header: make(http.Header)}).WithHeader("Content-Type", "text/csv; charset=utf-8").WithHeader("Content-Disposition", "attachment; filename=report.csv").WithHeader("Cache-Control", "private, no-store")
}
