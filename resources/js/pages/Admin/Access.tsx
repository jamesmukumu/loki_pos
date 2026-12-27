import { Link, router, useForm } from '@inertiajs/react';
import { Dialog } from 'primereact/dialog';
import { useState, type FormEvent, type ReactNode } from 'react';
import AdminLayout from '../../layouts/AdminLayout';
import ConfirmationDialog from '../../components/ConfirmationDialog';
import { type Assignment, type Branch, type Business, type Role, type Workspace } from '../../types/workspace';

type Member = { id: string; user_id: string; name: string; email: string; status: string; authz_revision: string };
type RolePermission = { role_id: string; permission_key: string };
type Invitation = { id: string; email: string; status: string; delivery_status: string; expires_at: string };
type Location = { id: string; name: string; code: string; branch_id: string; kind: string; status: string };
type Policy = { id: string; operation: string; threshold_minor: string; revision: string };
type Approval = {
    id: string;
    operation: string;
    document_ref: string;
    document_revision: string;
    requested_by: string;
    status: string;
    branch_id: string;
    reason: string;
};
type Audit = {
    id: string;
    operation: string;
    actor_id: string;
    resource_type: string;
    resource_ref: string;
    reason: string;
    changes: string;
    created_at: string;
};
type Props = {
    section: string;
    workspace: Workspace;
    businesses: Business[];
    filters: { search?: string; status?: string; page: number; record?: string; branch?: string };
    has_more?: boolean;
    permission_keys: string[];
    directory?: {
        members: Member[];
        roles: Role[];
        role_permissions: RolePermission[];
        assignments: Assignment[];
        branches: Branch[];
    };
    roles?: Role[];
    role_permissions?: RolePermission[];
    invitations?: Invitation[];
    invitation_grants?: Assignment[];
    branches?: Branch[];
    locations?: Location[];
    policies?: Policy[];
    approvals?: Approval[];
    audit_events?: Audit[];
    status?: string;
};
type Mode = 'invite' | 'resend' | 'member' | 'role' | 'branch' | 'location' | 'policy' | 'decision' | 'ownership';
type Editor = { mode: Mode; id?: string; title: string };
type EditorData = {
    name: string;
    email: string;
    code: string;
    timezone: string;
    status: string;
    kind: string;
    branch_id: string;
    revision: number;
    reason: string;
    grants: Assignment[];
    permissions: string[];
    threshold_minor: string;
    membership_id: string;
};
const titles: Record<string, string> = {
    staff: 'Staff',
    invitations: 'Invitations',
    roles: 'Roles & Permissions',
    approvals: 'Approvals',
    audit: 'Audit',
    business: 'Business Settings',
    branches: 'Branches',
    locations: 'Locations',
};

function Table({ headers, rows }: { headers: string[]; rows: ReactNode[][] }) {
    return (
        <div className="admin-table-scroll" role="region" aria-label="Workspace records" tabIndex={0}>
            <table className="admin-table">
                <thead>
                    <tr>
                        {headers.map((header) => (
                            <th key={header} scope="col">
                                {header}
                            </th>
                        ))}
                    </tr>
                </thead>
                <tbody>
                    {rows.map((row, index) => (
                        <tr key={index}>
                            {row.map((cell, column) => (
                                <td key={column}>{cell}</td>
                            ))}
                        </tr>
                    ))}
                </tbody>
            </table>
            {rows.length === 0 && (
                <div className="admin-empty">
                    <i className="pi pi-inbox" aria-hidden="true" />
                    <h3>No records yet</h3>
                    <p>Records will appear here as your team starts working.</p>
                </div>
            )}
        </div>
    );
}
function Status({ value }: { value: string }) {
    return (
        <span
            className={`admin-badge${['active', 'accepted', 'approved', 'sent'].includes(value) ? ' is-good' : ['suspended', 'removed', 'rejected', 'failed'].includes(value) ? ' is-danger' : ''}`}
        >
            <span />
            {value}
        </span>
    );
}
function Field({ label, children }: { label: string; children: ReactNode }) {
    return (
        <label className="admin-field">
            <span>{label}</span>
            {children}
        </label>
    );
}
const blank: EditorData = {
    name: '',
    email: '',
    code: '',
    timezone: 'Africa/Nairobi',
    status: 'active',
    kind: 'store',
    branch_id: '',
    revision: 1,
    reason: '',
    grants: [],
    permissions: [],
    threshold_minor: '0',
    membership_id: '',
};

