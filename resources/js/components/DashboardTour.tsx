import { router } from '@inertiajs/react';
import { Dialog } from 'primereact/dialog';
import { createPortal } from 'react-dom';
import { useEffect, useMemo, useRef, useState } from 'react';
import type { GuideProgress } from '../types/adminExperience';
import type { Workspace } from '../types/workspace';
import { adminJSON } from './adminRequest';
import { dashboardTourSteps, type DashboardTourStep } from './dashboardTourSteps';

function ActionIllustration({ step }: { step: DashboardTourStep }) {
    const nav =
        step.art === 'settings'
            ? ['Business', 'Branches', 'Locations']
            : step.art === 'team'
              ? ['Staff', 'Invitations', 'Roles']
              : step.art === 'inventory'
                ? ['Catalogue', 'Stock Control', 'Insights']
                : ['Overview', 'Pending actions', 'Settings'];
    return (
        <div className={`dashboard-tour-art art-${step.art}`} aria-hidden="true">
            <div className="tour-mini-window">
                <div className="tour-mini-bar">
                    <span />
                    <span />
                    <span />
                    <i className="pi pi-arrow-right" />
                </div>
                <div className="tour-mini-layout">
                    <div className="tour-mini-nav">
                        {nav.map((label) => (
                            <span
                                key={label}
                                className={
                                    step.screen.includes(label) || step.action.includes(label) ? 'is-selected' : ''
                                }
                            >
                                {label}
                            </span>
                        ))}
                    </div>
                    <div className="tour-mini-screen">
                        <strong>{step.screen}</strong>
                        <div className="tour-mini-lines">
                            <span />
                            <span />
                        </div>
                        <span className="tour-mini-action">
                            <i
                                className={`pi pi-${step.art === 'team' ? 'users' : step.art === 'settings' ? 'cog' : step.art === 'inventory' ? 'box' : step.art === 'context' ? 'building' : step.art === 'account' ? 'user' : 'check-circle'}`}
                            />
                            {step.action}
                        </span>
                    </div>
                </div>
            </div>
            <span className="tour-art-cursor">
                <svg viewBox="0 0 24 28" fill="none">
                    <path d="m3 2 17 15-9 1-4 8L3 2Z" fill="#18283e" stroke="white" strokeWidth="2" />
                </svg>
            </span>
        </div>
    );
}

type FocusRect = { left: number; top: number; width: number; height: number };

