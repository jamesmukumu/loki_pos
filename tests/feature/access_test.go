package feature_test

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/access"
	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/services"
	"app/tests"
)

func activateBusiness(t *testing.T, ctx context.Context, user models.User) models.Business {
	t.Helper()
	application := models.Application{UserID: user.ID, InstitutionName: user.Name, InstitutionEmail: user.Email, InstitutionPrimaryPhone: user.PhoneNumber, IsApplicationComplete: true, CompletedStep: 3, Revision: 1, ApplicationRef: services.From(ctx).Snowflake.Generate().Int64()}
	if err := model.Create(ctx, &application); err != nil {
		t.Fatal(err)
	}
	business, err := access.Activate(ctx, user.ID, access.Activation{Name: user.Name, Currency: "KES", Timezone: "Africa/Nairobi", BranchName: "Main Branch"})
	if err != nil {
		t.Fatal(err)
	}
	return business
}
func roleFor(t *testing.T, ctx context.Context, businessID int64, key string) models.Role {
	t.Helper()
	role, err := model.Query[models.Role]().WhereEq("business_id", businessID).WhereEq("key", key).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return role
}
func memberFor(t *testing.T, ctx context.Context, businessID, userID int64) models.Membership {
	t.Helper()
	member, err := model.Query[models.Membership]().WhereEq("business_id", businessID).WhereEq("user_id", userID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return member
}
func addMember(t *testing.T, ctx context.Context, business models.Business, user models.User, key string, branchID int64) models.Membership {
	t.Helper()
	member := models.Membership{ID: services.From(ctx).Snowflake.Generate().Int64(), BusinessID: business.ID, UserID: user.ID, Status: "active", AuthzRevision: 1}
	if err := model.Create(ctx, &member); err != nil {
		t.Fatal(err)
	}
	assignment := models.RoleAssignment{ID: services.From(ctx).Snowflake.Generate().Int64(), BusinessID: business.ID, MembershipID: member.ID, RoleID: roleFor(t, ctx, business.ID, key).ID, BranchID: branchID}
	if err := model.Create(ctx, &assignment); err != nil {
		t.Fatal(err)
	}
	return member
}

func TestBatch1ActivationIsIdempotentAndTenantScoped(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	business := activateBusiness(t, client.Context(), owner)
	duplicate, err := access.Activate(client.Context(), owner.ID, access.Activation{Name: "Different", Currency: "USD", Timezone: "UTC", BranchName: "Other"})
	if err != nil {
		t.Fatal(err)
	}
	if duplicate.ID != business.ID {
		t.Fatal("activation duplicated business")
	}
	client.AssertDatabaseCount("businesses", 1).AssertDatabaseCount("branches", 1).AssertDatabaseCount("locations", 1).AssertDatabaseCount("memberships", 1)
	client.ActingAs(&owner).Get(fmt.Sprintf("/businesses/%d/access/staff", business.ID)).AssertOK().AssertInertia("Admin/Access")
	outsider := client.Create(factories.User)
	client.ActingAs(&outsider).Get(fmt.Sprintf("/businesses/%d/access/staff", business.ID)).AssertNotFound()
	client.ActingAs(&outsider).Put(fmt.Sprintf("/businesses/%d/settings", business.ID), url.Values{"name": {"Intruder"}, "timezone": {"UTC"}}).AssertNotFound()
	client.AssertDatabaseHas("businesses", db.Values{"id": business.ID, "name": owner.Name})
}

func TestBatch1RoleAndMembershipGuards(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	business := activateBusiness(t, client.Context(), owner)
	staff := client.Create(factories.User)
	member := addMember(t, client.Context(), business, staff, "stock-clerk", 0)
	actor, err := models.LoadWorkspaceAccess(client.Context(), staff.ID, business.ID)
	if err != nil {
		t.Fatal(err)
	}
	if actor.Can("roles.manage", 0) || actor.Can("inventory.cost.view", 0) || !actor.Can("counts.enter", 0) {
		t.Fatal("incorrect stock clerk grants")
	}
	client.ActingAs(&staff).PostJSON(fmt.Sprintf("/businesses/%d/roles", business.ID), map[string]any{"name": "Elevated", "permissions": []string{"staff.manage"}, "revision": 0}).AssertForbidden()
	form := access.MemberInput{Status: "suspended", Revision: member.AuthzRevision, Reason: "Access suspended by owner", Grants: []access.AssignmentInput{{RoleID: roleFor(t, client.Context(), business.ID, "stock-clerk").ID}}}
	if err := access.SaveMember(client.Context(), owner.ID, business.ID, member.ID, form); err != nil {
		t.Fatal(err)
	}
	if _, err := models.LoadWorkspaceAccess(client.Context(), staff.ID, business.ID); err == nil {
		t.Fatal("suspended member retained access")
	}
	ownerMember := memberFor(t, client.Context(), business.ID, owner.ID)
	if err := access.SaveMember(client.Context(), owner.ID, business.ID, ownerMember.ID, access.MemberInput{Status: "removed", Revision: 1, Reason: "Attempt self removal"}); err == nil {
		t.Fatal("owner removed themselves")
	}
}

func TestBatch1BranchScopeAndImmediateRoleRevision(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	business := activateBusiness(t, client.Context(), owner)
	if err := access.SaveBranch(client.Context(), owner.ID, business.ID, 0, access.BranchInput{Name: "Second", Code: "SECOND", Timezone: "Africa/Nairobi", Status: "active"}); err != nil {
		t.Fatal(err)
	}
	branches, err := model.Query[models.Branch]().WhereEq("business_id", business.ID).OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	user := client.Create(factories.User)
	addMember(t, client.Context(), business, user, "stock-clerk", branches[0].ID)
	actor, err := models.LoadWorkspaceAccess(client.Context(), user.ID, business.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !actor.Can("inventory.view", branches[0].ID) || actor.Can("inventory.view", branches[1].ID) || actor.Can("inventory.view", 0) {
		t.Fatal("branch assignment leaked scope")
	}
	client.ActingAs(&user).PutJSON("/business-context", map[string]string{"business_id": strconv.FormatInt(business.ID, 10), "branch_id": strconv.FormatInt(branches[0].ID, 10)}).AssertRedirect("/admin")
	client.ActingAs(&user).Get("/admin").AssertOK().AssertInertia("Admin/InventoryWorkspace").AssertProp("active_branch_id", strconv.FormatInt(branches[0].ID, 10))
	client.ActingAs(&user).PutJSON("/business-context", map[string]string{"business_id": strconv.FormatInt(business.ID, 10), "branch_id": strconv.FormatInt(branches[1].ID, 10)}).AssertNotFound()
	role := roleFor(t, client.Context(), business.ID, "stock-clerk")
	if err := access.SaveRole(client.Context(), owner.ID, business.ID, role.ID, access.RoleInput{Name: role.Name, Revision: role.Revision, Permissions: []string{"business.view"}}); err != nil {
		t.Fatal(err)
	}
	updated, err := models.LoadWorkspaceAccess(client.Context(), user.ID, business.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Can("inventory.view", branches[0].ID) || updated.Business.AuthzRevision <= actor.Business.AuthzRevision {
		t.Fatal("permission revocation not visible")
	}
}

func TestBatch1InvitationResendAcceptanceAndReplay(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)
	owner := client.Create(factories.User)
	business := activateBusiness(t, client.Context(), owner)
	invitee := client.Create(factories.User)
	role := roleFor(t, client.Context(), business.ID, "cashier")
	input := access.InvitationInput{Email: invitee.Email, Grants: []access.AssignmentInput{{RoleID: role.ID}}}
	if err := access.Invite(client.Context(), owner.ID, business.ID, 0, input); err != nil {
		t.Fatal(err)
	}
	var first jobs.SendWorkspaceInvitation
	queued.AssertPushed(func(job queuetest.Job[jobs.SendWorkspaceInvitation]) bool {
		first = job.Job
		return first.InvitationID > 0
	})
	oldToken, err := crypt.DecryptString(client.Context(), first.EncryptedToken)
	if err != nil {
		t.Fatal(err)
	}
	if err := access.Invite(client.Context(), owner.ID, business.ID, first.InvitationID, input); err != nil {
		t.Fatal(err)
	}
	if _, err := access.FindInvitation(client.Context(), oldToken); err == nil {
		t.Fatal("resent invitation retained old token")
	}
	var latest jobs.SendWorkspaceInvitation
	queued.AssertPushed(func(job queuetest.Job[jobs.SendWorkspaceInvitation]) bool {
		token, err := crypt.DecryptString(client.Context(), job.Job.EncryptedToken)
		if err == nil && token != oldToken {
			latest = job.Job
			return true
		}
		return false
	})
	token, err := crypt.DecryptString(client.Context(), latest.EncryptedToken)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := access.AcceptInvitation(client.Context(), owner.ID, token, access.AcceptanceInput{}); err == nil {
		t.Fatal("wrong account accepted invitation")
	}
	_, member, err := access.AcceptInvitation(client.Context(), invitee.ID, token, access.AcceptanceInput{})
	if err != nil {
		t.Fatal(err)
	}
	if member.UserID != invitee.ID {
		t.Fatal("incorrect membership user")
	}
	if _, _, err := access.AcceptInvitation(client.Context(), invitee.ID, token, access.AcceptanceInput{}); err == nil {
		t.Fatal("invitation accepted twice")
	}
	client.AssertDatabaseHas("invitations", db.Values{"id": latest.InvitationID, "status": "accepted"})
	client.Post("/login", url.Values{"email": {invitee.Email}, "password": {"password"}}).AssertRedirect("/admin")
}

func TestBatch1InvitationExpiryAndCancellation(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)
	owner := client.Create(factories.User)
	business := activateBusiness(t, client.Context(), owner)
	role := roleFor(t, client.Context(), business.ID, "cashier")
	if err := access.Invite(client.Context(), owner.ID, business.ID, 0, access.InvitationInput{Email: "newstaff@example.test", Grants: []access.AssignmentInput{{RoleID: role.ID}}}); err != nil {
		t.Fatal(err)
	}
	var job jobs.SendWorkspaceInvitation
	queued.AssertPushed(func(item queuetest.Job[jobs.SendWorkspaceInvitation]) bool { job = item.Job; return true })
	token, err := crypt.DecryptString(client.Context(), job.EncryptedToken)
	if err != nil {
		t.Fatal(err)
	}
	client.Travel(49 * time.Hour)
	if _, err := access.FindInvitation(client.Context(), token); err == nil {
		t.Fatal("expired invitation remained valid")
	}
	if err := access.CancelInvitation(client.Context(), owner.ID, business.ID, job.InvitationID); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("invitations", db.Values{"id": job.InvitationID, "status": "cancelled"})
}

func TestBatch1NewInviteeJoinsWithoutBusinessApplication(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)
	owner := client.Create(factories.User)
	business := activateBusiness(t, client.Context(), owner)
	role := roleFor(t, client.Context(), business.ID, "cashier")
	if err := access.Invite(client.Context(), owner.ID, business.ID, 0, access.InvitationInput{Email: "invited.employee@example.test", Grants: []access.AssignmentInput{{RoleID: role.ID}}}); err != nil {
		t.Fatal(err)
	}
	var job jobs.SendWorkspaceInvitation
	queued.AssertPushed(func(item queuetest.Job[jobs.SendWorkspaceInvitation]) bool { job = item.Job; return true })
	token, err := crypt.DecryptString(client.Context(), job.EncryptedToken)
	if err != nil {
		t.Fatal(err)
	}
	client.Get("/invitations/" + token).AssertOK().AssertInertia("Admin/Invitation")
	client.Post("/invitations/"+token+"/acceptance", url.Values{"name": {"Invited Employee"}, "phone": {"+254700001234"}, "password": {"safe-password"}, "password_confirmation": {"safe-password"}}).AssertRedirect("/admin").AssertAuthenticated()
	client.AssertDatabaseCount("applications", 1).AssertDatabaseCount("memberships", 2)
	client.AssertDatabaseHas("users", db.Values{"email": "invited.employee@example.test", "is_admin": false})
}

