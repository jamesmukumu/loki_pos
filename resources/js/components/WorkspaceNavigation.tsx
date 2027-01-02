import { Link, router, usePage } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import { useDashboardTourTarget } from './AdminExperience';
import { can, canAny, type Business, type Workspace } from '../types/workspace';

export function BusinessSelector() {
    const { props } = usePage();
    const workspace = props.workspace as Workspace | undefined;
    const businesses = props.businesses as Business[] | undefined;
    if (!workspace || !businesses?.length) return null;
    return (
        <>
            <label className="workspace-business-select" data-tour="business-selector">
                <span className="admin-sr-only">Active business</span>
                <select
                    value={workspace.business.id}
                    onChange={(event) =>
                        router.put(
                            '/business-context',
                            { business_id: event.target.value },
                            { preserveState: false, preserveScroll: false },
                        )
                    }
                >
                    {businesses.map((business) => (
                        <option key={business.id} value={business.id}>
                            {business.name}
                        </option>
                    ))}
                </select>
            </label>
            {workspace.branches.length > 0 && (
                <label className="workspace-business-select" data-tour="branch-selector">
                    <span className="admin-sr-only">Branch context</span>
                    <select
                        value={(props.active_branch_id as string | undefined) ?? '0'}
                        onChange={(event) =>
                            router.put(
                                '/business-context',
                                { business_id: workspace.business.id, branch_id: event.target.value },
                                { preserveState: false, preserveScroll: false },
                            )
                        }
                    >
                        <option value="0">Accessible branches</option>
                        {workspace.branches.map((branch) => (
                            <option key={branch.id} value={branch.id}>
                                {branch.name}
                            </option>
                        ))}
                    </select>
                </label>
            )}
        </>
    );
}