export default function DashboardTour({
    workspace,
    progress,
    visible,
    onHide,
    onSaved,
    onTargetChange,
}: {
    workspace: Workspace;
    progress?: GuideProgress;
    visible: boolean;
    onHide: () => void;
    onSaved: (progress: GuideProgress) => void;
    onTargetChange: (target?: string) => void;
}) {
    const steps = useMemo(() => dashboardTourSteps(workspace), [workspace]);
    const [stepKey, setStepKey] = useState('overview');
    const [rect, setRect] = useState<FocusRect>();
    const [busy, setBusy] = useState(false);
    const [error, setError] = useState(false);
    const opened = useRef(false);
    const locked = useRef(false);
    const alive = useRef(true);
    const index = Math.max(
        0,
        steps.findIndex((step) => step.key === stepKey),
    );
    const step = steps[index];
    useEffect(() => {
        alive.current = true;
        return () => {
            alive.current = false;
        };
    }, []);
    useEffect(() => {
        if (visible && !opened.current) {
            setStepKey(
                progress?.status === 'in_progress' && steps.some((item) => item.key === progress.step_key)
                    ? progress.step_key
                    : 'overview',
            );
            setError(false);
        }
        opened.current = visible;
    }, [visible, progress, steps]);
    useEffect(() => {
        onTargetChange(visible ? step.target : undefined);
    }, [visible, step.target, onTargetChange]);
    useEffect(() => () => onTargetChange(undefined), [onTargetChange]);
    useEffect(() => {
        if (!visible) {
            setRect(undefined);
            return;
        }
        setRect(undefined);
        let frame = 0;
        let active = true;
        let retries = 0;
        let observer: ResizeObserver | undefined;
        const measure = () => {
            if (!active) return;
            const target = document.querySelector<HTMLElement>(`[data-tour="${step.target}"]`);
            if (!target || target.getClientRects().length === 0) {
                setRect(undefined);
                if (retries++ < 12) frame = requestAnimationFrame(measure);
                return;
            }
            const sidebar = target.closest<HTMLElement>('.admin-sidebar');
            if (sidebar) {
                const bounds = target.getBoundingClientRect();
                const side = sidebar.getBoundingClientRect();
                if (bounds.top < side.top + 80 || bounds.bottom > Math.min(side.bottom, window.innerHeight * 0.45))
                    sidebar.scrollTop += bounds.top - side.top - 90;
            }
            const bounds = target.getBoundingClientRect();
            setRect({
                left: Math.max(4, bounds.left - 5),
                top: Math.max(4, bounds.top - 5),
                width: Math.min(window.innerWidth - Math.max(4, bounds.left - 5) - 4, bounds.width + 10),
                height: bounds.height + 10,
            });
            if (!observer && typeof ResizeObserver !== 'undefined') {
                observer = new ResizeObserver(measure);
                observer.observe(target);
            }
        };
        frame = requestAnimationFrame(measure);
        window.addEventListener('resize', measure);
        window.addEventListener('scroll', measure, true);
        return () => {
            active = false;
            cancelAnimationFrame(frame);
            observer?.disconnect();
            window.removeEventListener('resize', measure);
            window.removeEventListener('scroll', measure, true);
        };
    }, [visible, step.target]);

    async function save(status: GuideProgress['status'], key: string, after?: () => void) {
        if (locked.current) return;
        locked.current = true;
        setBusy(true);
        setError(false);
        const next: GuideProgress = { guide_key: 'admin-dashboard', version: 1, step_key: key, status };
        try {
            await adminJSON(`/businesses/${workspace.business.id}/guide-progress/admin-dashboard`, {
                method: 'PUT',
                body: JSON.stringify(next),
            });
            if (!alive.current) return;
            onSaved(next);
            setStepKey(key);
            after?.();
        } catch {
            if (alive.current) setError(true);
        } finally {
            locked.current = false;
            if (alive.current) setBusy(false);
        }
    }

    return (
        <>
            {visible &&
                rect &&
                createPortal(<div className="dashboard-tour-focus" style={rect} aria-hidden="true" />, document.body)}
            <Dialog
                visible={visible}
                header="Your dashboard, step by step"
                onHide={() => {
                    void save('skipped', step.key, onHide);
                }}
                className="pos-admin dashboard-tour-dialog"
                maskClassName={`dashboard-tour-mask${rect ? ' has-target' : ''}`}
                modal
                blockScroll
                draggable={false}
                closable={!busy}
                closeOnEscape={!busy}
                dismissableMask={false}
            >
                <ActionIllustration step={step} />
                <div className="dashboard-tour-body">
                    <p className="admin-eyebrow" aria-live="polite" aria-atomic="true">
                        DASHBOARD WALKTHROUGH · {index + 1} OF {steps.length}
                    </p>
                    <h2>{step.title}</h2>
                    <p>{step.text}</p>
                    <ol className="dashboard-tour-instructions">
                        {step.instructions.map((instruction) => (
                            <li key={instruction}>{instruction}</li>
                        ))}
                    </ol>
                    {!rect && (
                        <p className="tour-target-hint">
                            Use the illustration above if this control is outside your current view.
                        </p>
                    )}
                    {step.href && (
                        <button
                            type="button"
                            className="admin-text-link"
                            disabled={busy}
                            onClick={() => {
                                void save('in_progress', step.key, () => {
                                    onHide();
                                    router.visit(step.href!);
                                });
                            }}
                        >
                            Open page <i className="pi pi-arrow-up-right" aria-hidden="true" />
                        </button>
                    )}
                    {error && (
                        <p className="workspace-error" role="alert">
                            We couldn’t save your walkthrough progress. Try the action again, or{' '}
                            <button type="button" className="admin-text-link" onClick={onHide}>
                                close without saving
                            </button>
                            .
                        </p>
                    )}
                    <div
                        className="dashboard-tour-progress"
                        role="progressbar"
                        aria-label="Dashboard walkthrough progress"
                        aria-valuemin={1}
                        aria-valuemax={steps.length}
                        aria-valuenow={index + 1}
                    >
                        <span style={{ width: `${((index + 1) / steps.length) * 100}%` }} />
                    </div>
                    <div className="welcome-guide-controls">
                        <button
                            type="button"
                            className="admin-text-link"
                            disabled={busy}
                            onClick={() => {
                                void save('skipped', step.key, onHide);
                            }}
                        >
                            Skip for now
                        </button>
                        <div className="admin-actions">
                            {index > 0 && (
                                <button
                                    type="button"
                                    className="admin-button admin-button-secondary"
                                    disabled={busy}
                                    onClick={() => {
                                        void save('in_progress', steps[index - 1].key);
                                    }}
                                >
                                    Back
                                </button>
                            )}
                            <button
                                type="button"
                                className="admin-button"
                                disabled={busy}
                                onClick={() => {
                                    if (index === steps.length - 1) void save('completed', step.key, onHide);
                                    else void save('in_progress', steps[index + 1].key);
                                }}
                            >
                                {busy ? 'Saving…' : index === steps.length - 1 ? 'Finish' : 'Next'}{' '}
                                <i className="pi pi-arrow-right" aria-hidden="true" />
                            </button>
                        </div>
                    </div>
                </div>
            </Dialog>
        </>
    );
}
