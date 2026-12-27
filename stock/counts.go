package stock

import (
	"context"
	"encoding/json"
	"sort"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

type CountScope struct {
	Mode             string   `json:"mode"`
	CategoryID       int64    `json:"category_id,string"`
	VariantIDs       []string `json:"variant_ids"`
	ABC              string   `json:"abc"`
	RecountThreshold string   `json:"recount_threshold_percent"`
}

func countScope(doc models.StockDocument) (CountScope, error) {
	var scope CountScope
	if doc.Scope != "" {
		if err := json.Unmarshal([]byte(doc.Scope), &scope); err != nil {
			return scope, Invalid("Invalid count scope.")
		}
	}
	if scope.Mode == "" {
		scope.Mode = "full"
	}
	if scope.Mode != "full" && scope.Mode != "category" && scope.Mode != "variants" && scope.Mode != "abc" {
		return scope, Invalid("Choose full, category, variants or ABC count scope.")
	}
	if len(scope.VariantIDs) > 500 {
		return scope, Invalid("Select at most 500 variants per count.")
	}
	if scope.RecountThreshold == "" {
		scope.RecountThreshold = "0"
	}
	q, err := Q(scope.RecountThreshold)
	if err != nil || q.Sign() < 0 {
		return scope, Invalid("Recount threshold must be a nonnegative percentage.")
	}
	return scope, nil
}

type AssignmentInput struct {
	Zone       string `json:"zone"`
	Pass       int    `json:"pass"`
	AssigneeID int64  `json:"assignee_id,string"`
	Revision   int64  `json:"revision"`
}

func AssignCount(ctx context.Context, userID, businessID, countID int64, form AssignmentInput) (Result, error) {
	initial, err := Document(ctx, businessID, countID, false)
	if err != nil {
		return Result{}, err
	}
	return Change(ctx, userID, businessID, "counts.assign", initial.BranchID, "count.assign", "", form, func(ctx context.Context, actor models.WorkspaceAccess) (Result, error) {
		doc, err := Document(ctx, businessID, countID, true)
		if err != nil {
			return Result{}, err
		}
		if doc.Kind != "count" || (doc.Status != "draft" && doc.Status != "counting" && doc.Status != "recount_required") {
			return Result{}, Conflict("INVALID_STATE", "Assignments are closed for this count.")
		}
		if form.Zone == "" || len(form.Zone) > 80 || (form.Pass != 1 && form.Pass != 2) {
			return Result{}, Invalid("Enter a zone up to 80 characters and pass 1 or 2.")
		}
		member, err := model.Query[models.Membership]().WhereEq("business_id", businessID).WhereEq("id", form.AssigneeID).WhereEq("status", "active").First(ctx)
		if err != nil {
			return Result{}, auth.DenyAsNotFound()
		}
		counter, err := models.LoadWorkspaceAccess(ctx, member.UserID, businessID)
		if err != nil {
			return Result{}, err
		}
		if !counter.Can("counts.enter", doc.BranchID) {
			return Result{}, Invalid("The assignee needs count-entry access to this branch.")
		}
		if form.Pass == 2 {
			first, err := model.Query[models.CountAssignment]().WhereEq("business_id", businessID).WhereEq("count_id", countID).WhereEq("zone", form.Zone).WhereEq("pass", 1).First(ctx)
			if err != nil {
				return Result{}, Invalid("A recount zone must match first-pass coverage.")
			}
			if first.AssigneeID == form.AssigneeID {
				return Result{}, Invalid("An independent counter must perform the recount.")
			}
		}
		item, created, err := model.FirstOrCreate[models.CountAssignment](ctx, db.Values{"business_id": businessID, "count_id": countID, "zone": form.Zone, "pass": form.Pass}, db.Values{"id": NewID(ctx), "assignee_id": form.AssigneeID, "status": "assigned", "revision": 1, "generation": doc.Generation})
		if err != nil {
			return Result{}, err
		}
		if !created {
			if item.Revision != form.Revision {
				return Result{}, Conflict("REVISION_CONFLICT", "The assignment changed. Reload before reassigning.")
			}
			if _, err := model.Query[models.CountSession]().WhereEq("business_id", businessID).WhereEq("assignment_id", item.ID).WhereEq("status", "active").Update(ctx, db.Values{"status": "closed"}); err != nil {
				return Result{}, err
			}
			item.AssigneeID = form.AssigneeID
			if _, err := model.Query[models.CountDecision]().WhereEq("business_id", businessID).WhereEq("count_id", countID).WhereEq("zone", form.Zone).Delete(ctx); err != nil {
				return Result{}, err
			}
			item.Revision++
			item.Status = "assigned"
			if err := model.Save(ctx, &item); err != nil {
				return Result{}, err
			}
		}
		if err := Audit(ctx, actor, doc.BranchID, "count.assigned", "count_assignment", item.ID, "Count coverage assigned", map[string]any{"count_id": Ref(countID), "zone": item.Zone, "pass": item.Pass, "assignee_id": Ref(item.AssigneeID)}); err != nil {
			return Result{}, err
		}
		return Result{DocumentID: item.ID, State: item.Status, Revision: item.Revision}, nil
	})
}

func FreezeCount(ctx context.Context, userID, businessID, id, revision int64, key string) (Result, error) {
	if err := RequireKey(key); err != nil {
		return Result{}, err
	}
	initial, err := Document(ctx, businessID, id, false)
	if err != nil {
		return Result{}, err
	}
	return Change(ctx, userID, businessID, "counts.create", initial.BranchID, "count.freeze:"+Ref(id), key, revision, func(ctx context.Context, actor models.WorkspaceAccess) (Result, error) {
		doc, err := Document(ctx, businessID, id, true)
		if err != nil {
			return Result{}, err
		}
		if err := Revision(doc, revision); err != nil {
			return Result{}, err
		}
		if doc.Kind != "count" || doc.Status != "draft" {
			return Result{}, Conflict("INVALID_STATE", "Only a draft count can freeze a location.")
		}
		scope, err := countScope(doc)
		if err != nil {
			return Result{}, err
		}
		assigned, err := model.Query[models.CountAssignment]().WhereEq("business_id", businessID).WhereEq("count_id", id).WhereEq("pass", 1).Count(ctx)
		if err != nil {
			return Result{}, err
		}
		if assigned == 0 {
			return Result{}, Conflict("INCOMPLETE_COUNT_COVERAGE", "Assign at least one physical zone before freezing.")
		}
		if _, err := Prepare(ctx, actor, doc, []int64{doc.LocationID}, nil); err != nil {
			return Result{}, err
		}
		control, err := model.Query[models.LocationControl]().WhereEq("business_id", businessID).WhereEq("location_id", doc.LocationID).LockForUpdate().First(ctx)
		if err != nil {
			return Result{}, err
		}
		if control.FreezeDocumentID != 0 {
			return Result{}, Conflict("LOCATION_FROZEN", "This location already has a count freeze.")
		}
		control.FreezeDocumentID = id
		control.Generation++
		if err := model.Save(ctx, &control); err != nil {
			return Result{}, err
		}
		doc.Generation = control.Generation
		doc.FrozenAt = ptrTime(date.Now(ctx))
		variants := model.Query[models.Variant]().WhereEq("business_id", businessID)
		switch scope.Mode {
		case "category":
			if scope.CategoryID == 0 {
				return Result{}, Invalid("Select a category.")
			}
			variants = variants.WhereIn("product_id", db.Table("products").Select("id").WhereEq("business_id", businessID).WhereEq("category_id", scope.CategoryID))
		case "variants":
			if len(scope.VariantIDs) == 0 {
				return Result{}, Invalid("Select at least one variant.")
			}
			variants = variants.WhereIn("id", scope.VariantIDs)
		case "abc":
			if scope.ABC != "A" && scope.ABC != "B" && scope.ABC != "C" {
				return Result{}, Invalid("Choose ABC grade A, B or C.")
			}
			variants = variants.WhereEq("abc_grade", scope.ABC)
		}
		items, err := variants.OrderBy("id").Get(ctx)
		if err != nil {
			return Result{}, err
		}
		if len(items) > 10000 {
			return Result{}, Invalid("Split counts larger than 10,000 variants into category or cycle counts.")
		}
		if len(items) == 0 {
			return Result{}, Invalid("No merchandise matches this count scope.")
		}
		if _, err := model.Query[models.StockDocumentLine]().WhereEq("document_id", id).WhereEq("business_id", businessID).Delete(ctx); err != nil {
			return Result{}, err
		}
		for _, variant := range items {
			conversion, err := model.Query[models.UnitConversion]().WhereEq("business_id", businessID).WhereEq("variant_id", variant.ID).WhereEq("factor", 1).OrderBy("id").First(ctx)
			if err != nil {
				return Result{}, err
			}
			balances, err := model.Query[models.StockBalance]().WhereEq("business_id", businessID).WhereEq("location_id", doc.LocationID).WhereEq("variant_id", variant.ID).Where("quantity", ">", 0).OrderBy("id").Get(ctx)
			if err != nil {
				return Result{}, err
			}
			if len(balances) == 0 && variant.Tracking == "none" {
				balances = []models.StockBalance{{VariantID: variant.ID, Bucket: "sellable"}}
			}
			for _, balance := range balances {
				line := models.StockDocumentLine{BusinessID: businessID, DocumentID: id, VariantID: variant.ID, ConversionID: conversion.ID, Factor: numeric.FromInt(1), ExpectedQuantity: balance.Quantity, SourceLineID: balance.ID, LocationID: doc.LocationID, LotID: balance.LotID, SerialID: balance.SerialID, Bucket: balance.Bucket, SKU: variant.SKU, Name: variant.Name}
				if err := model.Create(ctx, &line); err != nil {
					return Result{}, err
				}
			}
		}
		return UpdateState(ctx, actor, &doc, "counting", "count.frozen")
	})
}

func ptrTime(t time.Time) *time.Time { return &t }

func StartCountSession(ctx context.Context, userID, businessID, countID, assignmentID, deviceID int64) (Result, error) {
	initial, err := Document(ctx, businessID, countID, false)
	if err != nil {
		return Result{}, err
	}
	return Change(ctx, userID, businessID, "counts.enter", initial.BranchID, "count.session", "", assignmentID, func(ctx context.Context, actor models.WorkspaceAccess) (Result, error) {
		doc, err := Document(ctx, businessID, countID, true)
		if err != nil {
			return Result{}, err
		}
		assignment, err := model.Query[models.CountAssignment]().WhereEq("business_id", businessID).WhereEq("count_id", countID).WhereEq("id", assignmentID).WhereEq("assignee_id", actor.Membership.ID).LockForUpdate().First(ctx)
		if err != nil {
			return Result{}, auth.DenyAsNotFound()
		}
		if doc.Status != "counting" && doc.Status != "recount_required" {
			return Result{}, Conflict("INVALID_STATE", "This count is not accepting observations.")
		}
		if assignment.Status != "assigned" && assignment.Status != "counting" {
			return Result{}, Conflict("COUNT_ASSIGNMENT_CHANGED", "This coverage assignment is complete or closed.")
		}
		if deviceID != 0 {
			if _, err := model.Query[models.ScannerProfile]().WhereEq("business_id", businessID).WhereEq("id", deviceID).WhereGroup(func(q *model.Builder[models.ScannerProfile]) *model.Builder[models.ScannerProfile] {
				return q.WhereEq("branch_id", 0).OrWhereEq("branch_id", doc.BranchID)
			}).First(ctx); err != nil {
				return Result{}, auth.DenyAsNotFound()
			}
		}
		session, _, err := model.FirstOrCreate[models.CountSession](ctx, db.Values{"business_id": businessID, "assignment_id": assignmentID, "member_id": actor.Membership.ID, "generation": assignment.Revision}, db.Values{"id": NewID(ctx), "status": "active", "last_sequence": 0, "device_id": deviceID})
		if err != nil {
			return Result{}, err
		}
		if session.Status != "active" {
			return Result{}, Conflict("COUNT_ASSIGNMENT_CHANGED", "Open a session for the current assignment revision.")
		}
		assignment.Status = "counting"
		if err := model.Save(ctx, &assignment); err != nil {
			return Result{}, err
		}
		return Result{DocumentID: session.ID, State: "active", Revision: session.LastSequence}, nil
	})
}

type ObservationInput struct {
	ClientEventID   string `json:"client_event_id"`
	CountGeneration int64  `json:"count_generation"`
	Sequence        int64  `json:"sequence"`
	DocumentLineID  int64  `json:"document_line_id,string"`
	ConversionID    int64  `json:"conversion_id,string"`
	Quantity        string `json:"quantity"`
	Mode            string `json:"mode"`
	InputMethod     string `json:"input_method"`
	RawCode         string `json:"raw_code"`
	ReversalOfID    int64  `json:"reversal_of_id,string"`
}
type ObservationResult struct {
	EventID                  int64  `json:"event_id,string"`
	ClientEventID            string `json:"client_event_id"`
	LastAcknowledgedSequence int64  `json:"last_acknowledged_sequence"`
	ZoneTotal                string `json:"zone_total"`
	CountGeneration          int64  `json:"count_generation"`
}

func ObserveCount(ctx context.Context, userID, businessID, countID, sessionID int64, form ObservationInput) (ObservationResult, error) {
	var ack ObservationResult
	initial, err := Document(ctx, businessID, countID, false)
	if err != nil {
		return ack, err
	}
	_, err = Change(ctx, userID, businessID, "counts.enter", initial.BranchID, "count.observe", "", form, func(ctx context.Context, actor models.WorkspaceAccess) (Result, error) {
		doc, err := Document(ctx, businessID, countID, true)
		if err != nil {
			return Result{}, err
		}
		if doc.Kind != "count" || (doc.Status != "counting" && doc.Status != "recount_required") {
			return Result{}, Conflict("INVALID_STATE", "Count observations are closed.")
		}
		if form.CountGeneration != doc.Generation {
			return Result{}, Conflict("STALE_COUNT_GENERATION", "This count was cancelled or restarted. Reload your assignment.")
		}
		if len(form.ClientEventID) < 8 || len(form.ClientEventID) > 80 || len(form.RawCode) > 256 {
			return Result{}, Invalid("Invalid count event identifier or scan length.")
		}
		session, err := model.Query[models.CountSession]().WhereEq("business_id", businessID).WhereEq("id", sessionID).WhereEq("member_id", actor.Membership.ID).LockForUpdate().First(ctx)
		if err != nil {
			return Result{}, auth.DenyAsNotFound()
		}
		assignment, err := model.Query[models.CountAssignment]().WhereEq("business_id", businessID).WhereEq("id", session.AssignmentID).WhereEq("count_id", countID).LockForUpdate().First(ctx)
		if err != nil {
			return Result{}, auth.DenyAsNotFound()
		}
		if assignment.AssigneeID != actor.Membership.ID || session.Generation != assignment.Revision || session.Status != "active" || assignment.Status != "counting" {
			return Result{}, Conflict("COUNT_ASSIGNMENT_CHANGED", "Your assignment or session changed. Resume the current session.")
		}
		control, err := model.Query[models.LocationControl]().WhereEq("business_id", businessID).WhereEq("location_id", doc.LocationID).LockForUpdate().First(ctx)
		if err != nil {
			return Result{}, err
		}
		if control.FreezeDocumentID != countID || control.Generation != doc.Generation {
			return Result{}, Conflict("STALE_COUNT_GENERATION", "The location freeze no longer matches this session.")
		}
		old, err := model.Query[models.CountObservation]().WhereEq("business_id", businessID).WhereEq("session_id", sessionID).WhereEq("client_event_id", form.ClientEventID).First(ctx)
		if err == nil {
			if old.PayloadHash != Hash(form) {
				return Result{}, Conflict("IDEMPOTENCY_CONFLICT", "This count event ID was used for another observation.")
			}
			ack = ObservationResult{old.ID, old.ClientEventID, old.Sequence, old.AcknowledgedTotal.String(), old.Generation}
			return Result{}, nil
		} else if !db.IsNotFound(err) {
			return Result{}, err
		}
		if form.Sequence != session.LastSequence+1 {
			return Result{}, Conflict("SEQUENCE_CONFLICT", "Reconcile the last acknowledged sequence before sending another observation.")
		}
		line, err := model.Query[models.StockDocumentLine]().WhereEq("business_id", businessID).WhereEq("document_id", countID).WhereEq("id", form.DocumentLineID).First(ctx)
		if err != nil {
			return Result{}, Conflict("UNEXPECTED_ITEM", "Ask a supervisor to investigate and add an expected-zero exception line first.")
		}
		conversion, err := model.Query[models.UnitConversion]().WhereEq("business_id", businessID).WhereEq("variant_id", line.VariantID).WhereEq("id", form.ConversionID).WhereEq("status", "active").First(ctx)
		if err != nil {
			return Result{}, Conflict("PACK_MAPPING_CHANGED", "Choose the current unit mapping.")
		}
		if form.Mode != "add" && form.Mode != "absolute" && form.Mode != "correction" && form.Mode != "undo" {
			return Result{}, Invalid("Choose add, absolute, correction or undo explicitly.")
		}
		if form.InputMethod != "manual" && form.InputMethod != "hid" && form.InputMethod != "camera" {
			return Result{}, Invalid("Unknown input method.")
		}
		quantity, err := Q(form.Quantity)
		if err != nil {
			return Result{}, err
		}
		base := quantity.Mul(conversion.Factor).Round(6)
		total, err := zoneTotal(ctx, businessID, countID, assignment.Zone, assignment.Pass, line.ID)
		if err != nil {
			return Result{}, err
		}
		if (form.Mode == "add" || form.Mode == "absolute") && base.Sign() < 0 {
			return Result{}, Invalid("Added and absolute counts cannot be negative.")
		}
		if form.Mode == "absolute" {
			base = base.Sub(total)
		}
		if form.Mode == "undo" {
			original, err := model.Query[models.CountObservation]().WhereEq("business_id", businessID).WhereEq("session_id", sessionID).WhereEq("id", form.ReversalOfID).WhereEq("document_line_id", line.ID).First(ctx)
			if err != nil {
				return Result{}, auth.DenyAsNotFound()
			}
			if original.ReversalOfID != 0 {
				return Result{}, Invalid("Undo the original observation, not an undo event.")
			}
			count, err := model.Query[models.CountObservation]().WhereEq("business_id", businessID).WhereEq("reversal_of_id", original.ID).Count(ctx)
			if err != nil {
				return Result{}, err
			}
			if count > 0 {
				return Result{}, Conflict("ALREADY_REVERSED", "This observation was already undone.")
			}
			base = original.BaseQuantity.Neg()
		} else if form.ReversalOfID != 0 {
			return Result{}, Invalid("Reversal reference requires undo mode.")
		}
		if total.Add(base).Sign() < 0 {
			return Result{}, Invalid("A zone count cannot become negative.")
		}
		variant, err := model.Find[models.Variant](ctx, line.VariantID)
		if err != nil {
			return Result{}, err
		}
		if err := ValidateQuantity(ctx, variant, base); err != nil {
			return Result{}, err
		}
		if line.SerialID != 0 {
			all, err := passTotal(ctx, businessID, countID, assignment.Pass, line.ID)
			if err != nil {
				return Result{}, err
			}
			if all.Add(base).Cmp(numeric.FromInt(1)) > 0 {
				return Result{}, Conflict("DUPLICATE_SERIAL", "This serial has already been counted in this pass or another zone.")
			}
		}
		observation := models.CountObservation{BusinessID: businessID, SessionID: sessionID, DocumentLineID: line.ID, ClientEventID: form.ClientEventID, Sequence: form.Sequence, PayloadHash: Hash(form), VariantID: line.VariantID, LotID: line.LotID, SerialID: line.SerialID, ConversionID: conversion.ID, Quantity: quantity, BaseQuantity: base, Mode: form.Mode, InputMethod: form.InputMethod, RawCode: form.RawCode, ReversalOfID: form.ReversalOfID, Generation: doc.Generation}
		observation.AcknowledgedTotal = total.Add(base)
		if err := model.Create(ctx, &observation); err != nil {
			return Result{}, err
		}
		session.LastSequence = form.Sequence
		if err := model.Save(ctx, &session); err != nil {
			return Result{}, err
		}
		ack = ObservationResult{observation.ID, form.ClientEventID, session.LastSequence, total.Add(base).String(), doc.Generation}
		return Result{}, nil
	})
	return ack, err
}

func observations(ctx context.Context, businessID, countID, lineID int64, pass int, zone string) ([]models.CountObservation, error) {
	q := db.Table("count_observations as o").Join("count_sessions as s", "s.id", "=", "o.session_id").Join("count_assignments as a", "a.id", "=", "s.assignment_id").WhereEq("o.business_id", businessID).WhereEq("s.business_id", businessID).WhereEq("a.business_id", businessID).WhereEq("a.count_id", countID).WhereEq("a.pass", pass).WhereEq("o.document_line_id", lineID).OrderBy("o.id").Select("o.*")
	if zone != "" {
		q = q.WhereEq("a.zone", zone)
	}
	return q.Get[models.CountObservation](ctx)
}
func zoneTotal(ctx context.Context, businessID, countID int64, zone string, pass int, lineID int64) (numeric.Decimal, error) {
	rows, err := observations(ctx, businessID, countID, lineID, pass, zone)
	total := numeric.Decimal{}
	for _, row := range rows {
		total = total.Add(row.BaseQuantity)
	}
	return total, err
}
func passTotal(ctx context.Context, businessID, countID int64, pass int, lineID int64) (numeric.Decimal, error) {
	return zoneTotal(ctx, businessID, countID, "", pass, lineID)
}

func CompleteAssignment(ctx context.Context, userID, businessID, countID, assignmentID, revision int64) (Result, error) {
	initial, err := Document(ctx, businessID, countID, false)
	if err != nil {
		return Result{}, err
	}
	return Change(ctx, userID, businessID, "counts.enter", initial.BranchID, "count.coverage", "", revision, func(ctx context.Context, actor models.WorkspaceAccess) (Result, error) {
		doc, err := Document(ctx, businessID, countID, true)
		if err != nil {
			return Result{}, err
		}
		if doc.Status != "counting" && doc.Status != "recount_required" {
			return Result{}, Conflict("INVALID_STATE", "Count coverage is closed.")
		}
		assignment, err := model.Query[models.CountAssignment]().WhereEq("business_id", businessID).WhereEq("count_id", countID).WhereEq("id", assignmentID).WhereEq("assignee_id", actor.Membership.ID).LockForUpdate().First(ctx)
		if err != nil {
			return Result{}, auth.DenyAsNotFound()
		}
		if assignment.Revision != revision {
			return Result{}, Conflict("COUNT_ASSIGNMENT_CHANGED", "Assignment changed. Reload it before completing.")
		}
		assignment.Status = "complete"
		if err := model.Save(ctx, &assignment); err != nil {
			return Result{}, err
		}
		if _, err := model.Query[models.CountSession]().WhereEq("business_id", businessID).WhereEq("assignment_id", assignmentID).Update(ctx, db.Values{"status": "closed"}); err != nil {
			return Result{}, err
		}
		if err := Audit(ctx, actor, doc.BranchID, "count.coverage_completed", "count_assignment", assignment.ID, "Counter explicitly confirmed zone coverage", map[string]string{"zone": assignment.Zone}); err != nil {
			return Result{}, err
		}
		return Result{DocumentID: assignment.ID, State: "complete", Revision: assignment.Revision}, nil
	})
}

type CountDecisionInput struct {
	LineID   int64  `json:"line_id,string"`
	Zone     string `json:"zone"`
	Pass     int    `json:"pass"`
	Reason   string `json:"reason"`
	UnitCost string `json:"unit_cost"`
}

func DecideCountLine(ctx context.Context, userID, businessID, countID int64, form CountDecisionInput) (Result, error) {
	initial, err := Document(ctx, businessID, countID, false)
	if err != nil {
		return Result{}, err
	}
	return Change(ctx, userID, businessID, "counts.review", initial.BranchID, "count.review", "", form, func(ctx context.Context, actor models.WorkspaceAccess) (Result, error) {
		doc, err := Document(ctx, businessID, countID, true)
		if err != nil {
			return Result{}, err
		}
		if doc.Status != "counting" && doc.Status != "recount_required" {
			return Result{}, Conflict("INVALID_STATE", "Only active count observations can be reviewed.")
		}
		if len(form.Reason) < 3 || len(form.Reason) > 1000 {
			return Result{}, Invalid("Give a review reason.")
		}
		line, err := model.Query[models.StockDocumentLine]().WhereEq("business_id", businessID).WhereEq("document_id", countID).WhereEq("id", form.LineID).First(ctx)
		if err != nil {
			return Result{}, auth.DenyAsNotFound()
		}
		assignment, err := model.Query[models.CountAssignment]().WhereEq("business_id", businessID).WhereEq("count_id", countID).WhereEq("zone", form.Zone).WhereEq("pass", form.Pass).WhereEq("status", "complete").First(ctx)
		if err != nil {
			return Result{}, Conflict("INCOMPLETE_COUNT_COVERAGE", "The selected count pass is not complete.")
		}
		if assignment.AssigneeID == actor.Membership.ID {
			return Result{}, auth.Deny("You cannot review your own zone observations.")
		}
		quantity, err := zoneTotal(ctx, businessID, countID, form.Zone, form.Pass, line.ID)
		if err != nil {
			return Result{}, err
		}
		decision, created, err := model.FirstOrCreate[models.CountDecision](ctx, db.Values{"business_id": businessID, "count_id": countID, "document_line_id": line.ID, "zone": form.Zone}, db.Values{"id": NewID(ctx), "revision": 1, "reviewer_id": actor.Membership.ID, "pass": form.Pass, "quantity": quantity, "reason": form.Reason})
		if err != nil {
			return Result{}, err
		}
		if !created {
			decision.Revision++
		}
		decision.Pass = form.Pass
		decision.Quantity = quantity
		decision.ReviewerID = actor.Membership.ID
		decision.Reason = form.Reason
		if err := model.Save(ctx, &decision); err != nil {
			return Result{}, err
		}
		if form.UnitCost != "" {
			cost, err := Cost(form.UnitCost)
			if err != nil {
				return Result{}, err
			}
			line.UnitCost = cost
			line.CostReviewed = true
			if err := model.Save(ctx, &line); err != nil {
				return Result{}, err
			}
		}
		if err := Audit(ctx, actor, doc.BranchID, "count.line_reviewed", "count_decision", decision.ID, form.Reason, map[string]any{"line_id": Ref(line.ID), "zone": form.Zone, "pass": form.Pass}); err != nil {
			return Result{}, err
		}
		return Result{DocumentID: decision.ID, State: "reviewed", Revision: decision.Revision}, nil
	})
}

type CountSubmission struct {
	Revision        int64    `json:"revision"`
	AcknowledgeZero []string `json:"acknowledge_zero"`
}

func SubmitCount(ctx context.Context, userID, businessID, countID int64, key string, form CountSubmission) (Result, error) {
	if err := RequireKey(key); err != nil {
		return Result{}, err
	}
	initial, err := Document(ctx, businessID, countID, false)
	if err != nil {
		return Result{}, err
	}
	return Change(ctx, userID, businessID, "counts.review", initial.BranchID, "count.submit:"+Ref(countID), key, form, func(ctx context.Context, actor models.WorkspaceAccess) (Result, error) {
		doc, err := Document(ctx, businessID, countID, true)
		if err != nil {
			return Result{}, err
		}
		if err := Revision(doc, form.Revision); err != nil {
			return Result{}, err
		}
		if doc.Status != "counting" && doc.Status != "recount_required" {
			return Result{}, Conflict("INVALID_STATE", "Count is not ready for submission.")
		}
		assignments, err := model.Query[models.CountAssignment]().WhereEq("business_id", businessID).WhereEq("count_id", countID).OrderBy("zone").OrderBy("pass").Get(ctx)
		if err != nil {
			return Result{}, err
		}
		zones := []string{}
		for _, a := range assignments {
			if a.Status != "complete" {
				return Result{}, Conflict("INCOMPLETE_COUNT_COVERAGE", "Every assigned zone/pass must be explicitly completed.")
			}
			if a.Pass == 1 {
				zones = append(zones, a.Zone)
			}
		}
		if len(zones) == 0 {
			return Result{}, Conflict("INCOMPLETE_COUNT_COVERAGE", "There are no completed coverage zones.")
		}
		zero := map[string]bool{}
		for _, id := range form.AcknowledgeZero {
			zero[id] = true
		}
		lines, err := Lines(ctx, businessID, countID)
		if err != nil {
			return Result{}, err
		}
		scope, err := countScope(doc)
		if err != nil {
			return Result{}, err
		}
		threshold, _ := Q(scope.RecountThreshold)
		needsRecount := false
		for i := range lines {
			line := &lines[i]
			first, err := passTotal(ctx, businessID, countID, 1, line.ID)
			if err != nil {
				return Result{}, err
			}
			events, err := observations(ctx, businessID, countID, line.ID, 1, "")
			if err != nil {
				return Result{}, err
			}
			if len(events) == 0 && !zero[Ref(line.ID)] {
				return Result{}, Conflict("INCOMPLETE_COUNT_COVERAGE", "Explicitly acknowledge untouched snapshot lines as zero or request a recount.")
			}
			variance := first.Sub(line.ExpectedQuantity).Abs()
			percent := numeric.Decimal{}
			if line.ExpectedQuantity.Sign() > 0 {
				percent = variance.Mul(numeric.FromInt(100)).Div(line.ExpectedQuantity, 6)
			} else if variance.Sign() > 0 {
				percent = numeric.FromInt(100)
			}
			recount := variance.Sign() > 0 && percent.Cmp(threshold) > 0
			accepted := numeric.Decimal{}
			for _, zone := range zones {
				decision, err := model.Query[models.CountDecision]().WhereEq("business_id", businessID).WhereEq("count_id", countID).WhereEq("document_line_id", line.ID).WhereEq("zone", zone).First(ctx)
				if err != nil && !db.IsNotFound(err) {
					return Result{}, err
				}
				if err == nil {
					if recount && decision.Pass < 2 {
						needsRecount = true
					}
					accepted = accepted.Add(decision.Quantity)
				} else {
					if recount {
						needsRecount = true
					}
					q, err := zoneTotal(ctx, businessID, countID, zone, 1, line.ID)
					if err != nil {
						return Result{}, err
					}
					accepted = accepted.Add(q)
				}
			}
			line.CountedQuantity = accepted
			line.Quantity = accepted.Sub(line.ExpectedQuantity)
			if err := model.Save(ctx, line); err != nil {
				return Result{}, err
			}
		}
		if needsRecount {
			return UpdateState(ctx, actor, &doc, "recount_required", "count.recount_required")
		}
		doc.CommercialRevision++
		doc.ApprovalID = 0
		doc.ApprovalHash = ""
		return UpdateState(ctx, actor, &doc, "submitted", "count.submitted")
	})
}

func ReconcileCount(ctx context.Context, userID, businessID, id, revision int64, key string) (Result, error) {
	if err := RequireKey(key); err != nil {
		return Result{}, err
	}
	initial, err := Document(ctx, businessID, id, false)
	if err != nil {
		return Result{}, err
	}
	return Change(ctx, userID, businessID, "counts.reconcile", initial.BranchID, "count.reconcile:"+Ref(id), key, revision, func(ctx context.Context, actor models.WorkspaceAccess) (Result, error) {
		doc, err := Document(ctx, businessID, id, true)
		if err != nil {
			return Result{}, err
		}
		if err := Revision(doc, revision); err != nil {
			return Result{}, err
		}
		if doc.Kind != "count" || doc.Status != "pending_approval" {
			return Result{}, Conflict("INVALID_STATE", "Submit and independently approve this count first.")
		}
		if actor.Membership.ID == doc.CreatedBy {
			return Result{}, auth.Deny("The count creator cannot reconcile their own count.")
		}
		counted, err := models.HasCounted(ctx, businessID, id, actor.Membership.ID)
		if err != nil {
			return Result{}, err
		}
		if counted {
			return Result{}, auth.Deny("A counter cannot reconcile their own stocktake.")
		}
		if err := Approved(ctx, doc, "counts.reconcile"); err != nil {
			return Result{}, err
		}
		lines, err := Lines(ctx, businessID, id)
		if err != nil {
			return Result{}, err
		}
		keys := []ValuationKey{}
		for _, line := range lines {
			keys = append(keys, ValuationKey{doc.BranchID, line.VariantID})
		}
		ledger, err := Prepare(ctx, actor, doc, []int64{doc.LocationID}, keys)
		if err != nil {
			return Result{}, err
		}
		control, err := model.Query[models.LocationControl]().WhereEq("business_id", businessID).WhereEq("location_id", doc.LocationID).LockForUpdate().First(ctx)
		if err != nil {
			return Result{}, err
		}
		if control.FreezeDocumentID != id || control.Generation != doc.Generation {
			return Result{}, Conflict("STALE_COUNT_GENERATION", "The count freeze changed.")
		}
		if _, err := ledger.Start(ctx, "reconcile"); err != nil {
			return Result{}, err
		}
		for _, line := range lines {
			balance, err := ledger.Balance(ctx, line.VariantID, doc.BranchID, doc.LocationID, 0, line.LotID, line.SerialID, line.Bucket)
			if err != nil {
				return Result{}, err
			}
			if !balance.Quantity.Equal(line.ExpectedQuantity) {
				return Result{}, Conflict("SNAPSHOT_CHANGED", "Stock no longer matches the frozen snapshot.")
			}
			delta := line.CountedQuantity.Sub(balance.Quantity)
			if delta.IsZero() {
				continue
			}
			unitCost := ledger.Average(doc.BranchID, line.VariantID)
			if delta.Sign() > 0 && line.ExpectedQuantity.IsZero() {
				decisions, err := model.Query[models.CountDecision]().WhereEq("business_id", businessID).WhereEq("count_id", id).WhereEq("document_line_id", line.ID).Count(ctx)
				if err != nil {
					return Result{}, err
				}
				if decisions == 0 || !line.CostReviewed {
					return Result{}, Conflict("FOUND_COST_REQUIRED", "Found stock needs an explicit reviewed cost.")
				}
				unitCost = line.UnitCost
			}
			if line.SerialID != 0 && delta.Sign() > 0 {
				other, err := model.Query[models.StockBalance]().WhereEq("business_id", businessID).WhereEq("serial_id", line.SerialID).Where("quantity", ">", 0).Where("id", "!=", balance.ID).Count(ctx)
				if err != nil {
					return Result{}, err
				}
				if other > 0 {
					return Result{}, Conflict("DUPLICATE_SERIAL", "This serial has custody elsewhere.")
				}
			}
			value := delta.Mul(unitCost).Round(8)
			if delta.Sign() < 0 {
				value = ledger.IssueValue(doc.BranchID, line.VariantID, delta.Abs()).Neg()
			}
			if err := ledger.Move(ctx, &balance, delta, value, 0); err != nil {
				return Result{}, err
			}
			status := "on_hand"
			if line.CountedQuantity.IsZero() {
				status = "missing"
			}
			if err := SetCustody(ctx, businessID, line.SerialID, doc.LocationID, 0, line.Bucket, status); err != nil {
				return Result{}, err
			}
		}
		control.FreezeDocumentID = 0
		if err := model.Save(ctx, &control); err != nil {
			return Result{}, err
		}
		return ledger.Finish(ctx, "count.reconciled")
	})
}

func CancelCount(ctx context.Context, userID, businessID, id, revision int64, key, reason string) (Result, error) {
	initial, err := Document(ctx, businessID, id, false)
	if err != nil {
		return Result{}, err
	}
	if err := RequireKey(key); err != nil {
		return Result{}, err
	}
	return Change(ctx, userID, businessID, "counts.cancel", initial.BranchID, "count.cancel:"+Ref(id), key, struct {
		Revision int64
		Reason   string
	}{revision, reason}, func(ctx context.Context, actor models.WorkspaceAccess) (Result, error) {
		doc, err := Document(ctx, businessID, id, true)
		if err != nil {
			return Result{}, err
		}
		if err := Revision(doc, revision); err != nil {
			return Result{}, err
		}
		if doc.Kind != "count" || doc.Status == "posted" || doc.Status == "cancelled" {
			return Result{}, Conflict("INVALID_STATE", "This count cannot be cancelled.")
		}
		if len(reason) < 3 || len(reason) > 1000 {
			return Result{}, Invalid("Give a cancellation reason.")
		}
		controls, err := model.Query[models.LocationControl]().WhereEq("business_id", businessID).WhereEq("location_id", doc.LocationID).LockForUpdate().Get(ctx)
		if err != nil {
			return Result{}, err
		}
		for _, control := range controls {
			if control.FreezeDocumentID == id {
				control.FreezeDocumentID = 0
				control.Generation++
				if err := model.Save(ctx, &control); err != nil {
					return Result{}, err
				}
			}
		}
		doc.Generation++
		doc.Reason = reason
		if _, err := model.Query[models.CountSession]().WhereEq("business_id", businessID).WhereIn("assignment_id", db.Table("count_assignments").Select("id").WhereEq("business_id", businessID).WhereEq("count_id", id)).Update(ctx, db.Values{"status": "closed"}); err != nil {
			return Result{}, err
		}
		return UpdateState(ctx, actor, &doc, "cancelled", "count.cancelled")
	})
}

func sortedIDs(ids []int64) []int64 {
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}
