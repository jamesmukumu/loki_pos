package feature_test

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/access"
	"app/database/factories"
	"app/database/migrations"
	"app/models"
	"app/tests"
)

func TestPaymentSettingsMigrationUpgradesExistingBusinessPermissions(t *testing.T) {
	for _, revision := range []int64{1, 2} {
		t.Run(fmt.Sprintf("administrator revision %d", revision), func(t *testing.T) {
			client := tests.New(t)
			ctx := client.Context()
			owner := client.Create(factories.User)
			business := activateBusiness(t, ctx, owner)
			administrator := client.Create(factories.User)
			addMember(t, ctx, business, administrator, "administrator", 0)
			adminRole := roleFor(t, ctx, business.ID, "administrator")
			adminRole.Revision = revision
			if err := model.Save(ctx, &adminRole); err != nil {
				t.Fatal(err)
			}
			if _, err := model.Query[models.RolePermission]().WhereEq("business_id", business.ID).WhereEq("permission_key", "payments.settings.manage").Delete(ctx); err != nil {
				t.Fatal(err)
			}
			if _, err := model.Query[models.Permission]().WhereEq("key", "payments.settings.manage").Delete(ctx); err != nil {
				t.Fatal(err)
			}
			page := fmt.Sprintf("/businesses/%d/payments/settings", business.ID)
			client.ActingAs(&owner).Get(page).AssertStatus(403)
			var upgrade db.Migration
			for _, migration := range migrations.All {
				if migration.Name == "2027_01_02_120000_payment_settings_permissions" {
					upgrade = migration
					break
				}
			}
			if upgrade.Run == nil {
				t.Fatal("payment settings permission migration is not registered")
			}
			// Database preparation runs migrations without application services.
			migrationCtx := db.From(ctx).Context(t.Context())
			if err := upgrade.Run(migrationCtx); err != nil {
				t.Fatal(err)
			}
			client.ActingAs(&owner).Get(page).AssertOK().AssertInertia("Admin/PaymentSettings")
			if revision == 1 {
				client.ActingAs(&administrator).Get(page).AssertOK()
			} else {
				client.ActingAs(&administrator).Get(page).AssertStatus(403)
			}
			grants := int64(1)
			if revision == 1 {
				grants++
			}
			count, err := model.Query[models.RolePermission]().WhereEq("business_id", business.ID).WhereEq("permission_key", "payments.settings.manage").Count(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if int64(count) != grants {
				t.Fatalf("expected %d payment permission grants, got %d", grants, count)
			}
			updated, err := model.Find[models.Business](ctx, business.ID)
			if err != nil {
				t.Fatal(err)
			}
			if updated.AuthzRevision != business.AuthzRevision {
				t.Fatal("the additive permission migration changed the existing business revision")
			}
			if err := upgrade.Run(migrationCtx); err != nil {
				t.Fatal(err)
			}
			client.AssertDatabaseHas("businesses", db.Values{"id": business.ID, "authz_revision": updated.AuthzRevision})
		})
	}
}

func TestPaymentSettingsKeepReferencesAndAuditBusinessChanges(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner := client.Create(factories.User)
	business := activateBusiness(t, ctx, owner)
	method := access.PaymentMethodInput{Method: "cash", Label: "Cash", Mode: "manual", IsEnabled: true}
	if err := access.SavePaymentMethod(ctx, owner.ID, business.ID, method); err != nil {
		t.Fatal(err)
	}
	form := access.PaymentSettingsInput{DefaultMethod: "cash", RequireManualReference: true}
	if err := access.SavePaymentSettings(ctx, owner.ID, business.ID, form); err != nil {
		t.Fatal(err)
	}
	before, err := model.Query[models.PaymentSettings]().WhereEq("business_id", business.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	form.AllowSplitPayments = true
	if err := access.SavePaymentSettings(ctx, owner.ID, business.ID, form); err != nil {
		t.Fatal(err)
	}
	after, err := model.Query[models.PaymentSettings]().WhereEq("business_id", business.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	member := memberFor(t, ctx, business.ID, owner.ID)
	if after.PaymentSettingsRef == 0 || after.PaymentSettingsRef != before.PaymentSettingsRef || after.CreatedBy != member.ID || after.UpdatedBy != member.ID || !after.AllowSplitPayments {
		t.Fatalf("unexpected saved settings: %+v", after)
	}
	client.AssertDatabaseCount("payment_settings", 1).
		AssertDatabaseHas("audit_events", db.Values{"business_id": business.ID, "actor_id": member.ID, "branch_id": 0, "operation": "payment_settings.saved", "resource_ref": strconv.FormatInt(after.PaymentSettingsRef, 10)})
	method.IsEnabled = false
	if err := access.SavePaymentMethod(ctx, owner.ID, business.ID, method); err == nil {
		t.Fatal("disabled the default payment method")
	}
	client.AssertDatabaseHas("payment_methods", db.Values{"business_id": business.ID, "method": "cash", "is_enabled": true})
}

func TestPaymentConnectionsEncryptCredentialsAndRedactAuditChanges(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner := client.Create(factories.User)
	business := activateBusiness(t, ctx, owner)
	form := access.PaymentConnectionInput{Provider: "mpesa-daraja", MerchantRef: "TEST-TILL", Environment: "test", Credentials: map[string]string{"consumer_secret": "private-test-secret"}}
	if err := access.SavePaymentConnection(ctx, owner.ID, business.ID, form); err != nil {
		t.Fatal(err)
	}
	connection, err := model.Query[models.PaymentConnection]().WhereEq("business_id", business.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if connection.PaymentConnectionRef == 0 || connection.IsActive || connection.VerificationStatus != "unverified" || connection.Credentials == nil || connection.Credentials.Value["consumer_secret"] != "private-test-secret" {
		t.Fatal("connection was not safely stored as unverified")
	}
	stored, err := db.Table("payment_connections").WhereEq("id", connection.ID).First[struct{ Credentials string }](ctx)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Credentials == "" || strings.Contains(stored.Credentials, "private-test-secret") {
		t.Fatal("credentials were not encrypted at rest")
	}
	form.Credentials = nil
	form.MerchantRef = "UPDATED-TILL"
	if err := access.SavePaymentConnection(ctx, owner.ID, business.ID, form); err != nil {
		t.Fatal(err)
	}
	updated, err := model.Query[models.PaymentConnection]().WhereEq("business_id", business.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if updated.PaymentConnectionRef != connection.PaymentConnectionRef || updated.Credentials == nil || updated.Credentials.Value["consumer_secret"] != "private-test-secret" {
		t.Fatal("editing connection details lost its reference or credentials")
	}
	encoded, err := json.Marshal(updated)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), "consumer_secret") || strings.Contains(string(encoded), "private-test-secret") {
		t.Fatal("connection JSON exposed credentials")
	}
	events, err := model.Query[models.AuditEvent]().WhereEq("business_id", business.ID).WhereEq("resource_type", "payment_connection").Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 {
		t.Fatalf("got %d audit events, want 2", len(events))
	}
	for _, event := range events {
		if event.ResourceRef != strconv.FormatInt(connection.PaymentConnectionRef, 10) || strings.Contains(event.Changes, "private-test-secret") || strings.Contains(event.Changes, "consumer_secret") {
			t.Fatal("connection audit did not preserve its reference and redact credentials")
		}
	}
}

func TestPaymentSettingsRejectUnauthorizedAndCrossBusinessChanges(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner := client.Create(factories.User)
	business := activateBusiness(t, ctx, owner)
	otherOwner := client.Create(factories.User)
	otherBusiness := activateBusiness(t, ctx, otherOwner)
	staff := client.Create(factories.User)
	addMember(t, ctx, business, staff, "cashier", 0)
	cash := access.PaymentMethodInput{Method: "cash", Label: "Cash", Mode: "manual", IsEnabled: true}
	if err := access.SavePaymentMethod(ctx, staff.ID, business.ID, cash); err == nil {
		t.Fatal("cashier changed payment configuration")
	}
	if err := access.SavePaymentConnection(ctx, otherOwner.ID, otherBusiness.ID, access.PaymentConnectionInput{Provider: "mpesa-daraja", Environment: "test"}); err != nil {
		t.Fatal(err)
	}
	connection, err := model.Query[models.PaymentConnection]().WhereEq("business_id", otherBusiness.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	method := access.PaymentMethodInput{Method: "mpesa", Label: "M-Pesa", Mode: "integrated", PaymentConnectionRef: &connection.PaymentConnectionRef}
	if err := access.SavePaymentMethod(ctx, owner.ID, business.ID, method); err == nil {
		t.Fatal("attached another business's connection")
	}
	method.PaymentConnectionRef = nil
	method.Mode, method.IsEnabled = "manual", true
	if err := access.SavePaymentMethod(ctx, owner.ID, otherBusiness.ID, method); err == nil {
		t.Fatal("owner changed another business's methods")
	}
	client.AssertDatabaseCount("payment_methods", 0)
	if err := access.SavePaymentMethod(ctx, owner.ID, business.ID, method); err != nil {
		t.Fatal(err)
	}
	if err := access.SavePaymentSettings(ctx, owner.ID, business.ID, access.PaymentSettingsInput{DefaultMethod: "card"}); err == nil {
		t.Fatal("selected an unavailable default method")
	}
	client.AssertDatabaseCount("payment_settings", 0)
}

func TestPaymentSettingsHTTPCRUDUsesReferencesAndKeepsSecretsPrivate(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner := client.Create(factories.User)
	business := activateBusiness(t, ctx, owner)
	base := fmt.Sprintf("/businesses/%d/payments", business.ID)
	page := base + "/settings"
	client.Get(page).AssertRedirect("/login")
	client = client.ActingAs(&owner).WithoutRedirects().From(page)
	client.Get(page).AssertOK().AssertInertia("Admin/PaymentSettings").AssertProp("settings", nil)
	cash := map[string]any{"method": "cash", "label": "Cash", "mode": "manual", "is_enabled": true, "display_order": 0}
	client.PostJSON(base+"/methods", cash).AssertStatus(302)
	client.PostJSON(base+"/methods", cash).AssertStatus(422)
	client.PutJSON(page, map[string]any{"default_method": "cash", "allow_split_payments": true, "require_manual_reference": true}).AssertStatus(302)
	method, err := model.Query[models.PaymentMethod]().WhereEq("business_id", business.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	methodURL := fmt.Sprintf("%s/methods/%d", base, method.PaymentMethodRef)
	cash["label"] = "Cash at counter"
	client.PutJSON(methodURL, cash).AssertStatus(302)
	client.DeleteJSON(methodURL).AssertStatus(422)
	client.PostJSON(base+"/connections", map[string]any{"provider": "stripe", "environment": "test", "merchant_ref": "merchant-test", "credentials": map[string]string{"secret_key": "hidden-stripe-secret"}}).AssertStatus(302)
	connection, err := model.Query[models.PaymentConnection]().WhereEq("business_id", business.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	connectionURL := fmt.Sprintf("%s/connections/%d", base, connection.PaymentConnectionRef)
	client.Get(page).AssertOK().AssertInertia("Admin/PaymentSettings").
		AssertProp("methods.0.payment_method_ref", strconv.FormatInt(method.PaymentMethodRef, 10)).
		AssertProp("connections.0.provider", "stripe").AssertPropMissing("connections.0.credentials")
	client.PutJSON(connectionURL, map[string]any{"provider": "stripe", "environment": "live", "merchant_ref": "merchant-live"}).AssertStatus(302)
	client.Post(base+"/connections", url.Values{"provider": {"stripe"}, "environment": {"invalid"}, "credentials[secret_key]": {"never-flash-this"}}).
		AssertRedirectBack().AssertSessionMissingInput("credentials")
	client.PostJSON(base+"/methods", map[string]any{"method": "card", "label": "Card", "mode": "integrated", "is_enabled": false, "payment_connection_ref": strconv.FormatInt(connection.PaymentConnectionRef, 10)}).AssertStatus(302)
	client.DeleteJSON(connectionURL).AssertStatus(422)
	card, err := model.Query[models.PaymentMethod]().WhereEq("business_id", business.ID).WhereEq("method", "card").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	client.DeleteJSON(fmt.Sprintf("%s/methods/%d", base, card.PaymentMethodRef)).AssertStatus(302)
	client.DeleteJSON(connectionURL).AssertStatus(302)
	client.DeleteJSON(page).AssertStatus(302)
	client.DeleteJSON(methodURL).AssertStatus(302)
	client.AssertDatabaseCount("payment_methods", 0).AssertDatabaseCount("payment_connections", 0).AssertDatabaseCount("payment_settings", 0)
	client.AssertDatabaseHas("audit_events", db.Values{"business_id": business.ID, "operation": "payment_connection.deleted", "resource_ref": strconv.FormatInt(connection.PaymentConnectionRef, 10)})
}

func TestPaymentSettingsHTTPRejectsUnauthorizedAndCrossBusinessReferences(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner := client.Create(factories.User)
	business := activateBusiness(t, ctx, owner)
	staff := client.Create(factories.User)
	addMember(t, ctx, business, staff, "cashier", 0)
	base := fmt.Sprintf("/businesses/%d/payments", business.ID)
	cash := map[string]any{"method": "cash", "label": "Cash", "mode": "manual", "is_enabled": true}
	client.ActingAs(&staff).Get(base + "/settings").AssertForbidden()
	client.ActingAs(&staff).PostJSON(base+"/methods", cash).AssertForbidden()
	client = client.ActingAs(&owner).WithoutRedirects()
	client.PostJSON(base+"/methods", cash).AssertStatus(302)
	method, err := model.Query[models.PaymentMethod]().WhereEq("business_id", business.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	otherOwner := client.Create(factories.User)
	otherBusiness := activateBusiness(t, ctx, otherOwner)
	otherBase := fmt.Sprintf("/businesses/%d/payments", otherBusiness.ID)
	client.Get(otherBase + "/settings").AssertNotFound()
	client.ActingAs(&otherOwner).PutJSON(fmt.Sprintf("%s/methods/%d", otherBase, method.PaymentMethodRef), cash).AssertNotFound()
	client.ActingAs(&otherOwner).DeleteJSON(fmt.Sprintf("%s/methods/%d", otherBase, method.PaymentMethodRef)).AssertNotFound()
	client.ActingAs(&owner).PostJSON(base+"/connections", map[string]string{"provider": "unknown", "environment": "test"}).AssertStatus(422)
	client.ActingAs(&owner).PutJSON(base+"/methods/not-a-ref", cash).AssertNotFound()
	client.AssertDatabaseCount("payment_methods", 1).AssertDatabaseCount("payment_connections", 0)
}
