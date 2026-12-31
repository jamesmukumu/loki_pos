import { Head, Link, usePage } from '@inertiajs/react';
import { useCallback, useEffect, useRef, useState, type ReactNode } from 'react';
import { Tooltip } from 'primereact/tooltip';
import { ThemeToggle } from '../components/ThemeProvider';
import { canAny, type Workspace } from '../types/workspace';
import { screens } from '../pages/Admin/navigation';
import '../styles/admin.css';
import WorkspaceNavigation, { BusinessSelector } from '../components/WorkspaceNavigation';
import { AdminExperienceProvider, PendingActionsNavigation, DashboardTourButton } from '../components/AdminExperience';

const commercialPermissions: Record<string, string[]> = {
    sales: ['sales.fulfill', 'sales.return'],
    customers: ['credit.view'],
    'supplier-finance': ['supplier_finance.view'],
    replenishment: ['purchasing.view'],
    reports: ['reports.inventory.view', 'reports.sales.view', 'reports.credit.view', 'supplier_finance.view'],
};
const inventoryGroups = [
    { key: 'catalogue', title: 'Catalogue', icon: 'box', screens: ['products', 'tracking'] },
    {
        key: 'stock-control',
        title: 'Stock Control',
        icon: 'warehouse',
        screens: ['stock', 'transfers', 'stocktaking', 'adjustments'],
    },
    {
        key: 'procurement',
        title: 'Procurement',
        icon: 'shopping-bag',
        screens: ['purchasing', 'supplier-finance', 'replenishment'],
    },
    { key: 'commercial', title: 'Sales & Customers', icon: 'shopping-cart', screens: ['sales', 'customers'] },
    { key: 'insights', title: 'Insights', icon: 'chart-bar', screens: ['reports'] },
];

