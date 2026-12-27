import { Link, router, usePage } from '@inertiajs/react';
import { createContext, useCallback, useContext, useEffect, useRef, useState, type ReactNode } from 'react';
import type { ActionSummary, GuideProgress, PendingAction } from '../types/adminExperience';
import type { Workspace } from '../types/workspace';
import WelcomeGuide from './WelcomeGuide';
import DashboardTour from './DashboardTour';
import { adminJSON } from './adminRequest';

type Experience = {
    summary?: ActionSummary;
    loading: boolean;
    error: boolean;
    refresh: () => void;
    openGuide: () => void;
    openDashboardTour: () => void;
    tourTarget?: string;
    actionsHref: string;
};
const ExperienceContext = createContext<Experience | null>(null);

export function AdminExperienceProvider({
    children,
    prepareTourTarget,
}: {
    children: ReactNode;
    prepareTourTarget?: (target?: string) => void;
}) {
    const { props, url } = usePage();
    const workspace = props.workspace as Workspace | undefined;
    const branch = (props.active_branch_id as string | undefined) ?? '0';
    const id = workspace?.business.id;
    const [summary, setSummary] = useState<ActionSummary | undefined>(
        props.action_summary as ActionSummary | undefined,
    );
    const [progress, setProgress] = useState<GuideProgress>();
    const [loading, setLoading] = useState(Boolean(id));
    const [error, setError] = useState(false);
    const [guideOpen, setGuideOpen] = useState(false);
    const [dashboardOpen, setDashboardOpen] = useState(false);
    const [dashboardProgress, setDashboardProgress] = useState<GuideProgress>();
    const [tourTarget, setTourTarget] = useState<string>();
    const requestedTour = useRef(false);
    const suppressAutoWelcome = useRef(false);
    const [refreshKey, setRefreshKey] = useState(0);
    const guideEpoch = useRef(0);
    const refresh = useCallback(() => setRefreshKey((key) => key + 1), []);
    const identity = `${id ?? 'setup'}:${branch}`;
    const latestIdentity = useRef(identity);
    latestIdentity.current = identity;
    const actionsHref = id ? `/businesses/${id}/actions` : '/admin/actions';
    const openDashboardTour = useCallback(() => {
        suppressAutoWelcome.current = true;
        setGuideOpen(false);
        if (url.split('?')[0] !== '/admin') router.visit('/admin?walkthrough=dashboard');
        else setDashboardOpen(true);
    }, [url]);
    const onTargetChange = useCallback(
        (target?: string) => {
            setTourTarget(target);
            prepareTourTarget?.(target);
        },
        [prepareTourTarget],
    );
    const closeDashboardTour = () => {
        setDashboardOpen(false);
        if (new URLSearchParams(url.split('?')[1]).get('walkthrough') === 'dashboard')
            router.get('/admin', {}, { preserveState: true, preserveScroll: true });
    };

    useEffect(() => {
        if (!id) return;
        const controller = new AbortController();
        const epoch = guideEpoch.current;
        let alive = true;
        setLoading(true);
        setError(false);
        adminJSON<{ summary: ActionSummary; guide_progress: GuideProgress; dashboard_guide_progress?: GuideProgress }>(
            `/businesses/${id}/action-summary`,
            {
                signal: controller.signal,
            },
        )
            .then((data) => {
                if (!alive || latestIdentity.current !== identity) return;
                setSummary(data.summary);
                if (epoch === guideEpoch.current) {
                    setProgress(data.guide_progress);
                    setDashboardProgress(data.dashboard_guide_progress);
                }
            })
            .catch(() => {
                if (alive && latestIdentity.current === identity) setError(true);
            })
            .finally(() => {
                if (alive && latestIdentity.current === identity) setLoading(false);
            });
        return () => {
            alive = false;
            controller.abort();
        };
    }, [id, identity, url, refreshKey]);

    useEffect(() => {
        const onFocus = () => {
            if (document.visibilityState === 'visible') refresh();
        };
        const timer = window.setInterval(onFocus, 60_000);
        window.addEventListener('focus', onFocus);
        document.addEventListener('visibilitychange', onFocus);
        return () => {
            window.clearInterval(timer);
            window.removeEventListener('focus', onFocus);
            document.removeEventListener('visibilitychange', onFocus);
        };
    }, [refresh]);

    // Inertia mutations can return to the same URL without remounting the layout.
    useEffect(() => {
        if (!id) return;
        return router.on?.('success', refresh);
    }, [id, refresh]);

    useEffect(() => {
        if (
            url.split('?')[0] === '/admin' &&
            progress?.status === 'new' &&
            !dashboardOpen &&
            !suppressAutoWelcome.current &&
            new URLSearchParams(url.split('?')[1]).get('walkthrough') !== 'dashboard' &&
            !document.querySelector('[role="dialog"]')
        )
            setGuideOpen(true);
    }, [url, progress?.status, dashboardOpen]);
    useEffect(() => {
        if (
            !loading &&
            !error &&
            new URLSearchParams(url.split('?')[1]).get('walkthrough') === 'dashboard' &&
            !requestedTour.current
        ) {
            requestedTour.current = true;
            suppressAutoWelcome.current = true;
            setGuideOpen(false);
            setDashboardOpen(true);
        }
    }, [url, loading, error]);

    return (
        <ExperienceContext.Provider
            value={{
                summary,
                loading,
                error,
                refresh,
                actionsHref,
                openGuide: () => setGuideOpen(true),
                openDashboardTour,
                tourTarget,
            }}
        >
            {children}
            {workspace && (
                <WelcomeGuide
                    key={workspace.business.id}
                    workspace={workspace}
                    progress={progress}
                    visible={guideOpen}
                    onHide={() => setGuideOpen(false)}
                    onWalkthrough={openDashboardTour}
                    onSaved={(next) => {
                        guideEpoch.current++;
                        setProgress(next);
                    }}
                />
            )}
            {workspace && (
                <DashboardTour
                    workspace={workspace}
                    progress={dashboardProgress}
                    visible={dashboardOpen}
                    onHide={closeDashboardTour}
                    onTargetChange={onTargetChange}
                    onSaved={(next) => {
                        guideEpoch.current++;
                        setDashboardProgress(next);
                    }}
                />
            )}
        </ExperienceContext.Provider>
    );
}