func TestBatch1OwnershipTransferAndIndependentApproval(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	business := activateBusiness(t, client.Context(), owner)
	next := client.Create(factories.User)
	member := addMember(t, client.Context(), business, next, "administrator", 0)
	if err := access.RequestApproval(client.Context(), owner.ID, business.ID, access.ApprovalInput{Operation: "adjustments.approve", DocumentRef: "ADJ-" + strconv.FormatInt(services.From(client.Context()).Snowflake.Generate().Int64(), 10), DocumentRevision: 1, AmountMinor: 100, Reason: "Review recorded adjustment"}); err != nil {
		t.Fatal(err)
	}
	approval, err := model.Query[models.Approval]().WhereEq("business_id", business.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := access.DecideApproval(client.Context(), owner.ID, business.ID, approval.ID, access.DecisionInput{Status: "approved", Reason: "Attempt own approval"}); err == nil {
		t.Fatal("self approval succeeded")
	}
	if err := access.DecideApproval(client.Context(), next.ID, business.ID, approval.ID, access.DecisionInput{Status: "approved", Reason: "Independent review completed"}); err != nil {
		t.Fatal(err)
	}
	if err := access.TransferOwnership(client.Context(), owner.ID, business.ID, member.ID, "Owner succession"); err != nil {
		t.Fatal(err)
	}
	oldAccess, err := models.LoadWorkspaceAccess(client.Context(), owner.ID, business.ID)
	if err != nil {
		t.Fatal(err)
	}
	newAccess, err := models.LoadWorkspaceAccess(client.Context(), next.ID, business.ID)
	if err != nil {
		t.Fatal(err)
	}
	if oldAccess.Owner || !newAccess.Owner {
		t.Fatal("ownership transfer failed")
	}
	client.AssertDatabaseHas("approvals", db.Values{"id": approval.ID, "status": "approved"})
	if _, err := access.LoadDirectory(client.Context(), business.ID, "", "", 1); err != nil {
		t.Fatal(err)
	}
}
