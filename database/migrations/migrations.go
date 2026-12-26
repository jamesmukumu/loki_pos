package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_25_000000_allow_unverified_users", Run: allowUnverifiedUsers},
	{Name: "2026_12_25_160931_plans", Run: plans},
	{Name: "2026_12_26_065624_applications", Run: applications},
	{Name: "2026_12_26_100000_application_progress", Run: applicationProgress},
	{Name: "2026_12_26_110000_businesses", Run: createBusinessTable},
	{Name: "2026_12_26_110001_branches", Run: createBranchTable},
	{Name: "2026_12_26_110002_locations", Run: createLocationTable},
	{Name: "2026_12_26_110003_memberships", Run: createMembershipTable},
	{Name: "2026_12_26_110004_permissions", Run: createPermissionTable},
	{Name: "2026_12_26_110005_roles", Run: createRoleTable},
	{Name: "2026_12_26_110006_role_permissions", Run: createRolePermissionTable},
	{Name: "2026_12_26_110007_role_assignments", Run: createRoleAssignmentTable},
	{Name: "2026_12_26_110008_invitations", Run: createInvitationTable},
	{Name: "2026_12_26_110009_invitation_grants", Run: createInvitationGrantTable},
	{Name: "2026_12_26_110010_approval_policies", Run: createApprovalPolicyTable},
	{Name: "2026_12_26_110011_approvals", Run: createApprovalTable},
	{Name: "2026_12_26_110012_audit_events", Run: createAuditEventTable},
	{Name: "2026_12_26_120000_user_guide_progress", Run: createUserGuideProgressTable},
	{Name: "2026_12_26_120001_action_invitation_indexes", Run: actionInvitationIndex},
	{Name: "2026_12_26_120002_action_location_index", Run: actionLocationIndex},
}
