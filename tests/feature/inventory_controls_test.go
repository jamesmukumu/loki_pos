package feature_test

import (
	"app/catalogue"
	"app/database/factories"
	"app/models"
	"app/stock"
	"app/tests"
	"bytes"
	"encoding/json"
	"fmt"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"testing"
)

func TestInventoryCountFreezeBlindnessAcknowledgementAndReconciliation(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner := client.Create(factories.User)
	business := activateBusiness(t, ctx, owner)
	reviewer := client.Create(factories.User)
	addMember(t, ctx, business, reviewer, "administrator", 0)
	counter := client.Create(factories.User)
	member := addMember(t, ctx, business, counter, "stock-clerk", 0)
	location := stockLocation(t, ctx, business.ID)
	variant, unit := stockProduct(t, ctx, owner, business, "COUNT-A", "none")
	opening, err := stock.SaveDocument(ctx, owner.ID, business.ID, 0, stock.DocumentInput{Kind: "opening", BranchID: location.BranchID, LocationID: location.ID, Reason: "Initial count test stock", Lines: []stock.LineInput{{VariantID: variant.ID, Quantity: "10", UnitCost: "5"}}})
	if err != nil {
		t.Fatal(err)
	}
	doc := approveStock(t, ctx, owner, reviewer, business, opening.DocumentID)
	if _, err := stock.PostDocument(ctx, owner.ID, business.ID, doc.ID, doc.Revision, "count-opening-post"); err != nil {
		t.Fatal(err)
	}
	count, err := stock.SaveDocument(ctx, owner.ID, business.ID, 0, stock.DocumentInput{Kind: "count", BranchID: location.BranchID, LocationID: location.ID, Reason: "Independent annual count", Blind: true, Scope: `{"mode":"full","recount_threshold_percent":"100"}`})
	if err != nil {
		t.Fatal(err)
	}
	assignment, err := stock.AssignCount(ctx, owner.ID, business.ID, count.DocumentID, stock.AssignmentInput{Zone: "Entire store", Pass: 1, AssigneeID: member.ID})
	if err != nil {
		t.Fatal(err)
	}
	frozen, err := stock.FreezeCount(ctx, owner.ID, business.ID, count.DocumentID, count.Revision, "count-freeze-test")
	if err != nil {
		t.Fatal(err)
	}
	adjustment, err := stock.SaveDocument(ctx, owner.ID, business.ID, 0, stock.DocumentInput{Kind: "adjustment", BranchID: location.BranchID, LocationID: location.ID, Reason: "Must not bypass location freeze", Lines: []stock.LineInput{{VariantID: variant.ID, Quantity: "1", UnitCost: "5"}}})
	if err != nil {
		t.Fatal(err)
	}
	blocked := approveStock(t, ctx, owner, reviewer, business, adjustment.DocumentID)
	if _, err := stock.PostDocument(ctx, owner.ID, business.ID, blocked.ID, blocked.Revision, "frozen-adjustment"); err == nil {
		t.Fatal("stock changed during count freeze")
	}
	session, err := stock.StartCountSession(ctx, counter.ID, business.ID, count.DocumentID, assignment.DocumentID, 0)
	if err != nil {
		t.Fatal(err)
	}
	lines, err := stock.Lines(ctx, business.ID, count.DocumentID)
	if err != nil || len(lines) != 1 {
		t.Fatalf("snapshot %v %v", lines, err)
	}
	actor, err := models.LoadWorkspaceAccess(ctx, counter.ID, business.ID)
	if err != nil {
		t.Fatal(err)
	}
	detail, err := stock.DocumentDetails(ctx, actor, count.DocumentID)
	if err != nil {
		t.Fatal(err)
	}
	payload, _ := json.Marshal(detail)
	if bytes.Contains(payload, []byte("expected_quantity")) || bytes.Contains(payload, []byte("unit_cost")) || bytes.Contains(payload, []byte("counted_quantity")) {
		t.Fatal("blind count leaked stock or costs")
	}
	frozenDoc, _ := stock.Document(ctx, business.ID, count.DocumentID, false)
	event := stock.ObservationInput{ClientEventID: "scan-event-001", CountGeneration: frozenDoc.Generation, Sequence: 1, DocumentLineID: lines[0].ID, ConversionID: unit.ID, Quantity: "4", Mode: "add", InputMethod: "hid"}
	first, err := stock.ObserveCount(ctx, counter.ID, business.ID, count.DocumentID, session.DocumentID, event)
	if err != nil {
		t.Fatal(err)
	}
	event2 := event
	event2.ClientEventID = "scan-event-002"
	event2.Sequence = 2
	event2.Quantity = "5"
	if _, err := stock.ObserveCount(ctx, counter.ID, business.ID, count.DocumentID, session.DocumentID, event2); err != nil {
		t.Fatal(err)
	}
	replay, err := stock.ObserveCount(ctx, counter.ID, business.ID, count.DocumentID, session.DocumentID, event)
	if err != nil || replay != first {
		t.Fatalf("count replay changed acknowledgement: %+v %+v %v", first, replay, err)
	}
	changed := event
	changed.Quantity = "8"
	if _, err := stock.ObserveCount(ctx, counter.ID, business.ID, count.DocumentID, session.DocumentID, changed); err == nil {
		t.Fatal("count accepted changed event payload")
	}
	currentAssignment, _ := model.Find[models.CountAssignment](ctx, assignment.DocumentID)
	if _, err := stock.CompleteAssignment(ctx, counter.ID, business.ID, count.DocumentID, currentAssignment.ID, currentAssignment.Revision); err != nil {
		t.Fatal(err)
	}
	if _, err := stock.DecideCountLine(ctx, owner.ID, business.ID, count.DocumentID, stock.CountDecisionInput{LineID: lines[0].ID, Zone: "Entire store", Pass: 1, Reason: "Checked independent counter"}); err != nil {
		t.Fatal(err)
	}
	if _, err := stock.SubmitCount(ctx, owner.ID, business.ID, count.DocumentID, "count-submit-test", stock.CountSubmission{Revision: frozen.Revision}); err != nil {
		t.Fatal(err)
	}
	approved := approveStock(t, ctx, owner, reviewer, business, count.DocumentID)
	if _, err := stock.ReconcileCount(ctx, owner.ID, business.ID, count.DocumentID, approved.Revision, "owner-count-post"); err == nil {
		t.Fatal("count creator reconciled own count")
	}
	if _, err := stock.ReconcileCount(ctx, reviewer.ID, business.ID, count.DocumentID, approved.Revision, "reviewer-count-post"); err != nil {
		t.Fatal(err)
	}
	balance, err := model.Query[models.StockBalance]().WhereEq("business_id", business.ID).WhereEq("variant_id", variant.ID).WhereEq("bucket", "sellable").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	assertDecimal(t, balance.Quantity, "9")
	assertDecimal(t, balance.Value, "45")
	control, _ := model.Query[models.LocationControl]().WhereEq("location_id", location.ID).First(ctx)
	if control.FreezeDocumentID != 0 {
		t.Fatal("count did not release freeze")
	}
	reconciliation, err := stock.Reconcile(ctx, business.ID)
	if err != nil || len(reconciliation.Mismatches) > 0 {
		t.Fatalf("ledger reconciliation: %+v %v", reconciliation, err)
	}
}

