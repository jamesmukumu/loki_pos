package feature_test

import (
	"context"
	"fmt"
	"testing"

	"app/access"
	"app/catalogue"
	"app/database/factories"
	"app/models"
	"app/stock"
	"app/tests"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

func stockProduct(t *testing.T, ctx context.Context, owner models.User, business models.Business, sku, tracking string) (models.Variant, models.UnitConversion) {
	t.Helper()
	_, err := catalogue.SaveProduct(ctx, owner.ID, business.ID, 0, catalogue.ProductInput{Name: "Product " + sku, Variants: []catalogue.VariantInput{{Name: "Default", SKU: sku, BaseUnit: "each", Tracking: tracking}}})
	if err != nil {
		t.Fatal(err)
	}
	variant, err := model.Query[models.Variant]().WhereEq("business_id", business.ID).WhereEq("sku", sku).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	unit, err := model.Query[models.UnitConversion]().WhereEq("business_id", business.ID).WhereEq("variant_id", variant.ID).WhereEq("factor", 1).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return variant, unit
}
func approveStock(t *testing.T, ctx context.Context, creator, reviewer models.User, business models.Business, id int64) models.StockDocument {
	t.Helper()
	doc, err := stock.Document(ctx, business.ID, id, false)
	if err != nil {
		t.Fatal(err)
	}
	_, err = stock.Submit(ctx, creator.ID, business.ID, id, doc.Revision, "submit-"+stock.Ref(id))
	if err != nil {
		t.Fatal(err)
	}
	doc, err = stock.Document(ctx, business.ID, id, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := access.DecideApproval(ctx, reviewer.ID, business.ID, doc.ApprovalID, access.DecisionInput{Status: "approved", Reason: "Reviewed independently"}); err != nil {
		t.Fatal(err)
	}
	return doc
}
func stockLocation(t *testing.T, ctx context.Context, businessID int64) models.Location {
	t.Helper()
	location, err := model.Query[models.Location]().WhereEq("business_id", businessID).OrderBy("id").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return location
}
func assertDecimal(t *testing.T, got numeric.Decimal, want string) {
	t.Helper()
	if !got.Equal(numeric.MustParse(want)) {
		t.Fatalf("decimal=%s, want %s", got.String(), want)
	}
}

func TestInventoryOpeningReceiptAndPartialTransferValuation(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner := client.Create(factories.User)
	business := activateBusiness(t, ctx, owner)
	reviewer := client.Create(factories.User)
	addMember(t, ctx, business, reviewer, "administrator", 0)
	location := stockLocation(t, ctx, business.ID)
	variant, unit := stockProduct(t, ctx, owner, business, "TEST-001", "none")
	opening, err := stock.SaveDocument(ctx, owner.ID, business.ID, 0, stock.DocumentInput{Kind: "opening", BranchID: location.BranchID, LocationID: location.ID, Reason: "Approved starting stock", Lines: []stock.LineInput{{VariantID: variant.ID, ConversionID: unit.ID, Quantity: "10", UnitCost: "100"}}})
	if err != nil {
		t.Fatal(err)
	}
	doc := approveStock(t, ctx, owner, reviewer, business, opening.DocumentID)
	posted, err := stock.PostDocument(ctx, owner.ID, business.ID, doc.ID, doc.Revision, "opening-post-001")
	if err != nil {
		t.Fatal(err)
	}
	again, err := stock.PostDocument(ctx, owner.ID, business.ID, doc.ID, doc.Revision, "opening-post-001")
	if err != nil || again.JournalID != posted.JournalID {
		t.Fatalf("idempotent opening: %+v %v", again, err)
	}
	supplier, err := catalogue.SaveSupplier(ctx, owner.ID, business.ID, 0, catalogue.SupplierInput{Name: "Supplier", Code: "SUP1"})
	if err != nil {
		t.Fatal(err)
	}
	po, err := stock.SaveDocument(ctx, owner.ID, business.ID, 0, stock.DocumentInput{Kind: "purchase_order", BranchID: location.BranchID, SupplierID: supplier.DocumentID, Reason: "Restock purchase order", Lines: []stock.LineInput{{VariantID: variant.ID, ConversionID: unit.ID, Quantity: "5", UnitCost: "130"}}})
	if err != nil {
		t.Fatal(err)
	}
	order := approveStock(t, ctx, owner, reviewer, business, po.DocumentID)
	if _, err := stock.IssueOrder(ctx, owner.ID, business.ID, order.ID, order.Revision, "issue-order-001"); err != nil {
		t.Fatal(err)
	}
	orderLines, err := stock.Lines(ctx, business.ID, order.ID)
	if err != nil {
		t.Fatal(err)
	}
	receipt, err := stock.SaveDocument(ctx, owner.ID, business.ID, 0, stock.DocumentInput{Kind: "goods_receipt", BranchID: location.BranchID, LocationID: location.ID, ParentID: order.ID, Reason: "Delivery received", Lines: []stock.LineInput{{VariantID: variant.ID, SourceLineID: orderLines[0].ID, Quantity: "5", Accepted: "5"}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := stock.PostDocument(ctx, owner.ID, business.ID, receipt.DocumentID, receipt.Revision, "receipt-post-001"); err != nil {
		t.Fatal(err)
	}
	value, err := model.Query[models.BranchValuation]().WhereEq("business_id", business.ID).WhereEq("variant_id", variant.ID).WhereEq("branch_id", location.BranchID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	assertDecimal(t, value.Quantity, "15")
	assertDecimal(t, value.Value, "1650")
	if err := access.SaveBranch(ctx, owner.ID, business.ID, 0, access.BranchInput{Name: "Second", Code: "SECOND", Timezone: "Africa/Nairobi", Status: "active"}); err != nil {
		t.Fatal(err)
	}
	branch, err := model.Query[models.Branch]().WhereEq("business_id", business.ID).WhereEq("code", "SECOND").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := access.SaveLocation(ctx, owner.ID, business.ID, 0, access.LocationInput{Name: "Second stockroom", Code: "MAIN", BranchID: branch.ID, Kind: "store", Status: "active"}); err != nil {
		t.Fatal(err)
	}
	destination, err := model.Query[models.Location]().WhereEq("business_id", business.ID).WhereEq("branch_id", branch.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	transfer, err := stock.SaveDocument(ctx, owner.ID, business.ID, 0, stock.DocumentInput{Kind: "transfer", BranchID: location.BranchID, LocationID: location.ID, DestinationBranchID: branch.ID, DestinationLocationID: destination.ID, Reason: "Balance branch stock", Lines: []stock.LineInput{{VariantID: variant.ID, ConversionID: unit.ID, Quantity: "4"}}})
	if err != nil {
		t.Fatal(err)
	}
	movement := approveStock(t, ctx, owner, reviewer, business, transfer.DocumentID)
	if _, err := stock.AllocateTransfer(ctx, owner.ID, business.ID, movement.ID, movement.Revision, "allocate-transfer-001"); err != nil {
		t.Fatal(err)
	}
	movement, _ = stock.Document(ctx, business.ID, movement.ID, false)
	if _, err := stock.DispatchTransfer(ctx, owner.ID, business.ID, movement.ID, "dispatch-transfer-001", stock.DispatchInput{Revision: movement.Revision}); err != nil {
		t.Fatal(err)
	}
	movement, _ = stock.Document(ctx, business.ID, movement.ID, false)
	allocation, err := model.Query[models.StockAllocation]().WhereEq("business_id", business.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	assertDecimal(t, allocation.Value, "440")
	if _, err := stock.ReceiveTransfer(ctx, owner.ID, business.ID, movement.ID, "receive-transfer-001", stock.TransferReceiptInput{Revision: movement.Revision, Lines: []stock.TransferReceiptLine{{AllocationID: allocation.ID, Accepted: "3"}}}); err != nil {
		t.Fatal(err)
	}
	values, err := model.Query[models.BranchValuation]().WhereEq("business_id", business.ID).WhereEq("variant_id", variant.ID).OrderBy("branch_id").Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	assertDecimal(t, values[0].Quantity, "12")
	assertDecimal(t, values[0].Value, "1320")
	assertDecimal(t, values[1].Quantity, "3")
	assertDecimal(t, values[1].Value, "330")
	transit, err := model.Query[models.StockBalance]().WhereEq("business_id", business.ID).WhereEq("transit_id", movement.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	assertDecimal(t, transit.Quantity, "1")
	assertDecimal(t, transit.Value, "110")
	loss, err := stock.SaveDocument(ctx, owner.ID, business.ID, 0, stock.DocumentInput{Kind: "transfer_loss", BranchID: location.BranchID, ParentID: movement.ID, Reason: "Investigated transit shortage", Lines: []stock.LineInput{{VariantID: variant.ID, SourceLineID: allocation.ID, Quantity: "1"}}})
	if err != nil {
		t.Fatal(err)
	}
	lossDoc := approveStock(t, ctx, owner, reviewer, business, loss.DocumentID)
	if _, err := stock.ResolveTransferLoss(ctx, owner.ID, business.ID, lossDoc.ID, lossDoc.Revision, "resolve-loss-001"); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("stock_journals", 5)
}

func TestInventoryCatalogueIdentityAndScope(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner := client.Create(factories.User)
	business := activateBusiness(t, ctx, owner)
	variant, unit := stockProduct(t, ctx, owner, business, "OLD-SKU", "none")
	actor, err := models.LoadWorkspaceAccess(ctx, owner.ID, business.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := catalogue.SaveVariant(ctx, owner.ID, business.ID, variant.ProductID, variant.ID, variant.Revision, catalogue.VariantInput{Name: "Default", SKU: "NEW-SKU", Status: "active"}); err != nil {
		t.Fatal(err)
	}
	result, err := catalogue.Resolve(ctx, actor, catalogue.ScanInput{RawCode: "old-sku", Context: "lookup"})
	if err != nil || result.VariantID != variant.ID {
		t.Fatalf("alias: %+v %v", result, err)
	}
	if _, err := catalogue.SaveProduct(ctx, owner.ID, business.ID, 0, catalogue.ProductInput{Name: "Duplicate", Variants: []catalogue.VariantInput{{SKU: "OLD-SKU", BaseUnit: "each"}}}); err == nil {
		t.Fatal("old SKU was reused")
	}
	if _, err := catalogue.AssignBarcode(ctx, owner.ID, business.ID, variant.ID, catalogue.BarcodeInput{Value: "012345678905", Format: "UPCA", ConversionID: unit.ID}); err != nil {
		t.Fatal(err)
	}
	result, err = catalogue.Resolve(ctx, actor, catalogue.ScanInput{RawCode: "0012345678905", Context: "lookup"})
	if err != nil || result.VariantID != variant.ID {
		t.Fatalf("GTIN normalization: %+v %v", result, err)
	}
	other := client.Create(factories.User)
	otherBusiness := activateBusiness(t, ctx, other)
	outsider, err := models.LoadWorkspaceAccess(ctx, other.ID, otherBusiness.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := catalogue.Resolve(ctx, outsider, catalogue.ScanInput{RawCode: "NEW-SKU", Context: "lookup"}); err == nil {
		t.Fatal("cross-tenant SKU resolved")
	}
	if _, err := catalogue.Resolve(ctx, actor, catalogue.ScanInput{RawCode: "https://example.test/scan", Context: "lookup"}); err == nil {
		t.Fatal("arbitrary URL resolved")
	}
	_ = fmt.Sprint(unit.ID)
}