export function PendingActionsNavigation({ iconOnly }: { iconOnly: boolean }) {
    const experience = useContext(ExperienceContext);
    const { url } = usePage();
    if (!experience) return null;
    const { summary, loading, error, actionsHref } = experience;
    const count = error ? '!' : loading ? '…' : (summary?.total ?? 1);
    return (
        <Link
            data-tour="pending-actions"
            href={actionsHref}
            className={`admin-nav-link pending-nav${url.split('?')[0].endsWith('/actions') ? ' is-active' : ''}`}
            aria-current={url.split('?')[0].endsWith('/actions') ? 'page' : undefined}
            aria-label={`Pending actions${error ? ', could not refresh' : loading ? ', loading' : `, ${count}`}`}
            title={iconOnly ? `Pending actions (${count})` : undefined}
        >
            <i className="pi pi-inbox" aria-hidden="true" />
            <span className="admin-nav-label">Pending actions</span>
            <span className="pending-count" aria-hidden="true">
                {typeof count === 'number' && count > 99 ? '99+' : count}
            </span>
        </Link>
    );
}

export function GuideButton({ compact = false }: { compact?: boolean }) {
    const experience = useContext(ExperienceContext);
    const { props } = usePage();
    if (!props.workspace || !experience) return null;
    return (
        <button
            type="button"
            className={compact ? 'admin-text-link' : 'admin-button admin-button-secondary'}
            onClick={experience.openGuide}
        >
            <i className="pi pi-compass" aria-hidden="true" /> Take a tour
        </button>
    );
}

export function useDashboardTourTarget() {
    return useContext(ExperienceContext)?.tourTarget;
}

