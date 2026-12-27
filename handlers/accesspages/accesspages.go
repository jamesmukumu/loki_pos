package accesspages

import (
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/access"
	"app/models"
)

type Filters struct {
	Search string `json:"search"`
	Status string `json:"status"`
	Page   int    `json:"page"`
	Record string `json:"record"`
	Branch string `json:"branch"`
}

func Index(r *web.Request) *web.Response {
	section := r.PathValue("section")
	permissions := map[string]string{"staff": "staff.manage", "invitations": "staff.manage", "roles": "roles.manage", "audit": "audit.view", "business": "branches.manage", "branches": "branches.manage", "locations": "locations.manage", "approvals": ""}
	permission, ok := permissions[section]
	if !ok {
		return web.Abort(404)
	}
	actor := access.From(r)
	if section == "approvals" {
		allowed := actor.CanAny("approvals.manage")
		for _, key := range []string{"purchasing.approve", "transfers.approve", "supplier_returns.approve", "inventory.opening.approve", "adjustments.approve", "counts.reconcile", "transfers.resolve_loss", "credit.exceptions.approve", "credit.writeoff.approve"} {
			allowed = allowed || actor.CanAny(key)
		}
		if !allowed {
			return web.Abort(403)
		}
	} else if err := access.Need(r, permission); err != nil {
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
	for _, ref := range []string{filters.Record, filters.Branch} {
		if ref != "" {
			if id, err := strconv.ParseInt(ref, 10, 64); err != nil || id <= 0 {
				return web.Abort(422)
			}
		}
	}
	businesses, err := access.Workspaces(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	props := inertia.Props{"section": section, "workspace": actor.Visible(), "businesses": businesses, "filters": filters, "permission_keys": access.PermissionKeys}
	props["active_branch_id"] = access.SelectedBranch(r, actor)
	if section == "staff" || section == "invitations" {
		if !actor.Can("staff.manage", 0) {
			return web.Abort(403)
		}
		directory, err := access.LoadDirectory(r, actor.Business.ID, filters.Search, filters.Status, filters.Page)
		if err != nil {
			return web.Fail(err)
		}
		props["has_more"] = len(directory.Members) > 25
		if len(directory.Members) > 25 {
			directory.Members = directory.Members[:25]
		}
		props["directory"] = directory
	}
	switch section {
	case "roles":
		roles, err := model.Query[models.Role]().WhereEq("business_id", actor.Business.ID).OrderBy("name").OrderBy("id").Get(r)
		if err != nil {
			return web.Fail(err)
		}
		grants, err := model.Query[models.RolePermission]().WhereEq("business_id", actor.Business.ID).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		props["roles"] = roles
		props["role_permissions"] = grants
	case "invitations":
		items, err := model.Query[models.Invitation]().WhereEq("business_id", actor.Business.ID).WhereEqIf(filters.Record != "", "id", filters.Record).WhereContainsIf(filters.Search != "", "email", filters.Search).WhereEqIf(filters.Status != "", "status", filters.Status).OrderByDesc("id").Offset((filters.Page - 1) * 25).Limit(26).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		props["has_more"] = len(items) > 25
		if len(items) > 25 {
			items = items[:25]
		}
		props["invitations"] = items
		ids := []int64{}
		for _, item := range items {
			ids = append(ids, item.ID)
		}
		grants, err := model.Query[models.InvitationGrant]().WhereEq("business_id", actor.Business.ID).WhereIn("invitation_id", ids).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		props["invitation_grants"] = grants
	case "branches":
		items, err := model.Query[models.Branch]().WhereEq("business_id", actor.Business.ID).WhereContainsIf(filters.Search != "", "name", filters.Search).WhereEqIf(filters.Status != "", "status", filters.Status).OrderBy("id").Offset((filters.Page - 1) * 25).Limit(26).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		props["has_more"] = len(items) > 25
		if len(items) > 25 {
			items = items[:25]
		}
		props["branches"] = items
	case "locations":
		ids := []int64{}
		for _, branch := range actor.Branches {
			if actor.Can("locations.manage", branch.ID) {
				ids = append(ids, branch.ID)
			}
		}
		items, err := model.Query[models.Location]().WhereEq("business_id", actor.Business.ID).WhereIn("branch_id", ids).WhereEqIf(filters.Branch != "", "branch_id", filters.Branch).WhereContainsIf(filters.Search != "", "name", filters.Search).WhereEqIf(filters.Status != "", "status", filters.Status).OrderBy("id").Offset((filters.Page - 1) * 25).Limit(26).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		props["has_more"] = len(items) > 25
		if len(items) > 25 {
			items = items[:25]
		}
		props["locations"] = items
	case "audit":
		query := model.Query[models.AuditEvent]().WhereEq("business_id", actor.Business.ID)
		if !actor.Can("audit.view", 0) {
			ids := []int64{}
			for _, branch := range actor.Branches {
				if actor.Can("audit.view", branch.ID) {
					ids = append(ids, branch.ID)
				}
			}
			query = query.WhereIn("branch_id", ids)
		}
		items, err := query.WhereContainsIf(filters.Search != "", "operation", filters.Search).OrderByDesc("created_at").OrderByDesc("id").Offset((filters.Page - 1) * 25).Limit(26).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		props["has_more"] = len(items) > 25
		if len(items) > 25 {
			items = items[:25]
		}
		props["audit_events"] = items
	case "approvals":
		query := model.Query[models.Approval]().WhereEq("business_id", actor.Business.ID)
		query = models.CurrentApprovals(query, actor.Membership.ID)
		query = query.WhereGroup(func(q *model.Builder[models.Approval]) *model.Builder[models.Approval] {
			q = q.WhereRaw("1 = 0")
			for _, operation := range []string{"purchasing.approve", "transfers.approve", "supplier_returns.approve", "inventory.opening.approve", "adjustments.approve", "counts.reconcile", "transfers.resolve_loss", "credit.exceptions.approve", "credit.writeoff.approve"} {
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
		items, err := query.WhereEqIf(filters.Record != "", "id", filters.Record).WhereEqIf(filters.Status != "", "status", filters.Status).OrderByDesc("id").Offset((filters.Page - 1) * 25).Limit(26).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		props["has_more"] = len(items) > 25
		if len(items) > 25 {
			items = items[:25]
		}
		approvalRows := []map[string]any{}
		for _, item := range items {
			row := map[string]any{"id": strconv.FormatInt(item.ID, 10), "operation": item.Operation, "document_ref": item.DocumentRef, "document_revision": strconv.FormatInt(item.DocumentRevision, 10), "requested_by": strconv.FormatInt(item.RequestedBy, 10), "status": item.Status, "branch_id": strconv.FormatInt(item.BranchID, 10), "reason": item.Reason, "source_document_id": strconv.FormatInt(item.SourceDocumentID, 10)}
			if actor.Can("inventory.cost.view", item.BranchID) {
				row["amount_minor"] = strconv.FormatInt(item.AmountMinor, 10)
			}
			approvalRows = append(approvalRows, row)
		}
		props["approvals"] = approvalRows
		if actor.Can("approvals.manage", 0) {
			policies, err := model.Query[models.ApprovalPolicy]().WhereEq("business_id", actor.Business.ID).OrderBy("operation").Get(r)
			if err != nil {
				return web.Fail(err)
			}
			props["policies"] = policies
		}
	}
	r.Session().Put("business_id", strconv.FormatInt(actor.Business.ID, 10))
	return inertia.Render("Admin/Access", props)
}
