package concurrency_test

import (
	"app/access"
	"app/catalogue"
	"app/credit"
	"app/database/factories"
	"app/models"
	"app/operations"
	"app/sales"
	"app/services"
	"app/stock"
	"app/tests"
	"context"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
	"go.laravel.com/model"
	"net/url"
	"strings"
	"testing"
)

type commercialFixture struct {
	ctx      context.Context
	owner    models.User
	reviewer models.User
	business models.Business
	location models.Location
	variant  models.Variant
	unit     models.UnitConversion
	customer stock.Result
}

func setupCommercial(t testing.TB) commercialFixture {
	client := tests.New(t)
	ctx := client.Context()
	var current struct{ Name string }
	if err := db.From(ctx).QueryRowContext(ctx, "SELECT DATABASE()").Scan(&current.Name); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(current.Name, "_test_") {
		t.Fatal("independent connections require an isolated test database")
	}
	connection, err := url.Parse(config.From(ctx).Database.URL)
	if err != nil {
		t.Fatal(err)
	}
	connection.Path = "/" + current.Name
	pool, err := db.Open(db.Config{URL: connection.String()}, mysql.Driver)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Close() })
	ctx = pool.Context(ctx)
	owner := factories.User.Make(ctx)
	reviewer := factories.User.Make(ctx)
	if err := model.Create(ctx, &owner); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(ctx, &reviewer); err != nil {
		t.Fatal(err)
	}
	application := models.Application{UserID: owner.ID, InstitutionName: owner.Name, InstitutionEmail: owner.Email, InstitutionPrimaryPhone: owner.PhoneNumber, IsApplicationComplete: true, CompletedStep: 3, Revision: 1, ApplicationRef: services.From(ctx).Snowflake.Generate().Int64()}
	if err := model.Create(ctx, &application); err != nil {
		t.Fatal(err)
	}
	business, err := access.Activate(ctx, owner.ID, access.Activation{Name: "Concurrent credit business", Currency: "KES", Timezone: "Africa/Nairobi", BranchName: "Main"})
	if err != nil {
		t.Fatal(err)
	}
	admin, err := model.Query[models.Role]().WhereEq("business_id", business.ID).WhereEq("key", "administrator").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	member := models.Membership{BusinessID: business.ID, UserID: reviewer.ID, Status: "active", AuthzRevision: 1}
	if err := model.Create(ctx, &member); err != nil {
		t.Fatal(err)
	}
	assignment := models.RoleAssignment{BusinessID: business.ID, MembershipID: member.ID, RoleID: admin.ID}
	if err := model.Create(ctx, &assignment); err != nil {
		t.Fatal(err)
	}
	location, err := model.Query[models.Location]().WhereEq("business_id", business.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := catalogue.SaveProduct(ctx, owner.ID, business.ID, 0, catalogue.ProductInput{Name: "Concurrent item", Variants: []catalogue.VariantInput{{SKU: "CONCURRENT-001", Name: "Default", BaseUnit: "each"}}}); err != nil {
		t.Fatal(err)
	}
	variant, err := model.Query[models.Variant]().WhereEq("business_id", business.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	unit, err := model.Query[models.UnitConversion]().WhereEq("business_id", business.ID).WhereEq("variant_id", variant.ID).WhereEq("factor", 1).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	opening, err := stock.SaveDocument(ctx, owner.ID, business.ID, 0, stock.DocumentInput{Kind: "opening", BranchID: location.BranchID, LocationID: location.ID, Reason: "Concurrent test stock", Lines: []stock.LineInput{{VariantID: variant.ID, ConversionID: unit.ID, Quantity: "10000", UnitCost: "10"}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := stock.Submit(ctx, owner.ID, business.ID, opening.DocumentID, opening.Revision, "concurrent-opening-submit"); err != nil {
		t.Fatal(err)
	}
	doc, err := stock.Document(ctx, business.ID, opening.DocumentID, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := access.DecideApproval(ctx, reviewer.ID, business.ID, doc.ApprovalID, access.DecisionInput{Status: "approved", Reason: "Independent opening review"}); err != nil {
		t.Fatal(err)
	}
	if _, err := stock.PostDocument(ctx, owner.ID, business.ID, doc.ID, doc.Revision, "concurrent-opening-post"); err != nil {
		t.Fatal(err)
	}
	customer, err := credit.SaveCustomer(ctx, owner.ID, business.ID, 0, credit.CustomerInput{BranchID: location.BranchID, Name: "Limited account", LimitMinor: 10000, TermsDays: 30})
	if err != nil {
		t.Fatal(err)
	}
	return commercialFixture{ctx, owner, reviewer, business, location, variant, unit, customer}
}
func TestConcurrentCreditReservationsAndFulfillment(t *testing.T) {
	f := setupCommercial(t)
	ctx, owner, business, location, variant, unit, customer := f.ctx, f.owner, f.business, f.location, f.variant, f.unit, f.customer
	orders := []stock.Result{}
	for _, key := range []string{"concurrent-order-one", "concurrent-order-two"} {
		sale, err := sales.Create(ctx, owner.ID, business.ID, key, sales.Input{BranchID: location.BranchID, LocationID: location.ID, CustomerID: customer.DocumentID, CreditMinor: 6000, Lines: []sales.LineInput{{VariantID: variant.ID, ConversionID: unit.ID, Quantity: "1", UnitPriceMinor: 6000}}})
		if err != nil {
			t.Fatal(err)
		}
		orders = append(orders, sale)
	}
	type outcome struct {
		result stock.Result
		err    error
	}
	start := make(chan struct{})
	results := make(chan outcome, 2)
	for _, order := range orders {
		go func(order stock.Result) {
			<-start
			result, err := sales.Reserve(ctx, owner.ID, business.ID, order.DocumentID, "reserve-"+stock.Ref(order.DocumentID), sales.Command{Revision: order.Revision})
			results <- outcome{result, err}
		}(order)
	}
	close(start)
	successes := 0
	var winner stock.Result
	for range 2 {
		out := <-results
		if out.err == nil {
			successes++
			winner = out.result
		}
	}
	if successes != 1 {
		t.Fatalf("concurrent reservations exceeded credit limit: successes=%d", successes)
	}
	account, err := credit.Account(ctx, business.ID, customer.DocumentID)
	if err != nil {
		t.Fatal(err)
	}
	if account.HeldMinor != 6000 {
		t.Fatalf("held credit=%d", account.HeldMinor)
	}
	gate := make(chan struct{})
	for range 2 {
		go func() {
			<-gate
			r, err := sales.Fulfill(ctx, owner.ID, business.ID, winner.DocumentID, "concurrent-fulfill-same", sales.FulfillInput{Revision: winner.Revision})
			results <- outcome{r, err}
		}()
	}
	close(gate)
	var journal int64
	for range 2 {
		out := <-results
		if out.err != nil {
			t.Fatal(out.err)
		}
		if journal != 0 && out.result.JournalID != journal {
			t.Fatal("concurrent duplicate fulfillment posted twice")
		}
		journal = out.result.JournalID
	}
	report, err := operations.Reconcile(ctx, business.ID)
	if err != nil || len(report.Mismatches) > 0 {
		t.Fatalf("concurrent posting did not reconcile: %+v %v", report, err)
	}
}
