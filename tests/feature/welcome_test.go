package feature_test

import (
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestTheWelcomePageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Welcome").AssertProp("plans", []any{})
}

func TestHomepageShowsPublishedPlansAndAnnualDiscounts(t *testing.T) {
	client := tests.New(t)
	client.Seed("plans")
	client.Get("/").AssertOK().AssertInertia("Welcome").
		AssertProp("plans.0.name", "Free Plan").
		AssertProp("plans.1.name", "Bronze").
		AssertProp("plans.1.annualListPrice", 25000).
		AssertProp("plans.1.annualPayable", 23000).
		AssertProp("plans.2.name", "Gold").
		AssertProp("plans.2.annualPayable", 45000).
		AssertProp("plans.2.exclusions", []string{})

	if _, err := model.Query[models.Plan]().Where("name", "=", "Bronze").Update(client.Context(), db.Values{"is_published": false}); err != nil {
		t.Fatal(err)
	}
	if _, err := model.Query[models.Plan]().Where("name", "=", "Gold").Update(client.Context(), db.Values{"deleted_at": date.Now(client.Context())}); err != nil {
		t.Fatal(err)
	}
	client.Get("/").AssertOK().AssertInertia("Welcome").
		AssertPropCount("plans", 1).AssertProp("plans.0.name", "Free Plan")
}
