export type Business = {
    id: string;
    name: string;
    currency: string;
    timezone: string;
    entitlement_status: string;
    authz_revision: string;
};
export type Branch = { id: string; name: string; code: string; timezone: string; status: string };
export type Grant = { key: string; branch_id: string };
export type Assignment = {
    id?: string;
    membership_id?: string;
    invitation_id?: string;
    role_id: string;
    branch_id: string;
};
export type Role = { id: string; name: string; key: string; is_owner: boolean; revision: string };
export type Workspace = {
    business: Business;
    membership: { id: string; user_id: string; status: string; authz_revision: string };
    grants: Grant[];
    branches: Branch[];
    owner: boolean;
};

export function can(workspace: Workspace | undefined, permission: string, branch?: string) {
    return (
        workspace?.grants.some(
            (grant) =>
                grant.key === permission &&
                (grant.branch_id === '0' || (branch !== undefined && grant.branch_id === branch)),
        ) ?? false
    );
}
export function canAny(workspace: Workspace | undefined, permission: string) {
    return (
        can(workspace, permission) ||
        workspace?.branches.some((branch) => can(workspace, permission, branch.id)) ||
        false
    );
}
