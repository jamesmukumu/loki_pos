package feature_test

import (
	"app/catalogue"
	"app/credit"
	"app/database/factories"
	"app/models"
	"app/operations"
	"app/reports"
	"app/sales"
	"app/stock"
	"app/supplierfinance"
	"app/tests"
	"context"
	"fmt"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"testing"
	"time"
)

type commercialFixture struct {
	client     *laraveltest.Client
	ctx        context.Context
	owner      models.User
	business   models.Business
	location   models.Location
	variant    models.Variant
	unit       models.UnitConversion
	customerID int64
}

func commercialSetup(t *testing.T) commercialFixture {
	t.Helper()
	client := tests.New(t, laraveltest.FakeDisk("local"))
	ctx := client.Context()
	owner := client.Create(factories.User)
	business := activateBusiness(t, ctx, owner)
	reviewer := client.Create(factories.User)
	addMember(t, ctx, business, reviewer, "administrator", 0)
	location := stockLocation(t, ctx, business.ID)
	variant, unit := stockProduct(t, ctx, owner, business, "COMMERCIAL-001", "none")
	opening, err := stock.SaveDocument(ctx, owner.ID, business.ID, 0, stock.DocumentInput{Kind: "opening", BranchID: location.BranchID, LocationID: location.ID, Reason: "Initial commercial stock", Lines: []stock.LineInput{{VariantID: variant.ID, ConversionID: unit.ID, Quantity: "10", UnitCost: "100"}}})
	if err != nil {
		t.Fatal(err)
	}
	doc := approveStock(t, ctx, owner, reviewer, business, opening.DocumentID)
	if _, err := stock.PostDocument(ctx, owner.ID, business.ID, doc.ID, doc.Revision, "commercial-opening"); err != nil {
		t.Fatal(err)
	}
	customer, err := credit.SaveCustomer(ctx, owner.ID, business.ID, 0, credit.CustomerInput{BranchID: location.BranchID, Name: "Commercial customer", Status: "active", LimitMinor: 50000, TermsDays: 30})
	if err != nil {
		t.Fatal(err)
	}
	return commercialFixture{client, ctx, owner, business, location, variant, unit, customer.DocumentID}
}
func (f commercialFixture) sale(t *testing.T, key string, quantity string, deferred int64) stock.Result {
	t.Helper()
	result, err := sales.Create(f.ctx, f.owner.ID, f.business.ID, key, sales.Input{BranchID: f.location.BranchID, LocationID: f.location.ID, CustomerID: f.customerID, CreditMinor: deferred, Lines: []sales.LineInput{{VariantID: f.variant.ID, ConversionID: f.unit.ID, Quantity: quantity, UnitPriceMinor: 10000}}})
	if err != nil {
		t.Fatal(err)
	}
	return result
}
func TestCommercialPartialFulfillmentPaymentReturnAndReconciliation(t *testing.T) {
	f := commercialSetup(t)
	created := f.sale(t, "sale-main-test", "2", 15000)
	reserved, err := sales.Reserve(f.ctx, f.owner.ID, f.business.ID, created.DocumentID, "reserve-main-test", sales.Command{Revision: created.Revision})
	if err != nil {
		t.Fatal(err)
	}
	lines, err := sales.Lines(f.ctx, f.business.ID, created.DocumentID)
	if err != nil {
		t.Fatal(err)
	}
	first, err := sales.Fulfill(f.ctx, f.owner.ID, f.business.ID, created.DocumentID, "fulfill-first-test", sales.FulfillInput{Revision: reserved.Revision, Lines: []sales.FulfillLine{{LineID: lines[0].ID, Quantity: "1"}}})
	if err != nil {
		t.Fatal(err)
	}
	retry, err := sales.Fulfill(f.ctx, f.owner.ID, f.business.ID, created.DocumentID, "fulfill-first-test", sales.FulfillInput{Revision: reserved.Revision, Lines: []sales.FulfillLine{{LineID: lines[0].ID, Quantity: "1"}}})
	if err != nil || retry.JournalID != first.JournalID {
		t.Fatalf("fulfillment retry duplicated: %+v %v", retry, err)
	}
	final, err := sales.Fulfill(f.ctx, f.owner.ID, f.business.ID, created.DocumentID, "fulfill-final-test", sales.FulfillInput{Revision: first.Revision})
	if err != nil {
		t.Fatal(err)
	}
	invoice, err := model.Query[models.CustomerInvoice]().WhereEq("business_id", f.business.ID).WhereEq("sale_id", created.DocumentID).OrderBy("id").First(f.ctx)
	if err != nil {
		t.Fatal(err)
	}
	payment, err := credit.PostReceipt(f.ctx, f.owner.ID, f.business.ID, "payment-main-test", credit.ReceiptInput{CustomerID: f.customerID, BranchID: f.location.BranchID, AmountMinor: 3000, Reference: "BANK-001", DocumentDate: stock.Today(f.ctx, f.business.Timezone), Deposit: true, Allocations: []credit.AllocationInput{{InvoiceID: invoice.ID, AmountMinor: 2500}}})
	if err != nil {
		t.Fatal(err)
	}
	_ = payment
	fulfillment, err := model.Query[models.SaleFulfillment]().WhereEq("business_id", f.business.ID).WhereEq("sale_id", created.DocumentID).OrderBy("id").First(f.ctx)
	if err != nil {
		t.Fatal(err)
	}
	input := sales.ReturnInput{Revision: final.Revision, BranchID: f.location.BranchID, LocationID: f.location.ID, FulfillmentID: fulfillment.ID, Quantity: "1", Bucket: "quarantine", Settlement: "deposit", Reason: "Customer returned unopened goods"}
	returned, err := sales.Return(f.ctx, f.owner.ID, f.business.ID, created.DocumentID, "return-main-test", input)
	if err != nil {
		t.Fatal(err)
	}
	retry, err = sales.Return(f.ctx, f.owner.ID, f.business.ID, created.DocumentID, "return-main-test", input)
	if err != nil || retry.JournalID != returned.JournalID {
		t.Fatalf("return duplicated: %+v %v", retry, err)
	}
	input.Revision = returned.Revision
	if _, err := sales.Return(f.ctx, f.owner.ID, f.business.ID, created.DocumentID, "return-over-test", input); err == nil {
		t.Fatal("accepted return above fulfilled quantity")
	}
	account, err := credit.Account(f.ctx, f.business.ID, f.customerID)
	if err != nil {
		t.Fatal(err)
	}
	if account.BalanceMinor != 7500 || account.DepositMinor != 5500 || account.HeldMinor != 0 {
		t.Fatalf("wrong customer balances: %+v", account)
	}
	value, err := model.Query[models.BranchValuation]().WhereEq("business_id", f.business.ID).WhereEq("variant_id", f.variant.ID).First(f.ctx)
	if err != nil {
		t.Fatal(err)
	}
	assertDecimal(t, value.Quantity, "9")
	assertDecimal(t, value.Value, "900")
	result, err := operations.Reconcile(f.ctx, f.business.ID)
	if err != nil || len(result.Mismatches) > 0 {
		t.Fatalf("commercial reconciliation: %+v %v", result, err)
	}
	actor, err := models.LoadWorkspaceAccess(f.ctx, f.owner.ID, f.business.ID)
	if err != nil {
		t.Fatal(err)
	}
	report, err := reports.Read(f.ctx, actor, reports.Filters{Kind: "sales", BranchID: f.location.BranchID})
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Rows) != 1 || report.Rows[0]["net_units"] != "1.000000" || report.Rows[0]["net_revenue_minor"] != "10000" {
		t.Fatalf("collections affected sales performance: %+v", report.Rows)
	}
}
func TestCommercialLimitsExpiryAndPostingRollback(t *testing.T) {
	f := commercialSetup(t)
	one := f.sale(t, "limit-sale-one", "3", 30000)
	two := f.sale(t, "limit-sale-two", "3", 30000)
	if _, err := sales.Reserve(f.ctx, f.owner.ID, f.business.ID, one.DocumentID, "limit-reserve-one", sales.Command{Revision: one.Revision}); err != nil {
		t.Fatal(err)
	}
	if _, err := sales.Reserve(f.ctx, f.owner.ID, f.business.ID, two.DocumentID, "limit-reserve-two", sales.Command{Revision: two.Revision}); err == nil {
		t.Fatal("credit limit ignored active holds")
	}
	account, err := credit.Account(f.ctx, f.business.ID, f.customerID)
	if err != nil {
		t.Fatal(err)
	}
	if account.HeldMinor != 30000 {
		t.Fatalf("failed reservation retained debt hold: %+v", account)
	}
	f.client.Travel(16 * time.Minute)
	if err := sales.ExpireReservations(f.ctx); err != nil {
		t.Fatal(err)
	}
	account, err = credit.Account(f.ctx, f.business.ID, f.customerID)
	if err != nil {
		t.Fatal(err)
	}
	if account.HeldMinor != 0 {
		t.Fatal("expired credit hold retained")
	}
	if _, err := sales.Reserve(f.ctx, f.owner.ID, f.business.ID, two.DocumentID, "limit-reserve-retry", sales.Command{Revision: two.Revision}); err != nil {
		t.Fatal(err)
	}
	balance, err := model.Query[models.StockBalance]().WhereEq("business_id", f.business.ID).WhereEq("variant_id", f.variant.ID).WhereEq("bucket", "sellable").First(f.ctx)
	if err != nil {
		t.Fatal(err)
	}
	assertDecimal(t, balance.Reserved, "3")
	result, err := operations.Reconcile(f.ctx, f.business.ID)
	if err != nil || len(result.Mismatches) > 0 {
		t.Fatalf("expiry reconciliation: %+v %v", result, err)
	}
}
func TestCommercialHTTPIsolationValidationAndPages(t *testing.T) {
	f := commercialSetup(t)
	base := fmt.Sprintf("/businesses/%d", f.business.ID)
	f.client.ActingAs(&f.owner).WithHeader("Idempotency-Key", "http-invalid-sale").PostJSON(base+"/sales", map[string]any{"branch_id": stock.Ref(f.location.BranchID), "lines": []any{}}).AssertStatus(422)
	f.client.ActingAs(&f.owner).Get("/admin/inventory/sales").AssertOK().AssertInertia("Admin/CommercialWorkspace")
	f.client.ActingAs(&f.owner).Get("/admin/inventory/customers").AssertOK().AssertInertia("Admin/CommercialWorkspace")
	outsider := f.client.Create(factories.User)
	activateBusiness(t, f.ctx, outsider)
	f.client.ActingAs(&outsider).PostJSON(base+"/customers", map[string]any{"name": "Another business customer", "branch_id": stock.Ref(f.location.BranchID)}).AssertNotFound()
}

