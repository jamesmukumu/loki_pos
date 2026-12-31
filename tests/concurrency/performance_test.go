package concurrency_test

import (
	"app/access"
	"app/database/factories"
	"app/models"
	"app/sales"
	"app/services"
	"app/stock"
	"fmt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"os"
	"sort"
	"sync"
	"testing"
	"time"
)

func TestCommercialPerformanceAtCatalogueScale(t *testing.T) {
	if os.Getenv("LOKI_PERFORMANCE") != "1" {
		t.Skip("set LOKI_PERFORMANCE=1 for the 50,000-variant, 10-branch, 20-user acceptance check")
	}
	f := setupCommercial(t)
	ctx := f.ctx
	locations := []models.Location{f.location}
	for i := 1; i < 10; i++ {
		branch := models.Branch{BusinessID: f.business.ID, Name: fmt.Sprintf("Performance branch %d", i), Code: fmt.Sprintf("PERF%d", i), Timezone: "Africa/Nairobi", Status: "active"}
		if err := model.Create(ctx, &branch); err != nil {
			t.Fatal(err)
		}
		location := models.Location{BusinessID: f.business.ID, BranchID: branch.ID, Name: "Store", Code: "STORE", Kind: "store", Status: "active"}
		if err := model.Create(ctx, &location); err != nil {
			t.Fatal(err)
		}
		locations = append(locations, location)
		opening, err := stock.SaveDocument(ctx, f.owner.ID, f.business.ID, 0, stock.DocumentInput{Kind: "opening", BranchID: branch.ID, LocationID: location.ID, Reason: "Performance opening stock", Lines: []stock.LineInput{{VariantID: f.variant.ID, ConversionID: f.unit.ID, Quantity: "10000", UnitCost: "10"}}})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := stock.Submit(ctx, f.owner.ID, f.business.ID, opening.DocumentID, opening.Revision, fmt.Sprintf("performance-opening-submit-%d", i)); err != nil {
			t.Fatal(err)
		}
		doc, err := stock.Document(ctx, f.business.ID, opening.DocumentID, false)
		if err != nil {
			t.Fatal(err)
		}
		if err := access.DecideApproval(ctx, f.reviewer.ID, f.business.ID, doc.ApprovalID, access.DecisionInput{Status: "approved", Reason: "Performance opening reviewed"}); err != nil {
			t.Fatal(err)
		}
		if _, err := stock.PostDocument(ctx, f.owner.ID, f.business.ID, doc.ID, doc.Revision, fmt.Sprintf("performance-opening-post-%d", i)); err != nil {
			t.Fatal(err)
		}
	}
	now := date.Now(ctx)
	for offset := 0; offset < 50000; offset += 500 {
		variants := []db.Values{}
		balances := []db.Values{}
		for n := offset; n < offset+500; n++ {
			id := services.From(ctx).Snowflake.Generate().Int64()
			location := locations[n%10]
			variants = append(variants, db.Values{"id": id, "business_id": f.business.ID, "product_id": f.variant.ProductID, "name": fmt.Sprintf("Performance %d", n), "sku": fmt.Sprintf("PERF-%06d", n), "attributes": "{}", "base_unit_id": f.variant.BaseUnitID, "tracking": "none", "stock_tracked": true, "status": "active", "revision": 1, "abc_grade": "C", "created_at": now, "updated_at": now})
			balances = append(balances, db.Values{"id": services.From(ctx).Snowflake.Generate().Int64(), "business_id": f.business.ID, "variant_id": id, "branch_id": location.BranchID, "location_id": location.ID, "tracking_key": "none", "bucket": "sellable", "created_at": now, "updated_at": now})
		}
		if err := db.Table("variants").Insert(ctx, variants...); err != nil {
			t.Fatal(err)
		}
		if err := db.Table("stock_balances").Insert(ctx, balances...); err != nil {
			t.Fatal(err)
		}
	}
	admin, err := model.Query[models.Role]().WhereEq("business_id", f.business.ID).WhereEq("key", "administrator").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	users := []models.User{}
	for range 20 {
		user := factories.User.Make(ctx)
		if err := model.Create(ctx, &user); err != nil {
			t.Fatal(err)
		}
		member := models.Membership{BusinessID: f.business.ID, UserID: user.ID, Status: "active", AuthzRevision: 1}
		if err := model.Create(ctx, &member); err != nil {
			t.Fatal(err)
		}
		assignment := models.RoleAssignment{BusinessID: f.business.ID, MembershipID: member.ID, RoleID: admin.ID}
		if err := model.Create(ctx, &assignment); err != nil {
			t.Fatal(err)
		}
		users = append(users, user)
	}
	type timing struct {
		lookup  time.Duration
		posting time.Duration
		err     error
	}
	results := make(chan timing, 100)
	var workers sync.WaitGroup
	gate := make(chan struct{})
	for i, user := range users {
		workers.Add(1)
		go func(i int, user models.User) {
			defer workers.Done()
			<-gate
			location := locations[i%len(locations)]
			for n := range 5 {
				started := time.Now()
				actor, err := models.LoadWorkspaceAccess(ctx, user.ID, f.business.ID)
				if err != nil {
					results <- timing{err: err}
					return
				}
				if !actor.Can("inventory.view", location.BranchID) {
					results <- timing{err: fmt.Errorf("stock lookup unauthorized")}
					return
				}
				if _, err := model.Query[models.StockBalance]().WhereEq("business_id", f.business.ID).WhereEq("branch_id", location.BranchID).WhereEq("variant_id", f.variant.ID).WhereEq("bucket", "sellable").First(ctx); err != nil {
					results <- timing{err: err}
					return
				}
				lookup := time.Since(started)
				started = time.Now()
				_, err = sales.Record(ctx, user.ID, f.business.ID, fmt.Sprintf("performance-sale-%d-%d", i, n), sales.Input{BranchID: location.BranchID, LocationID: location.ID, Lines: []sales.LineInput{{VariantID: f.variant.ID, ConversionID: f.unit.ID, Quantity: "1", UnitPriceMinor: 1000}}})
				results <- timing{lookup: lookup, posting: time.Since(started), err: err}
				if err != nil {
					return
				}
			}
		}(i, user)
	}
	close(gate)
	workers.Wait()
	close(results)
	lookups, postings := []time.Duration{}, []time.Duration{}
	for result := range results {
		if result.err != nil {
			t.Fatal(result.err)
		}
		lookups = append(lookups, result.lookup)
		postings = append(postings, result.posting)
	}
	sort.Slice(lookups, func(i, j int) bool { return lookups[i] < lookups[j] })
	sort.Slice(postings, func(i, j int) bool { return postings[i] < postings[j] })
	p95 := func(values []time.Duration) time.Duration { return values[(len(values)*95-1)/100] }
	t.Logf("50,000 variants, 10 branches, 20 users: lookup p95=%s; immediate-sale posting p95=%s", p95(lookups), p95(postings))
	if p95(lookups) > 500*time.Millisecond || p95(postings) > time.Second {
		t.Fatal("local performance acceptance targets exceeded")
	}
}
