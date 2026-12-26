package feature_test

import (
	"fmt"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/access"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestProfileViewIsOwnSafeAndAvailableWithoutWorkspace(t *testing.T) {
	client := tests.New(t)
	client.Get("/admin/profile").AssertRedirect("/login")
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	client.ActingAs(&user).Get("/admin/profile?user_id="+strconv.FormatInt(other.ID, 10)).AssertOK().AssertInertia("Admin/Profile").AssertProp("profile.id", strconv.FormatInt(user.ID, 10)).AssertProp("profile.email", user.Email).AssertProp("can_edit_profile", false).AssertPropMissing("profile.password").AssertPropMissing("profile.remember_token").AssertPropMissing("profile.is_admin")
	client.ActingAs(&user).Delete("/admin/profile").AssertStatus(405)
}

func TestProfileOwnerCanUpdateOnlyAllowedOwnFields(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	business := activateBusiness(t, client.Context(), owner)
	other := client.Create(factories.User)
	url := fmt.Sprintf("/businesses/%d/profile", business.ID)
	client.ActingAs(&owner).Get("/admin/profile").AssertOK().AssertInertia("Admin/Profile").AssertProp("can_edit_profile", true)
	client.ActingAs(&owner).PutJSON(url, map[string]any{"name": "Updated Owner Name", "phone_number": "+254799001122", "email": "change@example.test", "password": "injected-password", "is_admin": true, "id": other.ID, "user_id": other.ID}).AssertRedirect("/admin/profile")
	client.AssertDatabaseHas("users", db.Values{"id": owner.ID, "name": "Updated Owner Name", "phone_number": "+254799001122", "email": owner.Email, "password": owner.Password, "is_admin": false})
	client.AssertDatabaseHas("users", db.Values{"id": other.ID, "name": other.Name, "phone_number": other.PhoneNumber})
	client.AssertDatabaseHas("audit_events", db.Values{"business_id": business.ID, "operation": "profile.updated", "resource_type": "user", "resource_ref": strconv.FormatInt(owner.ID, 10)})
	updatedOwner, err := model.Find[models.User](client.Context(), owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&updatedOwner).Get("/admin/profile").AssertOK().AssertInertia("Admin/Profile").AssertProp("profile.name", "Updated Owner Name").AssertProp("auth.user.name", "Updated Owner Name")
	client.ActingAs(&owner).PutJSON(url, map[string]string{"name": "Updated Owner Name", "phone_number": "+254799001122"}).AssertRedirect("/admin/profile")
	client.AssertDatabaseCount("audit_events", 2)
	client.ActingAs(&owner).PutJSON(url, map[string]string{"name": other.Name, "phone_number": "+254799001133"}).AssertStatus(422)
	client.ActingAs(&owner).PutJSON(url, map[string]string{"name": "Still Unique Owner", "phone_number": other.PhoneNumber}).AssertStatus(422)
	client.ActingAs(&owner).PutJSON(url, map[string]string{"name": "", "phone_number": ""}).AssertStatus(422)
}

func TestProfileEditsRequireOwnerAndSpecialPermission(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	business := activateBusiness(t, client.Context(), owner)
	staff := client.Create(factories.User)
	member := addMember(t, client.Context(), business, staff, "administrator", 0)
	url := fmt.Sprintf("/businesses/%d/profile", business.ID)
	form := map[string]string{"name": "Unauthorized Change", "phone_number": "+254799002222"}
	client.ActingAs(&staff).Get("/admin/profile").AssertOK().AssertInertia("Admin/Profile").AssertProp("can_edit_profile", false)
	client.ActingAs(&staff).PutJSON(url, form).AssertForbidden()
	admin := roleFor(t, client.Context(), business.ID, "administrator")
	count, err := model.Query[models.RolePermission]().WhereEq("role_id", admin.ID).WhereEq("permission_key", "profile.update").Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatal("administrator received owner-only permission")
	}
	// Even an erroneous database grant cannot turn a non-owner into a profile editor.
	if err := model.Create(client.Context(), &models.RolePermission{BusinessID: business.ID, RoleID: admin.ID, PermissionKey: "profile.update"}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&staff).PutJSON(url, form).AssertForbidden()
	if _, err := model.Query[models.RolePermission]().WhereEq("role_id", admin.ID).WhereEq("permission_key", "profile.update").Delete(client.Context()); err != nil {
		t.Fatal(err)
	}
	ownerRole := roleFor(t, client.Context(), business.ID, "owner")
	if _, err := model.Query[models.RolePermission]().WhereEq("role_id", ownerRole.ID).WhereEq("permission_key", "profile.update").Delete(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&owner).Get("/admin/profile").AssertOK().AssertInertia("Admin/Profile").AssertProp("can_edit_profile", false)
	client.ActingAs(&owner).PutJSON(url, form).AssertForbidden()
	if err := model.Create(client.Context(), &models.RolePermission{BusinessID: business.ID, RoleID: ownerRole.ID, PermissionKey: "profile.update"}); err != nil {
		t.Fatal(err)
	}
	if err := access.SaveRole(client.Context(), owner.ID, business.ID, 0, access.RoleInput{Name: "Delegated editor", Permissions: []string{"profile.update"}}); err == nil {
		t.Fatal("profile edit delegated to custom role")
	}
	if err := access.TransferOwnership(client.Context(), owner.ID, business.ID, member.ID, "Ownership handed over"); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&owner).PutJSON(url, form).AssertForbidden()
	client.ActingAs(&staff).Get("/admin/profile").AssertOK().AssertInertia("Admin/Profile").AssertProp("can_edit_profile", true)
	if _, err := db.Table("memberships").WhereEq("id", member.ID).Update(client.Context(), db.Values{"status": "suspended"}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&staff).PutJSON(url, form).AssertNotFound()
}

func TestProfileUsesSelectedBusinessAndRejectsOtherTenants(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	business := activateBusiness(t, client.Context(), owner)
	otherOwner := client.Create(factories.User)
	otherBusiness := activateBusiness(t, client.Context(), otherOwner)
	addMember(t, client.Context(), otherBusiness, owner, "stock-clerk", 0)
	client.ActingAs(&owner).PutJSON("/business-context", map[string]string{"business_id": strconv.FormatInt(otherBusiness.ID, 10)}).AssertRedirect("/admin")
	client.ActingAs(&owner).Get("/admin/profile").AssertOK().AssertInertia("Admin/Profile").AssertProp("can_edit_profile", false).AssertProp("workspace.business.id", strconv.FormatInt(otherBusiness.ID, 10))
	client.ActingAs(&otherOwner).PutJSON(fmt.Sprintf("/businesses/%d/profile", business.ID), map[string]string{"name": "Invalid Owner", "phone_number": "+254799003333"}).AssertNotFound()
}
