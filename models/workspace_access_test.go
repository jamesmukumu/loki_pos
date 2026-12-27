package models

import "testing"

func TestWorkspaceScopeAndInactiveMembership(t *testing.T) {
	access := WorkspaceAccess{Business: Business{ID: 1, Status: "active"}, Membership: Membership{Status: "active"}, Branches: []Branch{{ID: 11, Status: "active"}, {ID: 12, Status: "active"}, {ID: 13, Status: "archived"}}, Grants: []PermissionGrant{{Key: "inventory.view", BranchID: 11}, {Key: "business.view", BranchID: 0}, {Key: "counts.enter", BranchID: 13}}, Owner: true}
	if !access.Can("inventory.view", 11) || access.Can("inventory.view", 12) || access.Can("inventory.view", 0) {
		t.Fatal("branch grant leaked authority")
	}
	if access.Can("roles.manage", 0) {
		t.Fatal("owner flag bypassed the permission catalogue")
	}
	if access.Can("counts.enter", 13) {
		t.Fatal("archived branch retained operational access")
	}
	access.Membership.Status = "suspended"
	if access.Can("business.view", 0) || access.CanAny("inventory.view") {
		t.Fatal("suspended membership retained permissions")
	}
}

func TestWorkspaceVisibilityDoesNotExposeUnassignedBranches(t *testing.T) {
	access := WorkspaceAccess{Business: Business{ID: 1, Status: "active"}, Membership: Membership{Status: "active"}, Branches: []Branch{{ID: 11, Status: "active"}, {ID: 12, Status: "active"}}, Grants: []PermissionGrant{{Key: "inventory.view", BranchID: 11}}}
	if visible := access.Visible(); len(visible.Branches) != 1 || visible.Branches[0].ID != 11 {
		t.Fatal("unassigned branches exposed")
	}
	access.Grants = append(access.Grants, PermissionGrant{Key: "inventory.view_other_branches", BranchID: 11})
	if len(access.Visible().Branches) != 2 {
		t.Fatal("limited cross-branch availability scope missing")
	}
	if access.Can("inventory.cost.view", 12) {
		t.Fatal("availability visibility exposed branch costs")
	}
}
