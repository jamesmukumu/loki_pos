package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestPlansSeederCreatesAndUpdatesCatalogue(t *testing.T) {
	client := tests.New(t)
	client.Seed("plans")
	client.AssertDatabaseCount("plans", 3)

	plans, err := model.Query[models.Plan]().OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	expected := map[string]struct {
		fee      int
		discount float64
		net      int
	}{
		"Free Plan": {},
		"Bronze":    {25000, 8, 23000},
		"Gold":      {50000, 10, 45000},
	}
	for _, plan := range plans {
		want, ok := expected[plan.Name]
		if !ok {
			t.Fatalf("unexpected plan %q", plan.Name)
		}
		if !plan.IsPublished || plan.Currency != "KES" || plan.DeletedAt != nil {
			t.Errorf("%s: invalid publication, currency, or deletion state", plan.Name)
		}
		if plan.CreatedAt.IsZero() || plan.UpdatedAt.IsZero() {
			t.Errorf("%s: missing timestamps", plan.Name)
		}
		if len(plan.Inclusions.V) == 0 || plan.Exclusions.V == nil {
			t.Errorf("%s: missing JSON feature lists", plan.Name)
		}
		if plan.Name == "Gold" && len(plan.Exclusions.V) != 0 {
			t.Error("Gold must have no exclusions")
		}
		if want.fee == 0 {
			if plan.PlanFeeAnnually != nil || plan.DiscountPercentage != nil || plan.IsDiscounted || plan.PaymentPlan != "free" {
				t.Error("free plan must have no fee or discount")
			}
			continue
		}
		if plan.PlanFeeAnnually == nil || plan.DiscountPercentage == nil {
			t.Fatalf("%s: missing fee or discount", plan.Name)
		}
		if *plan.PlanFeeAnnually != want.fee || *plan.DiscountPercentage != want.discount || !plan.IsDiscounted || plan.PaymentPlan != "annually" {
			t.Errorf("%s: incorrect pricing", plan.Name)
		}
		if net := float64(*plan.PlanFeeAnnually) * (1 - *plan.DiscountPercentage/100); int(net+0.5) != want.net {
			t.Errorf("%s: incorrect discounted annual price %v", plan.Name, net)
		}
	}

	original := plans[0]
	if _, err := model.Query[models.Plan]().Where("id", "=", original.ID).Update(client.Context(), db.Values{"description": "Outdated copy"}); err != nil {
		t.Fatal(err)
	}
	client.Seed("plans")
	client.AssertDatabaseCount("plans", 3)
	updated, err := model.Find[models.Plan](client.Context(), original.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Description != original.Description || !updated.CreatedAt.Equal(original.CreatedAt) {
		t.Error("reseed must refresh content while preserving identity and creation time")
	}
}