export default function WorkspaceNavigation({
    iconOnly,
    expandSidebar,
}: {
    iconOnly: boolean;
    expandSidebar: () => void;
}) {
    const { props, url } = usePage();
    const workspace = props.workspace as Workspace | undefined;
    const [accessOpen, setAccessOpen] = useState(url.includes('/access/'));
    const [settingsOpen, setSettingsOpen] = useState(url.includes('/settings/'));
    const [paymentsOpen, setPaymentsOpen] = useState(url.includes('/payments/'));
    const tourTarget = useDashboardTourTarget();
    const tourSnapshot = useRef<{ access: boolean; settings: boolean; payments: boolean } | null>(null);
    useEffect(() => {
        if (!tourTarget) {
            if (tourSnapshot.current) {
                const previous = tourSnapshot.current;
                tourSnapshot.current = null;
                setAccessOpen(previous.access);
                setSettingsOpen(previous.settings);
                setPaymentsOpen(previous.payments);
            }
            return;
        }
        if (!tourSnapshot.current)
            tourSnapshot.current = { access: accessOpen, settings: settingsOpen, payments: paymentsOpen };
        setPaymentsOpen(false);
        setSettingsOpen(['settings', 'business-settings', 'branches', 'locations'].includes(tourTarget));
        setAccessOpen(['access', 'staff', 'invitations', 'roles', 'approvals', 'audit'].includes(tourTarget));
    }, [tourTarget, accessOpen, settingsOpen, paymentsOpen]);
    useEffect(() => {
        if (url.includes('/access/')) setAccessOpen(true);
        if (url.includes('/settings/')) setSettingsOpen(true);
        if (url.includes('/payments/')) setPaymentsOpen(true);
    }, [url]);
    if (!workspace)
        return (
            <nav aria-label="Workspace setup">
                <Link href="/admin/activation" className="admin-nav-link" title="Set up workspace">
                    <i className="pi pi-users" aria-hidden="true" />
                    <span className="admin-nav-label">Set up workspace</span>
                </Link>
            </nav>
        );
    const base = `/businesses/${workspace.business.id}`;
    const accessItems = [
        { title: 'Staff', path: '/access/staff', allowed: can(workspace, 'staff.manage') },
        { title: 'Invitations', path: '/access/invitations', allowed: can(workspace, 'staff.manage') },
        { title: 'Roles & Permissions', path: '/access/roles', allowed: can(workspace, 'roles.manage') },
        {
            title: 'Approvals',
            path: '/access/approvals',
            allowed: [
                'approvals.manage',
                'purchasing.approve',
                'transfers.approve',
                'supplier_returns.approve',
                'inventory.opening.approve',
                'adjustments.approve',
                'counts.reconcile',
                'transfers.resolve_loss',
                'credit.exceptions.approve',
                'credit.writeoff.approve',
            ].some((key) => canAny(workspace, key)),
        },
        { title: 'Audit', path: '/access/audit', allowed: canAny(workspace, 'audit.view') },
    ].filter((item) => item.allowed);
    const settingsItems = [
        { title: 'Business', path: '/settings/business', allowed: can(workspace, 'branches.manage') },
        { title: 'Branches', path: '/settings/branches', allowed: can(workspace, 'branches.manage') },
        { title: 'Locations', path: '/settings/locations', allowed: canAny(workspace, 'locations.manage') },
    ].filter((item) => item.allowed);
    const paymentItems = [
        { title: 'Settings', path: '/payments/settings', allowed: can(workspace, 'payments.settings.manage') },
    ].filter((item) => item.allowed);
    return (
        <nav aria-label="Workspace administration">
            {[
                {
                    key: 'payments',
                    title: 'Payments',
                    icon: 'wallet',
                    open: paymentsOpen,
                    toggle: setPaymentsOpen,
                    items: paymentItems,
                },
                {
                    key: 'access',
                    title: 'Users & Access',
                    icon: 'users',
                    open: accessOpen,
                    toggle: setAccessOpen,
                    items: accessItems,
                },
                {
                    key: 'settings',
                    title: 'Settings',
                    icon: 'cog',
                    open: settingsOpen,
                    toggle: setSettingsOpen,
                    items: settingsItems,
                },
            ]
                .filter((group) => group.items.length > 0)
                .map((group) => (
                    <div key={group.key}>
                        <button
                            type="button"
                            className={`admin-nav-link admin-module-toggle${url.includes(`/${group.key}/`) ? ' is-active' : ''}`}
                            aria-expanded={!iconOnly && group.open}
                            aria-controls={`workspace-${group.key}`}
                            aria-label={group.title}
                            data-tour={group.key}
                            title={iconOnly ? group.title : undefined}
                            onClick={() => {
                                if (iconOnly) expandSidebar();
                                group.toggle(iconOnly || !group.open);
                            }}
                        >
                            <i className={`pi pi-${group.icon}`} aria-hidden="true" />
                            <span className="admin-nav-label">{group.title}</span>
                            <i
                                className={`pi pi-angle-${group.open ? 'down' : 'right'} sidebar-arrow`}
                                aria-hidden="true"
                            />
                        </button>
                        <ul
                            id={`workspace-${group.key}`}
                            className="admin-module-children"
                            hidden={iconOnly || !group.open}
                        >
                            {group.items.map((item) => (
                                <li key={item.path}>
                                    <Link
                                        href={base + item.path}
                                        data-tour={
                                            item.path === '/payments/settings'
                                                ? 'payment-settings'
                                                : item.path === '/settings/business'
                                                  ? 'business-settings'
                                                  : item.path.split('/').at(-1)
                                        }
                                        className={`admin-nav-link admin-grandchild-link${url.split('?')[0] === base + item.path ? ' is-active' : ''}`}
                                        aria-current={url.split('?')[0] === base + item.path ? 'page' : undefined}
                                    >
                                        {item.title}
                                    </Link>
                                </li>
                            ))}
                        </ul>
                    </div>
                ))}
        </nav>
    );
}
