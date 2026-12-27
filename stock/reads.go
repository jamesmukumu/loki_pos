package stock

import (
	"context"
	"encoding/json"

	"app/models"
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

func CanReadDocument(ctx context.Context, actor models.WorkspaceAccess, doc models.StockDocument) bool {
	allowed := false
	switch doc.Kind {
	case "purchase_order", "goods_receipt":
		allowed = actor.Can("purchasing.view", doc.BranchID) || actor.Can("receiving.post", doc.BranchID) || actor.Can("purchasing.create", doc.BranchID)
	case "supplier_return":
		allowed = actor.Can("supplier_returns.create", doc.BranchID) || actor.Can("supplier_returns.approve", doc.BranchID) || actor.Can("supplier_returns.dispatch", doc.BranchID)
	case "transfer", "transfer_dispatch", "transfer_receipt", "transfer_loss":
		allowed = actor.Can("transfers.view", doc.BranchID) || actor.Can("transfers.view", doc.DestinationBranchID) || actor.Can("transfers.dispatch", doc.BranchID) || actor.Can("transfers.receive", doc.DestinationBranchID) || actor.Can("transfers.resolve_loss", doc.BranchID)
		if doc.Kind == "transfer_receipt" {
			allowed = allowed || actor.Can("transfers.receive", doc.BranchID)
		}
		if doc.CreatedBy == actor.Membership.ID {
			allowed = allowed || actor.Can("transfers.request", doc.DestinationBranchID)
		}
	case "count":
		allowed = actor.Can("counts.create", doc.BranchID) || actor.Can("counts.review", doc.BranchID) || actor.Can("counts.assign", doc.BranchID) || actor.Can("counts.reconcile", doc.BranchID)
		if !allowed && actor.Can("counts.enter", doc.BranchID) {
			count, err := model.Query[models.CountAssignment]().WhereEq("business_id", actor.Business.ID).WhereEq("count_id", doc.ID).WhereEq("assignee_id", actor.Membership.ID).Count(ctx)
			allowed = err == nil && count > 0
		}
	case "opening":
		allowed = actor.Can("inventory.view", doc.BranchID) || actor.Can("inventory.opening.create", doc.BranchID) || actor.Can("inventory.opening.approve", doc.BranchID)
	default:
		allowed = actor.Can("inventory.view", doc.BranchID) || actor.Can("adjustments.create", doc.BranchID) || actor.Can("inventory.quarantine.manage", doc.BranchID)
	}
	return allowed
}

func Public(value any) map[string]any {
	data, _ := json.Marshal(value)
	var result map[string]any
	_ = json.Unmarshal(data, &result)
	return result
}

func DocumentDetails(ctx context.Context, actor models.WorkspaceAccess, id int64) (map[string]any, error) {
	doc, err := Document(ctx, actor.Business.ID, id, false)
	if err != nil {
		return nil, err
	}
	if !CanReadDocument(ctx, actor, doc) {
		return nil, auth.Deny("This document is outside your authorized workflow or branch.")
	}
	lines, err := Lines(ctx, actor.Business.ID, id)
	if err != nil {
		return nil, err
	}
	cost := actor.Can("inventory.cost.view", doc.BranchID)
	supervisor := doc.Kind != "count" || actor.Can("counts.review", doc.BranchID) || actor.Can("counts.reconcile", doc.BranchID)
	data := Public(doc)
	if cost {
		data["amount_minor"] = Ref(doc.AmountMinor)
	}
	rows := []map[string]any{}
	for _, line := range lines {
		row := Public(line)
		if doc.Kind == "count" && !supervisor {
			for _, key := range []string{"quantity", "accepted", "quarantined", "rejected", "completed", "cancelled", "source_line_id"} {
				delete(row, key)
			}
		}
		if cost && supervisor {
			row["unit_cost"] = line.UnitCost.String()
			row["landed_cost"] = line.LandedCost.String()
			row["tax_rate"] = line.TaxRate.String()
		}
		if doc.Kind == "count" && supervisor {
			row["expected_quantity"] = line.ExpectedQuantity.String()
			row["counted_quantity"] = line.CountedQuantity.String()
		}
		rows = append(rows, row)
	}
	result := map[string]any{"document": data, "lines": rows, "cost_visible": cost && supervisor, "count_supervisor": supervisor}
	if doc.ApprovalID != 0 {
		approval, err := model.Query[models.Approval]().WhereEq("business_id", actor.Business.ID).WhereEq("id", doc.ApprovalID).First(ctx)
		if err != nil {
			return nil, err
		}
		result["approval"] = map[string]any{"id": Ref(approval.ID), "status": approval.Status, "operation": approval.Operation, "requested_by": Ref(approval.RequestedBy), "document_revision": approval.DocumentRevision}
	}
	if doc.Kind == "transfer" {
		allocations, err := db.Table("stock_allocations as a").Join("stock_document_lines as l", "l.id", "=", "a.source_line_id").WhereEq("a.business_id", actor.Business.ID).WhereEq("l.business_id", actor.Business.ID).WhereEq("l.document_id", id).OrderBy("a.id").Select("a.*").Get[models.StockAllocation](ctx)
		if err != nil {
			return nil, err
		}
		result["allocations"] = allocations
		reservations, err := db.Table("stock_reservation_lines as l").Join("stock_reservations as r", "r.id", "=", "l.reservation_id").WhereEq("l.business_id", actor.Business.ID).WhereEq("r.business_id", actor.Business.ID).WhereEq("r.document_id", id).OrderBy("l.id").Select("l.*").Get[models.StockReservationLine](ctx)
		if err != nil {
			return nil, err
		}
		result["reservation_lines"] = reservations
	}
	if doc.Kind == "count" {
		q := model.Query[models.CountAssignment]().WhereEq("business_id", actor.Business.ID).WhereEq("count_id", id)
		if !supervisor && !actor.Can("counts.assign", doc.BranchID) {
			q = q.WhereEq("assignee_id", actor.Membership.ID)
		}
		assignments, err := q.OrderBy("zone").OrderBy("pass").Get(ctx)
		if err != nil {
			return nil, err
		}
		result["assignments"] = assignments
		ids := []int64{}
		for _, assignment := range assignments {
			ids = append(ids, assignment.ID)
		}
		sessions, err := model.Query[models.CountSession]().WhereEq("business_id", actor.Business.ID).WhereIn("assignment_id", ids).OrderBy("id").Get(ctx)
		if err != nil {
			return nil, err
		}
		if !supervisor {
			own := sessions[:0]
			for _, session := range sessions {
				if session.MemberID == actor.Membership.ID {
					own = append(own, session)
				}
			}
			sessions = own
		}
		result["sessions"] = sessions
		if supervisor {
			decisions, err := model.Query[models.CountDecision]().WhereEq("business_id", actor.Business.ID).WhereEq("count_id", id).OrderBy("id").Get(ctx)
			if err != nil {
				return nil, err
			}
			result["decisions"] = decisions
		}
	}
	return result, nil
}

func VisibleBranches(actor models.WorkspaceAccess, permission string, availability bool) []int64 {
	ids := []int64{}
	for _, branch := range actor.Branches {
		if actor.Can(permission, branch.ID) || availability && actor.CanAny("inventory.view_other_branches") {
			ids = append(ids, branch.ID)
		}
	}
	return ids
}