export default function AdminLayout({
    title,
    subtitle,
    children,
}: {
    title: string;
    subtitle: string;
    children: ReactNode;
}) {
    const { props, url } = usePage();
    const workspace = props.workspace as Workspace | undefined;
    const visibleScreen = (key: string) =>
        !commercialPermissions[key] || commercialPermissions[key].some((permission) => canAny(workspace, permission));
    const auth = props.auth as { user?: { name: string; email: string } };
    const name = auth?.user?.name ?? 'Loki team';
    const [open, setOpen] = useState(false);
    const [collapsed, setCollapsed] = useState(false);
    const [mobile, setMobile] = useState(false);
    const [accountOpen, setAccountOpen] = useState(false);
    const [inventoryOpen, setInventoryOpen] = useState(true);
    const [expandedGroups, setExpandedGroups] = useState<string[]>([]);
    const [tourActive, setTourActive] = useState(false);
    const tourSnapshot = useRef<{
        collapsed: boolean;
        open: boolean;
        inventoryOpen: boolean;
        expandedGroups: string[];
    } | null>(null);
    const currentNavigation = useRef({ collapsed, open, inventoryOpen, expandedGroups, mobile });
    currentNavigation.current = { collapsed, open, inventoryOpen, expandedGroups, mobile };
    const prepareTourTarget = useCallback((target?: string) => {
        if (!target) {
            const previous = tourSnapshot.current;
            if (previous) {
                tourSnapshot.current = null;
                setCollapsed(previous.collapsed);
                setOpen(previous.open);
                setInventoryOpen(previous.inventoryOpen);
                setExpandedGroups(previous.expandedGroups);
                setTourActive(false);
            }
            return;
        }
        if (!tourSnapshot.current) tourSnapshot.current = currentNavigation.current;
        setAccountOpen(false);
        setTourActive(true);
        const inventoryTarget = ['inventory', 'catalogue', 'stock-control', 'procurement', 'insights'].includes(target);
        const sidebarTarget =
            inventoryTarget ||
            [
                'settings',
                'business-settings',
                'branches',
                'locations',
                'access',
                'staff',
                'invitations',
                'roles',
                'approvals',
                'audit',
                'pending-actions',
            ].includes(target);
        setCollapsed(false);
        setOpen(sidebarTarget && currentNavigation.current.mobile);
        if (sidebarTarget) setInventoryOpen(inventoryTarget);
        if (inventoryTarget && target !== 'inventory')
            setExpandedGroups((groups) => (groups.includes(target) ? groups : [...groups, target]));
    }, []);
    const sidebar = useRef<HTMLElement>(null);
    const account = useRef<HTMLDivElement>(null);
    const iconOnly = collapsed && !mobile;
    const inventorySection = url.startsWith('/admin/inventory/');

    useEffect(() => {
        try {
            setCollapsed(localStorage.getItem('loki-pos-sidebar-collapsed') === 'true');
        } catch {
            /* Optional preference. */
        }
        const media = window.matchMedia('(max-width: 1023px)');
        const sync = () => setMobile(media.matches);
        sync();
        media.addEventListener('change', sync);
        return () => media.removeEventListener('change', sync);
    }, []);
    useEffect(() => {
        setOpen(false);
        setAccountOpen(false);
        setInventoryOpen(url === '/admin' || url.startsWith('/admin/inventory/'));
        const activeScreen = screens.find((screen) => screen.path === url.split('?')[0]);
        const activeGroup = inventoryGroups.find((group) => group.screens.includes(activeScreen?.key ?? ''));
        if (activeGroup)
            setExpandedGroups((groups) => (groups.includes(activeGroup.key) ? groups : [...groups, activeGroup.key]));
    }, [url]);
    useEffect(() => {
        const dismiss = (event: PointerEvent) => {
            if (!account.current?.contains(event.target as Node)) setAccountOpen(false);
        };
        const escape = (event: KeyboardEvent) => {
            if (event.key === 'Escape') {
                setOpen(false);
                setAccountOpen(false);
            }
        };
        document.addEventListener('pointerdown', dismiss);
        document.addEventListener('keydown', escape);
        return () => {
            document.removeEventListener('pointerdown', dismiss);
            document.removeEventListener('keydown', escape);
        };
    }, []);
    useEffect(() => {
        if (!open || !mobile || tourActive) return;
        const previous = document.activeElement as HTMLElement | null;
        const overflow = document.body.style.overflow;
        document.body.style.overflow = 'hidden';
        const focusable = () =>
            Array.from(sidebar.current?.querySelectorAll<HTMLElement>('a[href], button') ?? []).filter(
                (element) => element.getClientRects().length > 0,
            );
        const elements = focusable();
        elements?.[0]?.focus();
        const trap = (event: KeyboardEvent) => {
            const current = focusable();
            if (event.key !== 'Tab' || !current.length) return;
            const first = current[0];
            const last = current[current.length - 1];
            if (event.shiftKey && document.activeElement === first) {
                event.preventDefault();
                last.focus();
            } else if (!event.shiftKey && document.activeElement === last) {
                event.preventDefault();
                first.focus();
            }
        };
        document.addEventListener('keydown', trap);
        return () => {
            document.body.style.overflow = overflow;
            document.removeEventListener('keydown', trap);
            previous?.focus();
        };
    }, [open, mobile, tourActive]);

    function toggleSidebar() {
        if (mobile) {
            setOpen(true);
            return;
        }
        setCollapsed(!collapsed);
        try {
            localStorage.setItem('loki-pos-sidebar-collapsed', String(!collapsed));
        } catch {
            /* Optional preference. */
        }
    }

    return (
        <AdminExperienceProvider
            prepareTourTarget={prepareTourTarget}
            key={`${(props.workspace as { business?: { id: string } } | undefined)?.business?.id ?? 'setup'}:${(props.active_branch_id as string | undefined) ?? '0'}`}
        >
            <div className={`pos-admin${iconOnly ? ' is-collapsed' : ''}`}>
                <Head title={`${title} · LokiPOS`}>
                    <meta name="robots" content="noindex, nofollow" />
                </Head>
                <a className="admin-skip" href="#admin-content">
                    Skip to content
                </a>
                {iconOnly && (
                    <Tooltip key={url} target=".admin-nav-tooltip" position="right" event="both" showDelay={200} />
                )}
                {open && (
                    <button
                        type="button"
                        className="admin-scrim"
                        aria-label="Close navigation"
                        onClick={() => setOpen(false)}
                    />
                )}
                <aside
                    ref={sidebar}
                    id="admin-navigation"
                    className={`admin-sidebar${open ? ' is-open' : ''}`}
                    inert={mobile && !open}
                    aria-label="Workspace sidebar"
                >
                    <div className="admin-brand">
                        <Link href="/admin" aria-label="LokiPOS overview">
                            <img src={iconOnly ? '/favicon.svg' : '/loki-logo.png'} alt="Loki" />
                            <span className="admin-brand-caption">POS WORKSPACE</span>
                        </Link>
                        <button
                            type="button"
                            className="admin-icon mobile-only"
                            aria-label="Close navigation"
                            onClick={() => setOpen(false)}
                        >
                            <i className="pi pi-times" aria-hidden="true" />
                        </button>
                    </div>
                    <span className="admin-eyebrow sidebar-label">YOUR WORKSPACE</span>
                    <PendingActionsNavigation iconOnly={iconOnly} />
                    <nav aria-label="Inventory navigation">
                        <button
                            type="button"
                            className={`admin-nav-link admin-module-toggle${url === '/admin' || url.startsWith('/admin/inventory/') ? ' is-active' : ''}${iconOnly ? ' admin-nav-tooltip' : ''}`}
                            aria-label="Inventory & Stock"
                            data-tour="inventory"
                            aria-expanded={!iconOnly && inventoryOpen}
                            aria-controls="inventory-module-navigation"
                            data-pr-tooltip={iconOnly ? 'Inventory & Stock' : undefined}
                            onClick={() => {
                                if (iconOnly) {
                                    toggleSidebar();
                                    setInventoryOpen(true);
                                } else setInventoryOpen(!inventoryOpen);
                            }}
                        >
                            <i className="pi pi-warehouse" aria-hidden="true" />
                            <span className="admin-nav-label">Inventory & Stock</span>
                            <i
                                className={`pi pi-angle-${inventoryOpen ? 'down' : 'right'} sidebar-arrow`}
                                aria-hidden="true"
                            />
                        </button>
                        <ul
                            id="inventory-module-navigation"
                            className="admin-module-children"
                            hidden={iconOnly || !inventoryOpen}
                        >
                            <li>
                                <Link
                                    href="/admin"
                                    className={`admin-nav-link admin-child-link${url.split('?')[0] === '/admin' ? ' is-active' : ''}`}
                                    aria-current={url.split('?')[0] === '/admin' ? 'page' : undefined}
                                >
                                    <i className="pi pi-th-large" aria-hidden="true" />
                                    <span>Overview</span>
                                </Link>
                            </li>
                            {inventoryGroups
                                .filter((group) => group.screens.some(visibleScreen))
                                .map((group) => {
                                    const expanded = expandedGroups.includes(group.key);
                                    const active = screens.some(
                                        (screen) =>
                                            group.screens.includes(screen.key) && screen.path === url.split('?')[0],
                                    );
                                    return (
                                        <li key={group.key}>
                                            <button
                                                type="button"
                                                className={`admin-nav-link admin-group-toggle${active ? ' has-active-child' : ''}`}
                                                data-tour={group.key}
                                                aria-expanded={expanded}
                                                aria-controls={`inventory-group-${group.key}`}
                                                onClick={() =>
                                                    setExpandedGroups((groups) =>
                                                        expanded
                                                            ? groups.filter((key) => key !== group.key)
                                                            : [...groups, group.key],
                                                    )
                                                }
                                            >
                                                <i className={`pi pi-${group.icon}`} aria-hidden="true" />
                                                <span>{group.title}</span>
                                                <i
                                                    className={`pi pi-angle-${expanded ? 'down' : 'right'} sidebar-arrow`}
                                                    aria-hidden="true"
                                                />
                                            </button>
                                            <ul
                                                id={`inventory-group-${group.key}`}
                                                className="admin-group-children"
                                                hidden={!expanded}
                                            >
                                                {screens
                                                    .filter(
                                                        (screen) =>
                                                            group.screens.includes(screen.key) &&
                                                            visibleScreen(screen.key),
                                                    )
                                                    .map((screen) => {
                                                        const current = screen.path === url.split('?')[0];
                                                        return (
                                                            <li key={screen.key}>
                                                                <Link
                                                                    href={screen.path}
                                                                    className={`admin-nav-link admin-grandchild-link${current ? ' is-active' : ''}`}
                                                                    aria-current={current ? 'page' : undefined}
                                                                >
                                                                    {screen.title}
                                                                </Link>
                                                            </li>
                                                        );
                                                    })}
                                            </ul>
                                        </li>
                                    );
                                })}
                        </ul>
                    </nav>
                    <WorkspaceNavigation iconOnly={iconOnly} expandSidebar={toggleSidebar} />
                    <div className="admin-sidebar-bottom">
                        <div className="admin-signature">
                            Loki <span>INVENTORY & STOCK</span>
                        </div>
                    </div>
                </aside>
                <div className="admin-main" inert={mobile && open}>
                    <header className="admin-topbar">
                        <div className="admin-breadcrumb">
                            <button
                                type="button"
                                className="admin-icon"
                                aria-label={
                                    mobile ? 'Open navigation' : collapsed ? 'Expand sidebar' : 'Collapse sidebar'
                                }
                                aria-controls="admin-navigation"
                                aria-expanded={mobile ? open : !collapsed}
                                onClick={toggleSidebar}
                            >
                                <i className="pi pi-bars" aria-hidden="true" />
                            </button>
                            <span>Workspace</span>
                            <i className="pi pi-angle-right" aria-hidden="true" />
                            <strong>{title}</strong>
                        </div>
                        <div className="admin-topbar-actions">
                            <BusinessSelector />
                            {inventorySection && <span className="admin-demo-dot">Live inventory</span>}
                            <ThemeToggle />
                            <DashboardTourButton header />
                            <div className="admin-account" ref={account}>
                                <button
                                    type="button"
                                    className="admin-account-button"
                                    data-tour="account"
                                    aria-expanded={accountOpen}
                                    aria-controls="admin-account-menu"
                                    onClick={() => setAccountOpen(!accountOpen)}
                                >
                                    <span className="admin-avatar">
                                        {name
                                            .split(' ')
                                            .slice(0, 2)
                                            .map((part) => part[0])
                                            .join('')}
                                    </span>
                                    <span className="admin-account-name">{name}</span>
                                    <i className="pi pi-angle-down" aria-hidden="true" />
                                </button>
                                {accountOpen && (
                                    <div id="admin-account-menu" className="admin-account-menu">
                                        <strong>{name}</strong>
                                        <span>{auth?.user?.email}</span>
                                        <p>Signed in to your LokiPOS account.</p>
                                        <Link href="/admin/profile">
                                            View profile <i className="pi pi-user" aria-hidden="true" />
                                        </Link>
                                        <Link href="/logout" method="post" as="button">
                                            Sign out <i className="pi pi-sign-out" aria-hidden="true" />
                                        </Link>
                                    </div>
                                )}
                            </div>
                        </div>
                    </header>
                    <main id="admin-content" className="admin-content" tabIndex={-1}>
                        <div className="admin-heading" data-tour="dashboard-heading">
                            <h1>{title}</h1>
                            <p>{subtitle}</p>
                        </div>
                        {children}
                        <footer className="admin-footer">
                            <span>LokiPOS · {inventorySection ? 'Inventory & Stock' : 'Workspace'}</span>
                            <span>
                                {inventorySection ? 'Live workspace · Stock operations' : 'Business administration'}
                            </span>
                        </footer>
                    </main>
                </div>
            </div>
        </AdminExperienceProvider>
    );
}
