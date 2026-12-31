import { Head, Link, usePage } from '@inertiajs/react';
import { useCallback, useEffect, useRef, useState, type ReactNode } from 'react';
import { Tooltip } from 'primereact/tooltip';
import { ThemeToggle } from '../components/ThemeProvider';
import { type Workspace } from '../types/workspace';
import { navigationGroups, screens, visibleScreen } from '../pages/Admin/navigation';
import SectionNavigation from '../components/SectionNavigation';
import '../styles/admin-actions.css';
import '../styles/admin.css';
import WorkspaceNavigation, { BusinessSelector } from '../components/WorkspaceNavigation';
import { AdminExperienceProvider, PendingActionsNavigation, DashboardTourButton } from '../components/AdminExperience';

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
    const auth = props.auth as { user?: { name: string; email: string } };
    const name = auth?.user?.name ?? 'Loki team';
    const [open, setOpen] = useState(false);
    const [collapsed, setCollapsed] = useState(false);
    const [mobile, setMobile] = useState(false);
    const [accountOpen, setAccountOpen] = useState(false);
    const [tourActive, setTourActive] = useState(false);
    const tourSnapshot = useRef<{
        collapsed: boolean;
        open: boolean;
    } | null>(null);
    const currentNavigation = useRef({ collapsed, open, mobile });
    currentNavigation.current = { collapsed, open, mobile };
    const prepareTourTarget = useCallback((target?: string) => {
        if (!target) {
            const previous = tourSnapshot.current;
            if (previous) {
                tourSnapshot.current = null;
                setCollapsed(previous.collapsed);
                setOpen(previous.open);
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
                    <nav aria-label="Workspace navigation" data-tour="inventory">
                        {navigationGroups.map((group) => {
                            const available = group.screens
                                .map((key) => screens.find((screen) => screen.key === key)!)
                                .filter((screen) => visibleScreen(workspace, screen.key));
                            if (!available.length) return null;
                            const active = available.some((screen) => screen.path === url.split('?')[0]);
                            return (
                                <Link
                                    key={group.target}
                                    href={available[0].path}
                                    data-tour={group.target}
                                    className={`admin-nav-link${active ? ' is-active' : ''}${iconOnly ? ' admin-nav-tooltip' : ''}`}
                                    aria-current={active ? 'page' : undefined}
                                    aria-label={group.title}
                                    data-pr-tooltip={iconOnly ? group.title : undefined}
                                >
                                    <i className={`pi pi-${group.icon}`} aria-hidden="true" />
                                    <span className="admin-nav-label">{group.title}</span>
                                </Link>
                            );
                        })}
                    </nav>
                    <div className="admin-management">
                        <WorkspaceNavigation iconOnly={iconOnly} expandSidebar={toggleSidebar} />
                    </div>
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
                        <SectionNavigation url={url} workspace={workspace} />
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