export default function Access(props: Props) {
    return <AccessWorkspace key={props.workspace.business.id} {...props} />;
}
function AccessWorkspace(props: Props) {
    const [cancelTarget, setCancelTarget] = useState<Invitation | null>(null);
    const cancelForm = useForm({});
    const { section, workspace, filters } = props;
    const base = `/businesses/${workspace.business.id}`;
    const roles = props.directory?.roles ?? props.roles ?? [];
    const rolePermissions = props.directory?.role_permissions ?? props.role_permissions ?? [];
    const branches = props.directory?.branches ?? props.branches ?? workspace.branches ?? [];
    const members = props.directory?.members ?? [];
    const [search, setSearch] = useState(filters.search ?? '');
    const [status, setStatus] = useState(filters.status ?? '');
    const [editor, setEditor] = useState<Editor | null>(null);
    const form = useForm<EditorData>(blank);
    const business = useForm({ name: workspace.business.name, timezone: workspace.business.timezone });
    const [audit, setAudit] = useState<Audit | null>(null);
    function open(mode: Mode, title: string, data: Partial<EditorData> = {}, id?: string) {
        form.clearErrors();
        form.setData({ ...blank, ...data });
        setEditor({ mode, title, id });
    }
    function submit(event: FormEvent) {
        event.preventDefault();
        if (!editor) return;
        const targets: Record<Mode, string> = {
            invite: `${base}/invitations`,
            resend: `${base}/invitations/${editor.id}/resends`,
            member: `${base}/memberships/${editor.id}`,
            role: `${base}/roles${editor.id ? `/${editor.id}` : ''}`,
            branch: `${base}/branches${editor.id ? `/${editor.id}` : ''}`,
            location: `${base}/locations${editor.id ? `/${editor.id}` : ''}`,
            policy: `${base}/approval-policies/${editor.id}`,
            decision: `${base}/approvals/${editor.id}/decisions`,
            ownership: `${base}/ownership-transfers`,
        };
        form.transform((data) => {
            switch (editor.mode) {
                case 'invite':
                case 'resend':
                    return { email: data.email, grants: data.grants };
                case 'member':
                    return { status: data.status, revision: data.revision, grants: data.grants, reason: data.reason };
                case 'role':
                    return { name: data.name, revision: data.revision, permissions: data.permissions };
                case 'branch':
                    return { name: data.name, code: data.code, timezone: data.timezone, status: data.status };
                case 'location':
                    return {
                        name: data.name,
                        code: data.code,
                        branch_id: data.branch_id,
                        kind: data.kind,
                        status: data.status,
                    };
                case 'policy':
                    return { threshold_minor: data.threshold_minor, revision: data.revision };
                case 'decision':
                    return { status: data.status, reason: data.reason };
                case 'ownership':
                    return { membership_id: data.membership_id, reason: data.reason };
            }
        });
        const method =
            ['member', 'policy'].includes(editor.mode) ||
            (['role', 'branch', 'location'].includes(editor.mode) && editor.id)
                ? 'put'
                : 'post';
        form[method](targets[editor.mode], { preserveScroll: true, onSuccess: () => setEditor(null) });
    }
    function filter(event: FormEvent) {
        event.preventDefault();
        router.get(location.pathname, { search, status, page: 1 }, { preserveState: true, replace: true });
    }
    function assignmentLabels(grants: Assignment[]) {
        return (
            grants
                .map(
                    (grant) =>
                        `${roles.find((role) => role.id === grant.role_id)?.name ?? 'Role'} · ${grant.branch_id === '0' ? 'Business-wide' : (branches.find((branch) => branch.id === grant.branch_id)?.name ?? grant.branch_id)}`,
                )
                .join(', ') || 'No assigned roles'
        );
    }
    function editMember(member: Member) {
        open(
            'member',
            `Manage ${member.name}`,
            {
                status: member.status,
                revision: Number(member.authz_revision),
                grants: (props.directory?.assignments ?? [])
                    .filter((grant) => grant.membership_id === member.id)
                    .map((grant) => ({ role_id: grant.role_id, branch_id: grant.branch_id })),
                reason: '',
            },
            member.id,
        );
    }
    const permissions = new Set(workspace.grants.filter((grant) => grant.branch_id === '0').map((grant) => grant.key));
    const action =
        section === 'staff' || section === 'invitations' ? (
            <button type="button" className="admin-button" onClick={() => open('invite', 'Invite a team member')}>
                Invite staff <i className="pi pi-user-plus" aria-hidden="true" />
            </button>
        ) : section === 'roles' ? (
            <button type="button" className="admin-button" onClick={() => open('role', 'Create role')}>
                Create role
            </button>
        ) : section === 'branches' ? (
            <button
                type="button"
                className="admin-button"
                onClick={() => open('branch', 'Create branch', { timezone: workspace.business.timezone })}
            >
                Create branch
            </button>
        ) : section === 'locations' ? (
            <button
                type="button"
                className="admin-button"
                onClick={() =>
                    open('location', 'Create location', {
                        branch_id: branches.some((branch) => branch.id === filters.branch)
                            ? filters.branch!
                            : (branches[0]?.id ?? ''),
                    })
                }
            >
                Create location
            </button>
        ) : null;
    return (
        <AdminLayout
            title={titles[section] ?? 'Workspace'}
            subtitle={`Manage ${workspace.business.name} · ${workspace.business.currency}`}
        >
            <div className="workspace-context">
                <span>
                    <i className="pi pi-building" aria-hidden="true" />
                    {workspace.business.name}
                    <code>{workspace.business.id}</code>
                </span>
                <Status value={workspace.business.entitlement_status} />
            </div>
            {props.status && (
                <p role="status" className="admin-notice">
                    {props.status}
                </p>
            )}
            {(filters.record || filters.branch) && (
                <p className="admin-notice">
                    {filters.record
                        ? 'Showing the linked record. It may already have been resolved.'
                        : 'Showing locations for the selected branch.'}{' '}
                    <Link
                        className="admin-text-link"
                        href={`${base}/${['business', 'branches', 'locations'].includes(section) ? 'settings' : 'access'}/${section}`}
                    >
                        Show all records
                    </Link>
                </p>
            )}
            <section className="admin-panel">
                <div className="admin-panel-heading">
                    <div>
                        <span className="admin-eyebrow">
                            {['business', 'branches', 'locations'].includes(section)
                                ? 'BUSINESS FOUNDATION'
                                : 'YOUR TEAM. THE RIGHT ACCESS.'}
                        </span>
                        <h2>{titles[section]}</h2>
                    </div>
                    {action}
                </div>
                {section !== 'business' && section !== 'roles' && (
                    <form onSubmit={filter} className="admin-toolbar">
                        <label className="admin-search">
                            <i className="pi pi-search" aria-hidden="true" />
                            <span className="admin-sr-only">Search records</span>
                            <input
                                placeholder={
                                    section === 'staff' || section === 'invitations'
                                        ? 'Search by email…'
                                        : section === 'audit'
                                          ? 'Search operation…'
                                          : 'Search name…'
                                }
                                value={search}
                                onChange={(event) => setSearch(event.target.value)}
                            />
                        </label>
                        {section !== 'audit' && (
                            <label>
                                <span className="admin-sr-only">Filter status</span>
                                <select value={status} onChange={(event) => setStatus(event.target.value)}>
                                    <option value="">All statuses</option>
                                    {(section === 'invitations'
                                        ? ['pending', 'accepted', 'cancelled']
                                        : section === 'approvals'
                                          ? ['pending', 'approved', 'rejected']
                                          : section === 'staff'
                                            ? ['active', 'suspended', 'removed']
                                            : ['active', 'archived']
                                    ).map((value) => (
                                        <option key={value}>{value}</option>
                                    ))}
                                </select>
                            </label>
                        )}
                        <button type="submit" className="admin-button secondary">
                            Apply filters
                        </button>
                    </form>
                )}
                {section === 'staff' && (
                    <Table
                        headers={['Team member', 'Reference', 'Access', 'Status', 'Actions']}
                        rows={members.map((member) => [
                            <span key="person">
                                <strong>{member.name}</strong>
                                <small className="admin-secondary">{member.email}</small>
                            </span>,
                            <code key="id">{member.id}</code>,
                            <span className="workspace-wrap" key="roles">
                                {assignmentLabels(
                                    (props.directory?.assignments ?? []).filter(
                                        (grant) => grant.membership_id === member.id,
                                    ),
                                )}
                            </span>,
                            <Status key="status" value={member.status} />,
                            <div className="admin-actions" key="actions">
                                <button
                                    type="button"
                                    className="admin-text-link"
                                    disabled={member.id === workspace.membership.id}
                                    onClick={() => editMember(member)}
                                >
                                    Manage access
                                </button>
                                {workspace.owner &&
                                    member.id !== workspace.membership.id &&
                                    member.status === 'active' && (
                                        <button
                                            type="button"
                                            className="admin-text-link"
                                            onClick={() =>
                                                open('ownership', 'Transfer ownership', { membership_id: member.id })
                                            }
                                        >
                                            Transfer ownership
                                        </button>
                                    )}
                            </div>,
                        ])}
                    />
                )}
                {section === 'invitations' && (
                    <Table
                        headers={['Invited email', 'Reference', 'Access', 'Status', 'Delivery', 'Expires', 'Actions']}
                        rows={(props.invitations ?? []).map((invitation) => [
                            invitation.email,
                            <code key="id">{invitation.id}</code>,
                            <span className="workspace-wrap" key="roles">
                                {assignmentLabels(
                                    (props.invitation_grants ?? []).filter(
                                        (grant) => grant.invitation_id === invitation.id,
                                    ),
                                )}
                            </span>,
                            <Status key="status" value={invitation.status} />,
                            <Status key="delivery" value={invitation.delivery_status} />,
                            invitation.expires_at.slice(0, 16).replace('T', ' '),
                            invitation.status === 'pending' ? (
                                <div className="admin-actions" key="actions">
                                    <button
                                        type="button"
                                        className="admin-text-link"
                                        onClick={() =>
                                            open(
                                                'resend',
                                                'Resend invitation',
                                                {
                                                    email: invitation.email,
                                                    grants: (props.invitation_grants ?? [])
                                                        .filter((grant) => grant.invitation_id === invitation.id)
                                                        .map((grant) => ({
                                                            role_id: grant.role_id,
                                                            branch_id: grant.branch_id,
                                                        })),
                                                },
                                                invitation.id,
                                            )
                                        }
                                    >
                                        Resend
                                    </button>
                                    <button
                                        type="button"
                                        className="admin-text-link workspace-error"
                                        onClick={() => {
                                            cancelForm.clearErrors();
                                            setCancelTarget(invitation);
                                        }}
                                    >
                                        Cancel
                                    </button>
                                </div>
                            ) : (
                                '—'
                            ),
                        ])}
                    />
                )}
                {section === 'roles' && (
                    <Table
                        headers={['Role', 'Reference', 'Permissions', 'Actions']}
                        rows={roles.map((role) => [
                            <strong key="name">
                                {role.name}
                                {role.is_owner ? ' · protected' : ''}
                            </strong>,
                            <code key="id">{role.id}</code>,
                            <span className="workspace-wrap" key="permissions">
                                {rolePermissions
                                    .filter((grant) => grant.role_id === role.id)
                                    .map((grant) => grant.permission_key)
                                    .join(', ')}
                            </span>,
                            <button
                                key="edit"
                                type="button"
                                className="admin-text-link"
                                disabled={role.is_owner}
                                onClick={() =>
                                    open(
                                        'role',
                                        `Edit ${role.name}`,
                                        {
                                            name: role.name,
                                            revision: Number(role.revision),
                                            permissions: rolePermissions
                                                .filter((grant) => grant.role_id === role.id)
                                                .map((grant) => grant.permission_key),
                                        },
                                        role.id,
                                    )
                                }
                            >
                                Edit role
                            </button>,
                        ])}
                    />
                )}
                {section === 'branches' && (
                    <Table
                        headers={['Branch', 'Code', 'Reference', 'Timezone', 'Status', 'Actions']}
                        rows={(props.branches ?? []).map((branch) => [
                            branch.name,
                            branch.code,
                            <code key="id">{branch.id}</code>,
                            branch.timezone,
                            <Status key="status" value={branch.status} />,
                            <button
                                type="button"
                                key="edit"
                                className="admin-text-link"
                                onClick={() => open('branch', 'Edit branch', branch, branch.id)}
                            >
                                Edit branch
                            </button>,
                        ])}
                    />
                )}
                {section === 'locations' && (
                    <Table
                        headers={['Location', 'Code', 'Reference', 'Branch', 'Type', 'Status', 'Actions']}
                        rows={(props.locations ?? []).map((item) => [
                            item.name,
                            item.code,
                            <code key="id">{item.id}</code>,
                            branches.find((branch) => branch.id === item.branch_id)?.name ?? item.branch_id,
                            item.kind,
                            <Status key="status" value={item.status} />,
                            <button
                                key="edit"
                                type="button"
                                className="admin-text-link"
                                onClick={() => open('location', 'Edit location', item, item.id)}
                            >
                                Edit location
                            </button>,
                        ])}
                    />
                )}
                {section === 'business' && (
                    <form
                        className="workspace-form workspace-settings-panel"
                        onSubmit={(event) => {
                            event.preventDefault();
                            business.put(`${base}/settings`);
                        }}
                    >
                        <Field label="Business name">
                            <input
                                required
                                value={business.data.name}
                                onChange={(event) => business.setData('name', event.target.value)}
                            />
                        </Field>
                        <Field label="Timezone">
                            <input
                                required
                                value={business.data.timezone}
                                onChange={(event) => business.setData('timezone', event.target.value)}
                            />
                        </Field>
                        <Field label="Currency">
                            <input value={workspace.business.currency} readOnly />
                        </Field>
                        <p className="admin-help">
                            Currency is fixed at activation. Plan status: {workspace.business.entitlement_status}. Plan
                            selection does not establish payment.
                        </p>
                        {Object.entries(business.errors).map(([key, error]) => (
                            <p role="alert" className="workspace-error" key={key}>
                                {error}
                            </p>
                        ))}
                        <button type="submit" className="admin-button" disabled={business.processing}>
                            Save settings
                        </button>
                    </form>
                )}
                {section === 'approvals' && (
                    <>
                        <p className="admin-inline-note">
                            Approval decisions are recorded against a document revision. Operational stock and
                            purchasing requests will be connected in Batch 2.
                        </p>
                        <Table
                            headers={[
                                'Reference',
                                'Operation',
                                'Document / revision',
                                'Requested by',
                                'Status',
                                'Actions',
                            ]}
                            rows={(props.approvals ?? []).map((item) => [
                                <code key="id">{item.id}</code>,
                                item.operation,
                                `${item.document_ref} / ${item.document_revision}`,
                                item.requested_by,
                                <Status key="status" value={item.status} />,
                                <button
                                    key="decide"
                                    className="admin-text-link"
                                    type="button"
                                    disabled={
                                        item.status !== 'pending' || item.requested_by === workspace.membership.id
                                    }
                                    onClick={() => open('decision', 'Decide approval', { status: 'approved' }, item.id)}
                                >
                                    Review request
                                </button>,
                            ])}
                        />
                        {props.policies && (
                            <>
                                <div className="admin-panel-heading">
                                    <h2>Approval policies</h2>
                                </div>
                                <Table
                                    headers={[
                                        'Operation',
                                        'Auto-approval threshold (minor units)',
                                        'Review rule',
                                        'Actions',
                                    ]}
                                    rows={props.policies.map((policy) => [
                                        policy.operation,
                                        String(policy.threshold_minor),
                                        'Independent reviewer',
                                        <button
                                            key="edit"
                                            type="button"
                                            className="admin-text-link"
                                            onClick={() =>
                                                open(
                                                    'policy',
                                                    `Policy: ${policy.operation}`,
                                                    {
                                                        threshold_minor: policy.threshold_minor,
                                                        revision: Number(policy.revision),
                                                    },
                                                    policy.id,
                                                )
                                            }
                                        >
                                            Edit policy
                                        </button>,
                                    ])}
                                />
                            </>
                        )}
                    </>
                )}
                {section === 'audit' && (
                    <Table
                        headers={['Operation', 'Reference', 'Actor', 'Resource', 'When (UTC)', 'Details']}
                        rows={(props.audit_events ?? []).map((item) => [
                            item.operation,
                            <code key="id">{item.id}</code>,
                            <code key="actor">{item.actor_id}</code>,
                            `${item.resource_type} · ${item.resource_ref}`,
                            item.created_at.slice(0, 19).replace('T', ' '),
                            <button
                                key="details"
                                type="button"
                                className="admin-text-link"
                                onClick={() => setAudit(item)}
                            >
                                Inspect
                            </button>,
                        ])}
                    />
                )}
                {section !== 'business' && section !== 'roles' && (
                    <div className="admin-table-footer">
                        <span>Page {filters.page} · up to 25 records</span>
                        <div className="admin-actions">
                            {filters.page > 1 && (
                                <Link
                                    className="admin-text-link"
                                    href={`?page=${filters.page - 1}&search=${encodeURIComponent(search)}&status=${encodeURIComponent(status)}`}
                                >
                                    ← Previous
                                </Link>
                            )}
                            {props.has_more && (
                                <Link
                                    className="admin-text-link"
                                    href={`?page=${filters.page + 1}&search=${encodeURIComponent(search)}&status=${encodeURIComponent(status)}`}
                                >
                                    Next →
                                </Link>
                            )}
                        </div>
                    </div>
                )}
            </section>
            <ConfirmationDialog
                visible={cancelTarget !== null}
                title="Cancel this invitation?"
                confirmLabel="Cancel invitation"
                cancelLabel="Keep invitation"
                busyLabel="Cancelling…"
                busy={cancelForm.processing}
                error={Object.values(cancelForm.errors).join(' ')}
                onCancel={() => setCancelTarget(null)}
                onConfirm={() => {
                    if (cancelTarget && !cancelForm.processing)
                        cancelForm.delete(`${base}/invitations/${cancelTarget.id}`, {
                            preserveScroll: true,
                            onSuccess: () => setCancelTarget(null),
                        });
                }}
            >
                <p>
                    <strong>{cancelTarget?.email}</strong> will no longer be able to use this invitation link.
                </p>
                <p>You can send a new invitation later.</p>
            </ConfirmationDialog>
            <Dialog
                visible={editor !== null}
                onHide={() => {
                    if (!form.processing) setEditor(null);
                }}
                header={editor?.title}
                modal
                blockScroll
                draggable={false}
                className="pos-admin admin-preview-dialog"
            >
                <form className="workspace-form" onSubmit={submit}>
                    {editor && ['role', 'branch', 'location'].includes(editor.mode) && (
                        <Field label="Name">
                            <input
                                required
                                value={form.data.name}
                                onChange={(event) => form.setData('name', event.target.value)}
                            />
                        </Field>
                    )}
                    {editor && ['invite', 'resend'].includes(editor.mode) && (
                        <Field label="Email address">
                            <input
                                required
                                type="email"
                                value={form.data.email}
                                readOnly={editor.mode === 'resend'}
                                onChange={(event) => form.setData('email', event.target.value)}
                            />
                        </Field>
                    )}
                    {editor && ['branch', 'location'].includes(editor.mode) && (
                        <Field label="Code">
                            <input
                                required
                                maxLength={40}
                                value={form.data.code}
                                onChange={(event) => form.setData('code', event.target.value)}
                            />
                        </Field>
                    )}
                    {editor?.mode === 'branch' && (
                        <Field label="Timezone">
                            <input
                                required
                                value={form.data.timezone}
                                onChange={(event) => form.setData('timezone', event.target.value)}
                            />
                        </Field>
                    )}
                    {editor?.mode === 'location' && (
                        <>
                            <Field label="Branch">
                                <select
                                    required
                                    disabled={Boolean(editor.id)}
                                    value={form.data.branch_id}
                                    onChange={(event) => form.setData('branch_id', event.target.value)}
                                >
                                    <option value="">Select a branch</option>
                                    {branches
                                        .filter((branch) => branch.status === 'active')
                                        .map((branch) => (
                                            <option key={branch.id} value={branch.id}>
                                                {branch.name}
                                            </option>
                                        ))}
                                </select>
                            </Field>
                            <Field label="Type">
                                <select
                                    value={form.data.kind}
                                    onChange={(event) => form.setData('kind', event.target.value)}
                                >
                                    {['store', 'warehouse', 'bin'].map((kind) => (
                                        <option key={kind}>{kind}</option>
                                    ))}
                                </select>
                            </Field>
                        </>
                    )}
                    {editor && ['member', 'branch', 'location', 'decision'].includes(editor.mode) && (
                        <Field label="Status">
                            <select
                                value={form.data.status}
                                onChange={(event) => form.setData('status', event.target.value)}
                            >
                                {(editor.mode === 'member'
                                    ? ['active', 'suspended', 'removed']
                                    : editor.mode === 'decision'
                                      ? ['approved', 'rejected']
                                      : ['active', 'archived']
                                ).map((value) => (
                                    <option key={value}>{value}</option>
                                ))}
                            </select>
                        </Field>
                    )}
                    {editor && ['invite', 'resend', 'member'].includes(editor.mode) && (
                        <fieldset className="workspace-grants">
                            <legend>Roles and branch access</legend>
                            {form.data.grants.map((grant, index) => (
                                <div className="workspace-grant-row" key={index}>
                                    <label>
                                        <span className="admin-sr-only">Role {index + 1}</span>
                                        <select
                                            required
                                            value={grant.role_id}
                                            onChange={(event) =>
                                                form.setData(
                                                    'grants',
                                                    form.data.grants.map((value, position) =>
                                                        position === index
                                                            ? { ...value, role_id: event.target.value }
                                                            : value,
                                                    ),
                                                )
                                            }
                                        >
                                            <option value="">Select role</option>
                                            {roles
                                                .filter((role) => !role.is_owner)
                                                .map((role) => (
                                                    <option key={role.id} value={role.id}>
                                                        {role.name}
                                                    </option>
                                                ))}
                                        </select>
                                    </label>
                                    <label>
                                        <span className="admin-sr-only">Scope {index + 1}</span>
                                        <select
                                            value={grant.branch_id}
                                            onChange={(event) =>
                                                form.setData(
                                                    'grants',
                                                    form.data.grants.map((value, position) =>
                                                        position === index
                                                            ? { ...value, branch_id: event.target.value }
                                                            : value,
                                                    ),
                                                )
                                            }
                                        >
                                            <option value="0">Entire business</option>
                                            {branches
                                                .filter((branch) => branch.status === 'active')
                                                .map((branch) => (
                                                    <option key={branch.id} value={branch.id}>
                                                        {branch.name}
                                                    </option>
                                                ))}
                                        </select>
                                    </label>
                                    <button
                                        className="admin-icon"
                                        type="button"
                                        aria-label={`Remove role ${index + 1}`}
                                        onClick={() =>
                                            form.setData(
                                                'grants',
                                                form.data.grants.filter((_, position) => position !== index),
                                            )
                                        }
                                    >
                                        <i className="pi pi-times" aria-hidden="true" />
                                    </button>
                                </div>
                            ))}
                            <button
                                type="button"
                                className="admin-text-link"
                                onClick={() =>
                                    form.setData('grants', [...form.data.grants, { role_id: '', branch_id: '0' }])
                                }
                            >
                                + Add role assignment
                            </button>
                        </fieldset>
                    )}
                    {editor?.mode === 'role' && (
                        <fieldset className="workspace-permissions">
                            <legend>Permissions</legend>
                            {props.permission_keys
                                .filter((key) => key !== 'ownership.transfer' && key !== 'profile.update')
                                .map((key) => (
                                    <label key={key}>
                                        <input
                                            type="checkbox"
                                            checked={form.data.permissions.includes(key)}
                                            disabled={!permissions.has(key)}
                                            onChange={(event) =>
                                                form.setData(
                                                    'permissions',
                                                    event.target.checked
                                                        ? [...form.data.permissions, key]
                                                        : form.data.permissions.filter((value) => value !== key),
                                                )
                                            }
                                        />
                                        <span>{key}</span>
                                    </label>
                                ))}
                        </fieldset>
                    )}
                    {editor?.mode === 'policy' && (
                        <Field label={`Threshold (${workspace.business.currency} minor units)`}>
                            <input
                                required
                                min={0}
                                step={1}
                                type="number"
                                value={form.data.threshold_minor}
                                onChange={(event) => form.setData('threshold_minor', event.target.value)}
                            />
                        </Field>
                    )}
                    {editor?.mode === 'ownership' && (
                        <div className="admin-notice">
                            Ownership will move to the selected active member. You will retain the Business
                            Administrator role.
                        </div>
                    )}
                    {editor && ['member', 'decision', 'ownership'].includes(editor.mode) && (
                        <Field label="Reason">
                            <input
                                required
                                maxLength={1000}
                                value={form.data.reason}
                                onChange={(event) => form.setData('reason', event.target.value)}
                            />
                        </Field>
                    )}
                    {Object.entries(form.errors).map(([key, error]) => (
                        <p key={key} role="alert" className="workspace-error">
                            {error}
                        </p>
                    ))}
                    <div className="admin-dialog-footer">
                        <button
                            className="admin-button secondary"
                            type="button"
                            disabled={form.processing}
                            onClick={() => setEditor(null)}
                        >
                            Cancel
                        </button>
                        <button type="submit" className="admin-button" disabled={form.processing}>
                            {form.processing
                                ? 'Saving…'
                                : editor?.mode === 'invite' || editor?.mode === 'resend'
                                  ? 'Send invitation'
                                  : 'Save changes'}
                        </button>
                    </div>
                </form>
            </Dialog>
            <Dialog
                visible={audit !== null}
                onHide={() => setAudit(null)}
                header="Audit event"
                modal
                className="pos-admin admin-preview-dialog"
            >
                {audit && (
                    <div className="workspace-form">
                        <strong>{audit.operation}</strong>
                        <code>{audit.id}</code>
                        <p>{audit.reason}</p>
                        <pre className="workspace-audit-json">{audit.changes}</pre>
                    </div>
                )}
            </Dialog>
        </AdminLayout>
    );
}