export function DashboardTourButton({ compact = false, header = false }: { compact?: boolean; header?: boolean }) {
    const experience = useContext(ExperienceContext);
    const { props } = usePage();
    if (!props.workspace || !experience) return null;
    return (
        <button
            type="button"
            className={
                header ? 'admin-header-tour' : compact ? 'admin-text-link' : 'admin-button admin-button-secondary'
            }
            onClick={experience.openDashboardTour}
            disabled={experience.loading}
        >
            <i className="pi pi-map" aria-hidden="true" />
            {header ? 'Dashboard tour' : 'Dashboard walkthrough'}
        </button>
    );
}

export function PendingActionRow({ item, relativeTo }: { item: PendingAction; relativeTo?: string }) {
    const elapsed = relativeTo
        ? Math.max(0, new Date(relativeTo).getTime() - new Date(item.created_at).getTime())
        : undefined;
    const age =
        elapsed === undefined
            ? new Date(item.created_at).toISOString().slice(0, 10)
            : elapsed < 3_600_000
              ? `${Math.floor(elapsed / 60_000)}m ago`
              : elapsed < 86_400_000
                ? `${Math.floor(elapsed / 3_600_000)}h ago`
                : `${Math.floor(elapsed / 86_400_000)}d ago`;
    return (
        <li className="pending-action-row">
            <span className={`pending-action-icon is-${item.severity}`}>
                <i
                    className={`pi pi-${item.category === 'approvals' ? 'check-square' : item.category === 'invitations' ? 'envelope' : 'building'}`}
                    aria-hidden="true"
                />
            </span>
            <div className="pending-action-copy">
                <span className="pending-action-meta">
                    {item.category}
                    {item.branch_name ? ` · ${item.branch_name}` : ' · Workspace'}
                    {item.created_at && (
                        <time dateTime={item.created_at} title={item.created_at}>
                            {' '}
                            · {age}
                        </time>
                    )}
                </span>
                <h3>{item.title}</h3>
                <p>{item.description}</p>
            </div>
            <Link href={item.href} className="admin-text-link">
                {item.label} <i className="pi pi-arrow-up-right" aria-hidden="true" />
            </Link>
        </li>
    );
}

export function PendingActionsPanel() {
    const experience = useContext(ExperienceContext);
    if (!experience) return null;
    const { summary, loading, error, refresh, actionsHref } = experience;
    return (
        <section className="admin-panel pending-panel" aria-labelledby="pending-panel-title" aria-busy={loading}>
            <div className="admin-panel-heading" data-tour="attention">
                <div>
                    <span className="admin-eyebrow">YOUR WORKSPACE, IN ORDER</span>
                    <h2 id="pending-panel-title">
                        Needs your attention{' '}
                        {!loading && !error && summary && (
                            <span className="pending-heading-count">{summary.total}</span>
                        )}
                    </h2>
                </div>
                <div className="admin-actions">
                    <DashboardTourButton />
                    <GuideButton />
                    <Link href={actionsHref} className="admin-text-link">
                        View all <i className="pi pi-arrow-right" aria-hidden="true" />
                    </Link>
                </div>
            </div>
            {error ? (
                <div className="pending-state" role="status">
                    <p>We couldn’t refresh your pending actions.</p>
                    <button type="button" className="admin-text-link" onClick={refresh}>
                        Try again
                    </button>
                </div>
            ) : loading ? (
                <div className="pending-skeleton" role="status" aria-label="Loading pending actions">
                    <span />
                    <span />
                </div>
            ) : !summary ? (
                <div className="pending-state">
                    <i className="pi pi-building" aria-hidden="true" />
                    <h3>Give your business a home</h3>
                    <p>Complete setup to start managing your team and branches.</p>
                    <Link href="/admin/actions" className="admin-text-link">
                        Continue setup →
                    </Link>
                </div>
            ) : summary.items.length > 0 ? (
                <ul className="pending-action-list">
                    {summary.items.slice(0, 5).map((item) => (
                        <PendingActionRow key={item.key} item={item} relativeTo={summary.generated_at} />
                    ))}
                </ul>
            ) : (
                <div className="pending-state is-clear">
                    <i className="pi pi-check-circle" aria-hidden="true" />
                    <h3>You’re all caught up</h3>
                    <p>No administrative actions need your attention in this scope.</p>
                </div>
            )}
        </section>
    );
}
