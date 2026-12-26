package feature_test

import (
	"context"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func businessInput(name string, revision int) url.Values {
	return url.Values{"revision": {strconv.Itoa(revision)}, "institution_name": {name}, "institution_email": {name + "@example.com"}, "institution_primary_phone": {"+2547" + name}}
}

func operationsInput(revision int) url.Values {
	return url.Values{"revision": {strconv.Itoa(revision)}, "business_type": {"Other"}, "institution_number_of_employees": {"3"}, "common_payment_option_used": {"Mpesa"}, "has_requested_demo": {"1"}}
}

func userApplication(t *testing.T, ctx context.Context, userID int64) models.Application {
	t.Helper()
	application, err := model.Query[models.Application]().WhereEq("users_id", userID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return application
}

func TestApplicationsRequireAuthentication(t *testing.T) {
	client := tests.New(t)
	client.Get("/applications").AssertRedirect("/login")
	client.Get("/applications/complete").AssertRedirect("/login")
	client.Put("/applications/steps/1", businessInput("guest", 0)).AssertRedirect("/login")
	client.Post("/applications/submissions", url.Values{"plans_id": {"1"}}).AssertRedirect("/login")
	client.AssertDatabaseCount("applications", 0)
}

func TestApplicationWorkflowSavesResumesAndSubmits(t *testing.T) {
	client := tests.New(t)
	client.Seed("plans")
	user := client.Create(factories.User)
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertRedirect("/applications")
	client.Get("/").AssertRedirect("/applications")
	client.Get("/applications").AssertOK().AssertInertia("Applications/Show").AssertProp("application", nil).AssertPropCount("plans", 3).AssertProp("plans.1.annualPayable", 23000)
	client.Get("/applications/complete").AssertRedirect("/applications")
	client.Put("/applications/steps/2", operationsInput(0)).AssertInvalid("step")
	client.Put("/applications/steps/1", url.Values{}).AssertInvalid("institution_name", "institution_email", "institution_primary_phone")
	form := businessInput("corner", 0)
	form.Set("users_id", "999999")
	form.Set("is_application_complete", "1")
	form.Set("completed_step", "3")
	form.Set("application_ref", "123")
	client.Put("/applications/steps/1", form).AssertRedirect("/applications")
	application := userApplication(t, client.Context(), user.ID)
	if application.ApplicationRef <= 123 || application.UserID != user.ID || application.CompletedStep != 1 || application.IsApplicationComplete || application.PlanID != nil {
		t.Fatalf("unexpected saved draft: %+v", application)
	}
	client.Get("/applications").AssertOK().AssertInertia("Applications/Show").AssertProp("application.completed_step", 1).AssertProp("application.application_ref", strconv.FormatInt(application.ApplicationRef, 10))
	client.Post("/applications/submissions", url.Values{"revision": {"1"}, "plans_id": {"1"}}).AssertInvalid("step")
	client.Put("/applications/steps/1", businessInput("corner", 1)).AssertRedirect("/applications")
	client.Put("/applications/steps/2", operationsInput(1)).AssertInvalid("revision")
	badOperations := operationsInput(2)
	badOperations.Set("institution_number_of_employees", "-1")
	badOperations.Set("business_type", "unknown")
	badOperations.Set("common_payment_option_used", "Bitcoin")
	client.Put("/applications/steps/2", badOperations).AssertInvalid("institution_number_of_employees", "business_type", "common_payment_option_used")
	client.Put("/applications/steps/2", operationsInput(2)).AssertRedirect("/applications")
	client.Post("/applications/submissions", url.Values{"revision": {"3"}, "plans_id": {"999999"}}).AssertInvalid("plans_id")
	plan, err := model.Query[models.Plan]().WhereEq("name", "Bronze").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	submission := url.Values{"revision": {"3"}, "plans_id": {strconv.FormatInt(plan.ID, 10)}}
	client.Post("/applications/submissions", submission).AssertRedirect("/applications/complete")
	completed := userApplication(t, client.Context(), user.ID)
	if !completed.IsApplicationComplete || completed.CompletedStep != 3 || completed.Revision != 4 || completed.ApplicationRef != application.ApplicationRef || completed.ID != application.ID || !completed.CreatedAt.Equal(application.CreatedAt) || completed.PlanID == nil || *completed.PlanID != plan.ID || !completed.HasRequestedDemo {
		t.Fatalf("invalid completed application: %+v", completed)
	}
	client.Post("/applications/submissions", submission).AssertRedirect("/applications/complete")
	client.AssertDatabaseCount("applications", 1)
	client.Get("/applications").AssertRedirect("/applications/complete")
	client.Get("/applications/complete").AssertOK().AssertInertia("Applications/Complete").AssertProp("application.plan.name", "Bronze")
	client.Put("/applications/steps/1", businessInput("edited", 4)).AssertInvalid("application")
	client.Get("/").AssertOK()
	client.Post("/logout", nil).AssertRedirect("/")
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertRedirect("/")
}

func TestApplicationsAreIsolatedAndBusinessDetailsAreUnique(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)
	client.Post("/login", url.Values{"email": {owner.Email}, "password": {"password"}}).AssertRedirect("/applications")
	client.Put("/applications/steps/1", businessInput("owner", 0)).AssertRedirect("/applications")
	client.Post("/logout", nil)
	client.Post("/login", url.Values{"email": {other.Email}, "password": {"password"}}).AssertRedirect("/applications")
	client.Get("/applications").AssertOK().AssertInertia("Applications/Show").AssertProp("application", nil)
	client.Put("/applications/steps/1", businessInput("owner", 0)).AssertInvalid("institution_name")
	form := businessInput("other", 0)
	form.Set("users_id", strconv.FormatInt(owner.ID, 10))
	client.Put("/applications/steps/1", form).AssertRedirect("/applications")
	client.AssertDatabaseHas("applications", db.Values{"users_id": owner.ID, "institution_name": "owner"})
	client.AssertDatabaseHas("applications", db.Values{"users_id": other.ID, "institution_name": "other"})
	client.Put("/applications/steps/3", nil).AssertNotFound()
	client.Post("/logout", nil)
	client.Post("/login", url.Values{"email": {owner.Email}, "password": {"password"}}).AssertRedirect("/applications")
	client.Get("/applications").AssertOK().AssertInertia("Applications/Show").AssertProp("application.institution_name", "owner")
}

func TestApplicationsRejectUnpublishedPlansAndHandleEmptyCatalogue(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertRedirect("/applications")
	client.Get("/applications").AssertOK().AssertInertia("Applications/Show").AssertPropCount("plans", 0)
	client.Seed("plans")
	plan, err := model.Query[models.Plan]().WhereEq("name", "Gold").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.Put("/applications/steps/1", businessInput("plans", 0)).AssertRedirect("/applications")
	client.Put("/applications/steps/2", operationsInput(1)).AssertRedirect("/applications")
	if _, err := model.Query[models.Plan]().WhereEq("id", plan.ID).Update(client.Context(), db.Values{"is_published": false}); err != nil {
		t.Fatal(err)
	}
	client.Get("/applications").AssertOK().AssertInertia("Applications/Show").AssertPropCount("plans", 2)
	client.Post("/applications/submissions", url.Values{"revision": {"2"}, "plans_id": {strconv.FormatInt(plan.ID, 10)}}).AssertInvalid("plans_id")
	if userApplication(t, client.Context(), user.ID).IsApplicationComplete {
		t.Fatal("unavailable plan completed the application")
	}
}
