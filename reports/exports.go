package reports

import (
	"app/catalogue"
	"app/models"
	"app/stock"
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"sort"
	"time"
)

func RequestExport(ctx context.Context, userID, businessID int64, key string, f Filters) (stock.Result, error) {
	if err := stock.RequireKey(key); err != nil {
		return stock.Result{}, err
	}
	return stock.Change(ctx, userID, businessID, "reports.export", f.BranchID, "report.export", key, f, func(ctx context.Context, a models.WorkspaceAccess) (stock.Result, error) {
		filters, err := Normalize(ctx, a, f)
		if err != nil {
			return stock.Result{}, err
		}
		data, err := json.Marshal(filters)
		if err != nil {
			return stock.Result{}, err
		}
		job := models.ReportJob{BusinessID: businessID, BranchID: f.BranchID, RequestedBy: a.Membership.ID, Kind: filters.Kind, Filters: string(data), Status: "queued", CostVisible: a.Can("inventory.cost.view", f.BranchID), MarginVisible: a.Can("reports.margin.view", f.BranchID), DataThrough: date.Now(ctx), ExpiresAt: date.Now(ctx).Add(24 * time.Hour)}
		if err := model.Create(ctx, &job); err != nil {
			return stock.Result{}, err
		}
		if err := stock.Outbox(ctx, a, models.StockDocument{ID: job.ID, BranchID: f.BranchID, Revision: 1}, "reports.render", 0); err != nil {
			return stock.Result{}, err
		}
		err = stock.Audit(ctx, a, f.BranchID, "report.export_requested", "report_job", job.ID, "Private report export", filters)
		return stock.Result{DocumentID: job.ID, State: "queued"}, err
	})
}
func RenderExport(ctx context.Context, businessID, id int64) error {
	job, err := model.Query[models.ReportJob]().WhereEq("business_id", businessID).WhereEq("id", id).First(ctx)
	if err != nil {
		return err
	}
	if job.Status == "ready" {
		return nil
	}
	member, err := model.Query[models.Membership]().WhereEq("business_id", businessID).WhereEq("id", job.RequestedBy).First(ctx)
	if err != nil {
		return err
	}
	actor, err := models.LoadWorkspaceAccess(ctx, member.UserID, businessID)
	if err != nil {
		return err
	}
	if !actor.Can("reports.export", job.BranchID) {
		return auth.Deny("Export access was revoked.")
	}
	var filters Filters
	if err := json.Unmarshal([]byte(job.Filters), &filters); err != nil {
		return err
	}
	report, err := Read(ctx, actor, filters)
	if err != nil {
		return err
	}
	columns := []string{}
	if len(report.Rows) > 0 {
		for k := range report.Rows[0] {
			columns = append(columns, k)
		}
		sort.Strings(columns)
	}
	var buffer bytes.Buffer
	writer := csv.NewWriter(&buffer)
	if err := writer.Write(columns); err != nil {
		return err
	}
	for _, row := range report.Rows {
		values := []string{}
		for _, k := range columns {
			values = append(values, catalogue.EscapeCSV(row[k]))
		}
		if err := writer.Write(values); err != nil {
			return err
		}
		if buffer.Len() > 20*1024*1024 {
			return stock.Invalid("Narrow this report before exporting more than 20 MB.")
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return err
	}
	path := "reports/" + stock.Ref(businessID) + "/" + stock.Ref(id) + ".csv"
	if err := storage.From(ctx).Disk("local").Put(ctx, path, buffer.Bytes()); err != nil {
		return err
	}
	job.CostVisible = actor.Can("inventory.cost.view", job.BranchID)
	job.MarginVisible = actor.Can("reports.margin.view", job.BranchID)
	job.Path = path
	job.Status = "ready"
	job.DataThrough = report.DataThrough
	return model.Save(ctx, &job)
}
func Download(ctx context.Context, a models.WorkspaceAccess, id int64) ([]byte, error) {
	job, err := model.Query[models.ReportJob]().WhereEq("business_id", a.Business.ID).WhereEq("id", id).WhereEq("requested_by", a.Membership.ID).First(ctx)
	if err != nil {
		return nil, err
	}
	if !a.Can("reports.export", job.BranchID) {
		return nil, auth.Deny("Export permission is required.")
	}
	var f Filters
	if err := json.Unmarshal([]byte(job.Filters), &f); err != nil {
		return nil, err
	}
	if _, err := Normalize(ctx, a, f); err != nil {
		return nil, err
	}
	if job.Status != "ready" || !job.ExpiresAt.After(date.Now(ctx)) {
		return nil, stock.Conflict("EXPORT_UNAVAILABLE", "This export is not ready or has expired.")
	}
	if job.CostVisible && !a.Can("inventory.cost.view", job.BranchID) || job.MarginVisible && !a.Can("reports.margin.view", job.BranchID) {
		return nil, auth.Deny("Sensitive report access changed. Request a new export.")
	}
	return storage.From(ctx).Disk("local").GetWithLimit(ctx, job.Path, 20*1024*1024)
}
