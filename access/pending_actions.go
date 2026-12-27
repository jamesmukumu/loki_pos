package access

import (
	"context"
	"strconv"
	"strings"
	"time"

	"app/models"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

type PendingAction struct {
	Key         string    `json:"key"`
	Category    string    `json:"category"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	BranchID    int64     `json:"branch_id,string"`
	BranchName  string    `json:"branch_name"`
	CreatedAt   time.Time `json:"created_at"`
	Href        string    `json:"href"`
	Label       string    `json:"label"`
	Severity    string    `json:"severity"`
}

type ActionSummary struct {
	Total       int64            `json:"total"`
	Counts      map[string]int64 `json:"counts"`
	Items       []PendingAction  `json:"items"`
	Page        int              `json:"page"`
	HasMore     bool             `json:"has_more"`
	GeneratedAt time.Time        `json:"generated_at"`
}

type actionSource struct {
	category string
	count    func(context.Context) (int64, error)
	load     func(context.Context, int, int) ([]PendingAction, error)
}

func sourceFor[T any](category string, query func() *model.Builder[T], convert func(T) PendingAction) actionSource {
	return actionSource{category: category,
		count: func(ctx context.Context) (int64, error) { count, err := query().Count(ctx); return int64(count), err },
		load: func(ctx context.Context, offset, limit int) ([]PendingAction, error) {
			records, err := query().OrderBy("created_at").OrderBy("id").Offset(offset).Limit(limit).Get(ctx)
			items := make([]PendingAction, 0, len(records))
			for _, record := range records {
				items = append(items, convert(record))
			}
			return items, err
		},
	}
}

func LoadActions(ctx context.Context, actor models.WorkspaceAccess, branchID int64, page, size int, category string) (ActionSummary, error) {
	now := date.Now(ctx)
	summary := ActionSummary{Counts: map[string]int64{}, Items: []PendingAction{}, Page: page, GeneratedAt: now}
	base := "/businesses/" + strconv.FormatInt(actor.Business.ID, 10)
	branchNames := map[int64]string{}
	for _, branch := range actor.Branches {
		branchNames[branch.ID] = branch.Name
	}
	sources := []actionSource{}
	if actor.Can("staff.manage", 0) {
		invitationQuery := func() *model.Builder[models.Invitation] {
			return model.Query[models.Invitation]().WhereEq("business_id", actor.Business.ID).WhereEq("status", "pending")
		}
		convert := func(item models.Invitation, expired bool) PendingAction {
			action := PendingAction{Key: "invitation:" + strconv.FormatInt(item.ID, 10), Category: "invitations", Title: "Invitation delivery needs attention", Description: item.Email + " · Delivery is " + item.DeliveryStatus + ". Review access before resending.", CreatedAt: item.CreatedAt, Href: base + "/access/invitations?record=" + strconv.FormatInt(item.ID, 10), Label: "Review invitation", Severity: "danger"}
			if expired {
				action.Title = "Invitation has expired"
				action.Description = item.Email + " · Resend with current access or cancel this invitation."
				action.Severity = "attention"
			}
			return action
		}
		sources = append(sources,
			sourceFor("invitations", func() *model.Builder[models.Invitation] {
				return invitationQuery().Where("expires_at", ">", now).WhereIn("delivery_status", []string{"failed", "blocked"})
			}, func(item models.Invitation) PendingAction { return convert(item, false) }),
			sourceFor("invitations", func() *model.Builder[models.Invitation] { return invitationQuery().Where("expires_at", "<=", now) }, func(item models.Invitation) PendingAction { return convert(item, true) }))
	}
	approvalQuery := func() *model.Builder[models.Approval] {
		q := model.Query[models.Approval]().WhereEq("business_id", actor.Business.ID).WhereEq("status", "pending").Where("requested_by", "!=", actor.Membership.ID)
		q = models.CurrentApprovals(q, actor.Membership.ID)
		q = q.WhereExists(db.Table("approval_policies as p").Select("p.id").WhereEq("p.business_id", actor.Business.ID).WhereColumn("p.operation", "=", "approvals.operation").WhereColumn("p.revision", "=", "approvals.policy_revision"))
		if branchID != 0 {
			q = q.WhereEq("branch_id", branchID)
		}
		return q.WhereGroup(func(q *model.Builder[models.Approval]) *model.Builder[models.Approval] {
			q = q.WhereRaw("1 = 0")
			for operation := range approvalRequestPermissions {
				if actor.Can(operation, 0) {
					q = q.OrWhereEq("operation", operation)
					continue
				}
				ids := []int64{}
				for _, branch := range actor.Branches {
					if actor.Can(operation, branch.ID) {
						ids = append(ids, branch.ID)
					}
				}
				if len(ids) > 0 {
					q = q.OrWhereGroup(func(item *model.Builder[models.Approval]) *model.Builder[models.Approval] {
						return item.WhereEq("operation", operation).WhereIn("branch_id", ids)
					})
				}
			}
			return q
		})
	}
	sources = append(sources, sourceFor("approvals", approvalQuery, func(item models.Approval) PendingAction {
		return PendingAction{Key: "approval:" + strconv.FormatInt(item.ID, 10), Category: "approvals", Title: "Approval ready for your review", Description: strings.ReplaceAll(item.Operation, ".", " · ") + " · " + item.DocumentRef, BranchID: item.BranchID, BranchName: branchNames[item.BranchID], CreatedAt: item.CreatedAt, Href: base + "/access/approvals?record=" + strconv.FormatInt(item.ID, 10), Label: "Review approval", Severity: "attention"}
	}))
	locationBranches := []int64{}
	for _, branch := range actor.Branches {
		if actor.Can("locations.manage", branch.ID) && (branchID == 0 || branchID == branch.ID) {
			locationBranches = append(locationBranches, branch.ID)
		}
	}
	if len(locationBranches) > 0 {
		sources = append(sources, sourceFor("setup", func() *model.Builder[models.Branch] {
			return model.Query[models.Branch]().WhereEq("business_id", actor.Business.ID).WhereEq("status", "active").WhereIn("id", locationBranches).WhereNotIn("id", db.Table("locations").Select("branch_id").WhereEq("business_id", actor.Business.ID).WhereEq("status", "active"))
		}, func(branch models.Branch) PendingAction {
			return PendingAction{Key: "location-setup:" + strconv.FormatInt(branch.ID, 10), Category: "setup", Title: "Add an active stock location", Description: branch.Name + " needs a location before stock can be organized here.", BranchID: branch.ID, BranchName: branch.Name, CreatedAt: branch.CreatedAt, Href: base + "/settings/locations?branch=" + strconv.FormatInt(branch.ID, 10), Label: "Set up location", Severity: "attention"}
		}))
	}
	countBranches := []int64{}
	for _, branch := range actor.Branches {
		if (actor.Can("counts.assign", branch.ID) || actor.Can("counts.cancel", branch.ID)) && (branchID == 0 || branch.ID == branchID) {
			countBranches = append(countBranches, branch.ID)
		}
	}
	if len(countBranches) > 0 {
		sources = append(sources, sourceFor("inventory", func() *model.Builder[models.StockDocument] {
			return model.Query[models.StockDocument]().WhereEq("business_id", actor.Business.ID).WhereEq("kind", "count").WhereIn("branch_id", countBranches).WhereIn("status", []string{"counting", "recount_required", "submitted", "pending_approval"})
		}, func(doc models.StockDocument) PendingAction {
			return PendingAction{Key: "count-freeze:" + strconv.FormatInt(doc.ID, 10), Category: "inventory", Title: "Stocktake location remains frozen", Description: doc.Reference + " · Complete coverage, review and reconcile, or supervise cancellation.", BranchID: doc.BranchID, BranchName: branchNames[doc.BranchID], CreatedAt: doc.CreatedAt, Href: "/admin/inventory/stocktaking?branch=0&record=" + strconv.FormatInt(doc.ID, 10), Label: "Open stocktake", Severity: "attention"}
		}))
	}
	if actor.Can("catalogue.manage", 0) {
		sources = append(sources, sourceFor("inventory", func() *model.Builder[models.InventoryOutbox] {
			return model.Query[models.InventoryOutbox]().WhereEq("business_id", actor.Business.ID).WhereEq("status", "failed").WhereIn("event_type", []string{"media.process", "labels.render", "catalogue.import"})
		}, func(event models.InventoryOutbox) PendingAction {
			return PendingAction{Key: "inventory-job:" + strconv.FormatInt(event.ID, 10), Category: "inventory", Title: "Inventory processing needs attention", Description: strings.ReplaceAll(event.EventType, ".", " · ") + " · " + event.LastError, CreatedAt: event.CreatedAt, Href: "/admin/inventory/products", Label: "Review inventory jobs", Severity: "danger"}
		}))
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	type countResult struct {
		index int
		count int64
		err   error
	}
	results := make(chan countResult, len(sources))
	for i, source := range sources {
		go func() { count, err := source.count(ctx); results <- countResult{i, count, err} }()
	}
	counts := make([]int64, len(sources))
	var firstErr error
	for range sources {
		result := <-results
		if result.err != nil && firstErr == nil {
			firstErr = result.err
			cancel()
		}
		counts[result.index] = result.count
		summary.Counts[sources[result.index].category] += result.count
	}
	if firstErr != nil {
		return summary, firstErr
	}
	offset := int64((page - 1) * size)
	for i, source := range sources {
		if category != "" && source.category != category {
			continue
		}
		summary.Total += counts[i]
		if offset >= counts[i] {
			offset -= counts[i]
			continue
		}
		if len(summary.Items) >= size {
			continue
		}
		items, err := source.load(ctx, int(offset), size-len(summary.Items))
		if err != nil {
			return summary, err
		}
		summary.Items = append(summary.Items, items...)
		offset = 0
	}
	summary.HasMore = int64(page*size) < summary.Total
	return summary, nil
}