func TestInventoryHTTPPermissionsAndCSVImport(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner := client.Create(factories.User)
	business := activateBusiness(t, ctx, owner)
	base := fmt.Sprintf("/businesses/%d/inventory", business.ID)
	client.ActingAs(&owner).PostJSON(base+"/catalogue/products", map[string]any{"name": "HTTP product", "variants": []map[string]any{{"sku": "HTTP-01", "base_unit": "each"}}}).AssertOK().AssertJSONPath("state", "active")
	client.ActingAs(&owner).PostJSON(base+"/catalogue/products", map[string]any{"name": ""}).AssertStatus(422)
	viewer := client.Create(factories.User)
	addMember(t, ctx, business, viewer, "cashier", 0)
	client.ActingAs(&viewer).PostJSON(base+"/catalogue/products", map[string]any{"name": "Unauthorized"}).AssertForbidden()
	outsider := client.Create(factories.User)
	activateBusiness(t, ctx, outsider)
	client.ActingAs(&outsider).PostJSON(base+"/catalogue/products", map[string]any{"name": "Cross tenant"}).AssertNotFound()
	client.ActingAs(&owner).Get("/admin/inventory/products").AssertOK().AssertInertia("Admin/InventoryWorkspace")
	preview, err := catalogue.PreviewImport(ctx, owner.ID, business.ID, []byte("name,sku,base_unit,barcode,format\nGood CSV,CSV-01,each,012345678905,UPCA\nDuplicate CSV,CSV-01,each,,\n"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := catalogue.ConfirmImport(ctx, owner.ID, business.ID, preview.DocumentID, preview.Revision, "confirm-csv-test"); err != nil {
		t.Fatal(err)
	}
	if err := catalogue.ProcessImport(ctx, business.ID, preview.DocumentID); err != nil {
		t.Fatal(err)
	}
	if err := catalogue.ProcessImport(ctx, business.ID, preview.DocumentID); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("catalogue_imports", db.Values{"id": preview.DocumentID, "status": "partial", "posted": 1, "rejected": 1})
	count, err := model.Query[models.Variant]().WhereEq("business_id", business.ID).WhereEq("sku", "CSV-01").Count(ctx)
	if err != nil || count != 1 {
		t.Fatalf("import duplicated variant %d %v", count, err)
	}
}

func TestInventoryLabelGeometryAndPrivateJob(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	ctx := client.Context()
	owner := client.Create(factories.User)
	business := activateBusiness(t, ctx, owner)
	location := stockLocation(t, ctx, business.ID)
	variant, _ := stockProduct(t, ctx, owner, business, "LABEL-A", "none")
	template, err := model.Query[models.LabelTemplate]().WhereEq("business_id", business.ID).WhereEq("width_mm", 50).WhereEq("sheet", false).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	barcode, err := model.Query[models.Barcode]().WhereEq("variant_id", variant.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	job, err := catalogue.CreateLabelJob(ctx, owner.ID, business.ID, "labels-geometry-test", catalogue.LabelJobInput{BranchID: location.BranchID, TemplateID: template.ID, Lines: []catalogue.LabelLineInput{{BarcodeID: barcode.ID, Quantity: 2}}})
	if err != nil {
		t.Fatal(err)
	}
	if err := catalogue.ProcessLabelJob(ctx, business.ID, job.DocumentID); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&owner).Get(fmt.Sprintf("/businesses/%d/inventory/assets/label-jobs/%d", business.ID, job.DocumentID)).AssertOK()
	unauthorized := client.Create(factories.User)
	activateBusiness(t, ctx, unauthorized)
	client.ActingAs(&unauthorized).Get(fmt.Sprintf("/businesses/%d/inventory/assets/label-jobs/%d", business.ID, job.DocumentID)).AssertNotFound()
	_, err = catalogue.RenderLabels(catalogue.LabelSnapshot{Template: models.LabelTemplate{WidthMM: numeric.FromInt(30), HeightMM: numeric.FromInt(25), MarginMM: numeric.FromInt(2), DPI: 203}, Lines: []catalogue.LabelSnapshotLine{{Name: "Long item", SKU: "A", Value: "LPB-1234567890123456789", Format: "CODE128", Quantity: 1}}}, true)
	if err == nil {
		t.Fatal("dense barcode was silently squeezed")
	}
}