func TestCommercialSupplierMatchingLateCostAndReturnCost(t *testing.T) {
	f := commercialSetup(t)
	supplier, err := catalogue.SaveSupplier(f.ctx, f.owner.ID, f.business.ID, 0, catalogue.SupplierInput{Name: "Commercial supplier"})
	if err != nil {
		t.Fatal(err)
	}
	reviewer := f.client.Create(factories.User)
	addMember(t, f.ctx, f.business, reviewer, "administrator", 0)
	po, err := stock.SaveDocument(f.ctx, f.owner.ID, f.business.ID, 0, stock.DocumentInput{Kind: "purchase_order", BranchID: f.location.BranchID, SupplierID: supplier.DocumentID, Reason: "Commercial restock", Lines: []stock.LineInput{{VariantID: f.variant.ID, ConversionID: f.unit.ID, Quantity: "10", UnitCost: "200"}}})
	if err != nil {
		t.Fatal(err)
	}
	approved := approveStock(t, f.ctx, f.owner, reviewer, f.business, po.DocumentID)
	if _, err := stock.IssueOrder(f.ctx, f.owner.ID, f.business.ID, po.DocumentID, approved.Revision, "commercial-po-issue"); err != nil {
		t.Fatal(err)
	}
	poLines, err := stock.Lines(f.ctx, f.business.ID, po.DocumentID)
	if err != nil {
		t.Fatal(err)
	}
	receipt, err := stock.SaveDocument(f.ctx, f.owner.ID, f.business.ID, 0, stock.DocumentInput{Kind: "goods_receipt", BranchID: f.location.BranchID, LocationID: f.location.ID, ParentID: po.DocumentID, Reason: "Commercial delivery", Lines: []stock.LineInput{{VariantID: f.variant.ID, SourceLineID: poLines[0].ID, Quantity: "10", Accepted: "10"}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := stock.PostDocument(f.ctx, f.owner.ID, f.business.ID, receipt.DocumentID, receipt.Revision, "commercial-receipt"); err != nil {
		t.Fatal(err)
	}
	received, err := stock.Lines(f.ctx, f.business.ID, receipt.DocumentID)
	if err != nil {
		t.Fatal(err)
	}
	today := stock.Today(f.ctx, f.business.Timezone)
	invoice, err := supplierfinance.CreateInvoice(f.ctx, f.owner.ID, f.business.ID, "supplier-invoice-test", supplierfinance.InvoiceInput{SupplierID: supplier.DocumentID, BranchID: f.location.BranchID, Reference: "INV-SUP-001", DocumentDate: today, DueOn: today, Lines: []supplierfinance.LineInput{{ReceiptLineID: received[0].ID, Quantity: "10", AmountMinor: 200000}}})
	if err != nil {
		t.Fatal(err)
	}
	before, err := model.Query[models.StockEntry]().WhereEq("business_id", f.business.ID).Count(f.ctx)
	if err != nil {
		t.Fatal(err)
	}
	posted, err := supplierfinance.PostInvoice(f.ctx, f.owner.ID, f.business.ID, invoice.DocumentID, "supplier-invoice-post", supplierfinance.PostingInput{Revision: invoice.Revision})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := supplierfinance.PostInvoice(f.ctx, f.owner.ID, f.business.ID, invoice.DocumentID, "supplier-invoice-post", supplierfinance.PostingInput{Revision: invoice.Revision}); err != nil {
		t.Fatal(err)
	}
	if _, err := supplierfinance.PostPayment(f.ctx, f.owner.ID, f.business.ID, "supplier-payment-test", supplierfinance.PaymentInput{SupplierID: supplier.DocumentID, BranchID: f.location.BranchID, Reference: "SUP-BANK-001", AmountMinor: 100000, DocumentDate: today, Allocations: []credit.AllocationInput{{InvoiceID: posted.DocumentID, AmountMinor: 100000}}}); err != nil {
		t.Fatal(err)
	}
	after, err := model.Query[models.StockEntry]().WhereEq("business_id", f.business.ID).Count(f.ctx)
	if err != nil || before != after {
		t.Fatal("supplier finance received stock again", err)
	}
	sold, err := sales.Record(f.ctx, f.owner.ID, f.business.ID, "cost-correction-sale", sales.Input{BranchID: f.location.BranchID, LocationID: f.location.ID, CustomerID: f.customerID, Lines: []sales.LineInput{{VariantID: f.variant.ID, ConversionID: f.unit.ID, Quantity: "4", UnitPriceMinor: 10000}}})
	if err != nil {
		t.Fatal(err)
	}
	correction, err := stock.CorrectLandedCost(f.ctx, f.owner.ID, f.business.ID, "late-cost-test", stock.LandedCostInput{ReceiptLineID: received[0].ID, Amount: "100", SourceReference: "FREIGHT-001", Reason: "Late freight invoice"})
	if err != nil {
		t.Fatal(err)
	}
	_ = correction
	valuation, err := model.Query[models.BranchValuation]().WhereEq("business_id", f.business.ID).WhereEq("variant_id", f.variant.ID).First(f.ctx)
	if err != nil {
		t.Fatal(err)
	}
	assertDecimal(t, valuation.Value, "2480")
	fulfilled, err := model.Query[models.SaleFulfillment]().WhereEq("business_id", f.business.ID).WhereEq("sale_id", sold.DocumentID).First(f.ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sales.Return(f.ctx, f.owner.ID, f.business.ID, sold.DocumentID, "corrected-return-test", sales.ReturnInput{Revision: sold.Revision, BranchID: f.location.BranchID, LocationID: f.location.ID, FulfillmentID: fulfilled.ID, Quantity: "2", Bucket: "quarantine", Settlement: "deposit", Reason: "Partial customer return"}); err != nil {
		t.Fatal(err)
	}
	valuation, err = model.Query[models.BranchValuation]().WhereEq("business_id", f.business.ID).WhereEq("variant_id", f.variant.ID).First(f.ctx)
	if err != nil {
		t.Fatal(err)
	}
	assertDecimal(t, valuation.Value, "2790")
	result, err := operations.Reconcile(f.ctx, f.business.ID)
	if err != nil || len(result.Mismatches) > 0 {
		t.Fatalf("corrected valuation does not reconcile: %+v %v", result, err)
	}
}

func TestCommercialReportsExportsPeriodsAndRecovery(t *testing.T) {
	f := commercialSetup(t)
	actor, err := models.LoadWorkspaceAccess(f.ctx, f.owner.ID, f.business.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"stock", "movements", "valuation", "sales", "abc", "sell_through", "turnover", "cover", "dead_stock", "shrinkage", "expiry", "supplier_performance", "transit", "customer_aging", "supplier_aging"} {
		if _, err := reports.Read(f.ctx, actor, reports.Filters{Kind: kind, BranchID: f.location.BranchID}); err != nil {
			t.Fatalf("report %s: %v", kind, err)
		}
	}
	limited := actor
	limited.Grants = []models.PermissionGrant{{Key: "reports.inventory.view", BranchID: f.location.BranchID}, {Key: "reports.export", BranchID: f.location.BranchID}}
	report, err := reports.Read(f.ctx, limited, reports.Filters{Kind: "stock", BranchID: f.location.BranchID})
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range report.Rows {
		if _, ok := row["value"]; ok {
			t.Fatal("stock report leaked cost")
		}
	}
	exported, err := reports.RequestExport(f.ctx, f.owner.ID, f.business.ID, "commercial-export-test", reports.Filters{Kind: "stock", BranchID: f.location.BranchID})
	if err != nil {
		t.Fatal(err)
	}
	if err := reports.RenderExport(f.ctx, f.business.ID, exported.DocumentID); err != nil {
		t.Fatal(err)
	}
	if _, err := reports.Download(f.ctx, limited, exported.DocumentID); err == nil {
		t.Fatal("download retained revoked cost access")
	}
	if _, err := reports.Download(f.ctx, actor, exported.DocumentID); err != nil {
		t.Fatal(err)
	}
	balance, err := model.Query[models.StockBalance]().WhereEq("business_id", f.business.ID).WhereEq("variant_id", f.variant.ID).First(f.ctx)
	if err != nil {
		t.Fatal(err)
	}
	balance.Quantity = numeric.FromInt(99)
	if err := model.Save(f.ctx, &balance); err != nil {
		t.Fatal(err)
	}
	mismatch, err := operations.Reconcile(f.ctx, f.business.ID)
	if err != nil || len(mismatch.Mismatches) == 0 {
		t.Fatal("reconciliation missed altered projection", err)
	}
	if err := operations.Rebuild(f.ctx, f.business.ID); err != nil {
		t.Fatal(err)
	}
	rebuilt, err := operations.Reconcile(f.ctx, f.business.ID)
	if err != nil || len(rebuilt.Mismatches) > 0 {
		t.Fatalf("rebuild mismatch: %+v %v", rebuilt, err)
	}
	today := stock.Today(f.ctx, f.business.Timezone)
	if _, err := operations.ClosePeriod(f.ctx, f.owner.ID, f.business.ID, operations.PeriodInput{BranchID: f.location.BranchID, ClosedThrough: today, Reason: "Reviewed closing balance"}); err != nil {
		t.Fatal(err)
	}
	before, err := model.Query[models.StockEntry]().WhereEq("business_id", f.business.ID).Count(f.ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sales.Record(f.ctx, f.owner.ID, f.business.ID, "closed-period-sale", sales.Input{BranchID: f.location.BranchID, LocationID: f.location.ID, Lines: []sales.LineInput{{VariantID: f.variant.ID, ConversionID: f.unit.ID, Quantity: "1", UnitPriceMinor: 10000}}}); err == nil {
		t.Fatal("closed period accepted a sale")
	}
	after, err := model.Query[models.StockEntry]().WhereEq("business_id", f.business.ID).Count(f.ctx)
	if err != nil || before != after {
		t.Fatal("closed period left a partial stock posting", err)
	}
}

func TestCommercialReceiptReversalPreservesStock(t *testing.T) {
	f := commercialSetup(t)
	sale, err := sales.Record(f.ctx, f.owner.ID, f.business.ID, "reversal-sale-test", sales.Input{BranchID: f.location.BranchID, LocationID: f.location.ID, CustomerID: f.customerID, CreditMinor: 10000, Lines: []sales.LineInput{{VariantID: f.variant.ID, ConversionID: f.unit.ID, Quantity: "1", UnitPriceMinor: 10000}}})
	if err != nil {
		t.Fatal(err)
	}
	invoice, err := model.Query[models.CustomerInvoice]().WhereEq("business_id", f.business.ID).WhereEq("sale_id", sale.DocumentID).First(f.ctx)
	if err != nil {
		t.Fatal(err)
	}
	today := stock.Today(f.ctx, f.business.Timezone)
	receipt, err := credit.PostReceipt(f.ctx, f.owner.ID, f.business.ID, "reversal-payment-test", credit.ReceiptInput{CustomerID: f.customerID, BranchID: f.location.BranchID, Reference: "REV-BANK-001", AmountMinor: 4000, DocumentDate: today, Deposit: true, Allocations: []credit.AllocationInput{{InvoiceID: invoice.ID, AmountMinor: 2000}}})
	if err != nil {
		t.Fatal(err)
	}
	before, err := model.Query[models.StockEntry]().WhereEq("business_id", f.business.ID).Count(f.ctx)
	if err != nil {
		t.Fatal(err)
	}
	input := credit.ReversalInput{DocumentDate: today, Reason: "Bank reversed the transfer"}
	result, err := credit.ReverseReceipt(f.ctx, f.owner.ID, f.business.ID, receipt.DocumentID, "reverse-payment-test", input)
	if err != nil {
		t.Fatal(err)
	}
	retry, err := credit.ReverseReceipt(f.ctx, f.owner.ID, f.business.ID, receipt.DocumentID, "reverse-payment-test", input)
	if err != nil || retry.DocumentID != result.DocumentID {
		t.Fatal("reversal retry duplicated", err)
	}
	after, err := model.Query[models.StockEntry]().WhereEq("business_id", f.business.ID).Count(f.ctx)
	if err != nil || before != after {
		t.Fatal("repayment changed product stock", err)
	}
	account, err := credit.Account(f.ctx, f.business.ID, f.customerID)
	if err != nil {
		t.Fatal(err)
	}
	if account.BalanceMinor != 10000 || account.DepositMinor != 0 {
		t.Fatalf("wrong reversal balances: %+v", account)
	}
	report, err := operations.Reconcile(f.ctx, f.business.ID)
	if err != nil || len(report.Mismatches) > 0 {
		t.Fatalf("receipt reversal mismatch: %+v %v", report, err)
	}
}
func TestCommercialImmediateSaleHTTPIsAtomic(t *testing.T) {
	f := commercialSetup(t)
	base := fmt.Sprintf("/businesses/%d/recorded-sales", f.business.ID)
	body := map[string]any{"branch_id": stock.Ref(f.location.BranchID), "location_id": stock.Ref(f.location.ID), "lines": []map[string]string{{"variant_id": stock.Ref(f.variant.ID), "conversion_id": stock.Ref(f.unit.ID), "quantity": "1", "unit_price_minor": "10000"}}}
	f.client.ActingAs(&f.owner).WithHeader("Idempotency-Key", "http-immediate-sale").PostJSON(base, body).AssertOK().AssertJSONPath("state", "fulfilled")
	f.client.ActingAs(&f.owner).WithHeader("Idempotency-Key", "http-immediate-sale").PostJSON(base, body).AssertOK().AssertJSONPath("state", "fulfilled")
	count, err := model.Query[models.Sale]().WhereEq("business_id", f.business.ID).Count(f.ctx)
	if err != nil || count != 1 {
		t.Fatalf("immediate retry created %d sales: %v", count, err)
	}
	body["lines"] = []map[string]string{{"variant_id": stock.Ref(f.variant.ID), "conversion_id": stock.Ref(f.unit.ID), "quantity": "99", "unit_price_minor": "10000"}}
	f.client.ActingAs(&f.owner).WithHeader("Idempotency-Key", "http-immediate-insufficient").PostJSON(base, body).AssertStatus(409)
	count, err = model.Query[models.Sale]().WhereEq("business_id", f.business.ID).Count(f.ctx)
	if err != nil || count != 1 {
		t.Fatal("failed immediate sale retained a partial commercial document", err)
	}
}
