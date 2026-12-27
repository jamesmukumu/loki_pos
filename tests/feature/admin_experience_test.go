package feature_test

import (
	"fmt"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/access"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAdminActionsAreScopedDeduplicatedAndResolve(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	business := activateBusiness(t, client.Context(), owner)
	staff := client.Create(factories.User)
	member := addMember(t, client.Context(), business, staff, "administrator", 0)
	actor, err := models.LoadWorkspaceAccess(client.Context(), owner.ID, business.ID)
	if err != nil {
		t.Fatal(err)
	}
	now := date.Now(client.Context())
	for i, status := range []string{"failed", "blocked", "sent"} {
		item := models.Invitation{BusinessID: business.ID, InvitedBy: actor.Membership.ID, Email: fmt.Sprintf("invite%d@example.test", i), TokenDigest: fmt.Sprintf("%064d", i+1), Status: "pending", DeliveryStatus: status, ExpiresAt: now.Add(time.Hour)}
		if i == 1 {
			item.ExpiresAt = now
		}
		if err := model.Create(client.Context(), &item); err != nil {
			t.Fatal(err)
		}
	}
	if err := access.RequestApproval(client.Context(), staff.ID, business.ID, access.ApprovalInput{Operation: "adjustments.approve", DocumentRef: "REVIEW-1", DocumentRevision: 1, AmountMinor: 10, Reason: "Independent review required"}); err != nil {
		t.Fatal(err)
	}
	if err := access.RequestApproval(client.Context(), owner.ID, business.ID, access.ApprovalInput{Operation: "adjustments.approve", DocumentRef: "OWN-1", DocumentRevision: 1, AmountMinor: 10, Reason: "Another member must review"}); err != nil {
		t.Fatal(err)
	}
	url := fmt.Sprintf("/businesses/%d/action-summary", business.ID)
	client.ActingAs(&owner).GetJSON(url).AssertOK().AssertJSONPath("summary.total", 3).AssertJSONPath("summary.counts.invitations", 2).AssertJSONCount("summary.items", 3).AssertJSONPath("summary.items.0.title", "Invitation delivery needs attention").AssertJSONPath("summary.items.1.title", "Invitation has expired").AssertJSONPath("summary.items.2.description", "adjustments · approve · REVIEW-1").AssertJSONPath("guide_progress.status", "new")
	summary, err := access.LoadActions(client.Context(), actor, 0, 2, 2, "")
	if err != nil {
		t.Fatal(err)
	}
	if summary.Total != 3 || len(summary.Items) != 1 || summary.Items[0].Category != "approvals" || summary.HasMore {
		t.Fatalf("incorrect pagination: %+v", summary)
	}
	approval, err := model.Query[models.Approval]().WhereEq("business_id", business.ID).WhereEq("requested_by", member.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := access.DecideApproval(client.Context(), owner.ID, business.ID, approval.ID, access.DecisionInput{Status: "approved", Reason: "Reviewed independently"}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&owner).GetJSON(url).AssertOK().AssertJSONPath("summary.total", 2)
	outsider := client.Create(factories.User)
	client.ActingAs(&outsider).GetJSON(url).AssertNotFound()
	client.ActingAs(&staff).Get(fmt.Sprintf("/businesses/%d/actions?category=unknown", business.ID)).AssertStatus(422)
}

func TestAdminActionsRespectBranchAndPolicyRevisions(t *testing.T) {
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
	manager := client.Create(factories.User)
	addMember(t, client.Context(), business, manager, "branch-manager", branches[0].ID)
	for i, branch := range branches {
		if err := access.RequestApproval(client.Context(), owner.ID, business.ID, access.ApprovalInput{Operation: "adjustments.approve", BranchID: branch.ID, DocumentRef: fmt.Sprintf("BRANCH-%d", i), DocumentRevision: 1, AmountMinor: 10, Reason: "Branch adjustment review"}); err != nil {
			t.Fatal(err)
		}
	}
	url := fmt.Sprintf("/businesses/%d/action-summary", business.ID)
	client.ActingAs(&manager).GetJSON(url).AssertOK().AssertJSONPath("summary.total", 1).AssertJSONPath("summary.items.0.branch_id", strconv.FormatInt(branches[0].ID, 10))
	client.ActingAs(&owner).PutJSON("/business-context", map[string]string{"business_id": strconv.FormatInt(business.ID, 10), "branch_id": strconv.FormatInt(branches[1].ID, 10)}).AssertRedirect("/admin")
	client.ActingAs(&owner).GetJSON(url).AssertOK().AssertJSONPath("summary.total", 1).AssertJSONPath("summary.items.0.category", "setup")
	if err := access.SaveLocation(client.Context(), owner.ID, business.ID, 0, access.LocationInput{Name: "Main store", Code: "MAIN", BranchID: branches[1].ID, Kind: "store", Status: "active"}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&owner).GetJSON(url).AssertOK().AssertJSONPath("summary.total", 0)
	policy, err := model.Query[models.ApprovalPolicy]().WhereEq("business_id", business.ID).WhereEq("operation", "adjustments.approve").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := access.SaveApprovalPolicy(client.Context(), owner.ID, business.ID, policy.ID, access.PolicyInput{Revision: policy.Revision, ThresholdMinor: 50}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&manager).GetJSON(url).AssertOK().AssertJSONPath("summary.total", 0)
}

func TestWelcomeGuidePersistsPerUserAndWorkspace(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	business := activateBusiness(t, client.Context(), owner)
	url := fmt.Sprintf("/businesses/%d/guide-progress/workspace-welcome", business.ID)
	form := map[string]any{"version": 1, "step_key": "context", "status": "in_progress"}
	client.ActingAs(&owner).PutJSON(url, form).AssertOK().AssertJSONPath("saved", true)
	form["status"] = "skipped"
	client.ActingAs(&owner).PutJSON(url, form).AssertOK()
	client.AssertDatabaseCount("user_guide_progresses", 1).AssertDatabaseHas("user_guide_progresses", db.Values{"business_id": business.ID, "user_id": owner.ID, "status": "skipped", "step_key": "context"})
	client.ActingAs(&owner).GetJSON(fmt.Sprintf("/businesses/%d/action-summary", business.ID)).AssertOK().AssertJSONPath("guide_progress.status", "skipped")
	staff := client.Create(factories.User)
	addMember(t, client.Context(), business, staff, "stock-clerk", 0)
	client.ActingAs(&staff).GetJSON(fmt.Sprintf("/businesses/%d/action-summary", business.ID)).AssertOK().AssertJSONPath("guide_progress.status", "new")
	form["step_key"] = "team"
	client.ActingAs(&staff).PutJSON(url, form).AssertStatus(422)
	form["step_key"] = "actions"
	form["status"] = "completed"
	client.ActingAs(&staff).PutJSON(url, form).AssertOK()
	form["version"] = 2
	client.ActingAs(&owner).PutJSON(url, form).AssertStatus(422)
	other := client.Create(factories.User)
	otherBusiness := activateBusiness(t, client.Context(), other)
	client.ActingAs(&owner).PutJSON(fmt.Sprintf("/businesses/%d/guide-progress/workspace-welcome", otherBusiness.ID), form).AssertNotFound()
	client.ActingAs(&owner).GetJSON(fmt.Sprintf("/businesses/%d/action-summary", otherBusiness.ID)).AssertNotFound()
}

func TestAdminActionsOfferSetupWithoutWorkspace(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.ActingAs(&user).Get("/admin/actions").AssertOK().AssertInertia("Admin/Actions").AssertProp("action_summary.total", 1).AssertProp("action_summary.items.0.href", "/applications")
	client.ActingAs(&user).Get("/admin/actions?category=approvals").AssertOK().AssertInertia("Admin/Actions").AssertProp("action_summary.total", 0)
}

func TestDashboardWalkthroughHasSeparatePermissionScopedProgress(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	business := activateBusiness(t, client.Context(), owner)
	url := fmt.Sprintf("/businesses/%d/guide-progress/admin-dashboard", business.ID)
	summary := fmt.Sprintf("/businesses/%d/action-summary", business.ID)
	client.ActingAs(&owner).GetJSON(summary).AssertOK().AssertJSONPath("dashboard_guide_progress.status", "new").AssertJSONPath("dashboard_guide_progress.step_key", "overview")
	form := map[string]any{"version": 1, "step_key": "branches", "status": "in_progress"}
	client.ActingAs(&owner).PutJSON(url, form).AssertOK()
	client.ActingAs(&owner).GetJSON(summary).AssertOK().AssertJSONPath("dashboard_guide_progress.step_key", "branches").AssertJSONPath("guide_progress.status", "new")
	staff := client.Create(factories.User)
	addMember(t, client.Context(), business, staff, "stock-clerk", 0)
	for _, step := range []string{"branches", "roles", "ownership", "approval-policies", "not-a-step"} {
		form["step_key"] = step
		client.ActingAs(&staff).PutJSON(url, form).AssertStatus(422)
	}
	form["step_key"] = "stock-control"
	client.ActingAs(&staff).PutJSON(url, form).AssertOK()
	form["status"] = "skipped"
	client.ActingAs(&staff).PutJSON(url, form).AssertOK()
	client.AssertDatabaseHas("user_guide_progresses", db.Values{"business_id": business.ID, "user_id": staff.ID, "guide_key": "admin-dashboard", "status": "skipped"})
	client.ActingAs(&owner).GetJSON(summary).AssertOK().AssertJSONPath("dashboard_guide_progress.status", "in_progress")
	client.ActingAs(&owner).PutJSON(fmt.Sprintf("/businesses/%d/guide-progress/unknown", business.ID), form).AssertNotFound()
}
