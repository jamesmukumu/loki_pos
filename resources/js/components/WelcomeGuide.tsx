import { router } from '@inertiajs/react';
import { Dialog } from 'primereact/dialog';
import { useEffect, useMemo, useRef, useState } from 'react';
import type { GuideProgress } from '../types/adminExperience';
import { can, type Workspace } from '../types/workspace';
import { adminJSON } from './adminRequest';

export function GuideIllustration({ kind }: { kind: string }) {
    return (
        <svg className="welcome-guide-art" viewBox="0 0 420 200" fill="none" aria-hidden="true">
            <ellipse cx="210" cy="177" rx="150" ry="12" fill="currentColor" opacity=".06" />
            <circle cx="320" cy="52" r="29" fill="#dcebe4" />
            <circle cx="88" cy="136" r="40" fill="#ece6d7" />
            <rect x="111" y="28" width="198" height="143" rx="15" fill="#fff" stroke="#c9cbbf" />
            <path d="M111 60h198" stroke="#e1e2da" />
            <circle cx="127" cy="44" r="3" fill="#c4cdbf" />
            <circle cx="139" cy="44" r="3" fill="#e4d2ac" />
            <circle cx="151" cy="44" r="3" fill="#ccd8df" />
            {kind === 'context' ? (
                <g stroke="#18283e" strokeWidth="3">
                    <path d="M210 90v24m-55 0h110m-110 0v18m110-18v18" />
                    <rect x="193" y="74" width="34" height="25" rx="6" fill="#dcebe4" />
                    <rect x="138" y="132" width="34" height="25" rx="6" fill="#ede8dd" />
                    <rect x="248" y="132" width="34" height="25" rx="6" fill="#ede8dd" />
                </g>
            ) : kind === 'team' ? (
                <g>
                    <circle cx="180" cy="100" r="16" fill="#c8dcd3" />
                    <circle cx="238" cy="100" r="16" fill="#d8cdb5" />
                    <path
                        d="M151 147c0-32 58-32 58 0m0 0c0-32 58-32 58 0"
                        stroke="#18283e"
                        strokeWidth="6"
                        strokeLinecap="round"
                    />
                    <rect x="249" y="65" width="35" height="25" rx="8" fill="#18283e" />
                    <path d="m260 77 5 5 10-11" stroke="white" strokeWidth="2.5" />
                </g>
            ) : kind === 'inventory' ? (
                <g stroke="#18283e" strokeWidth="2.5">
                    <path d="M143 115h133m-133 39h133" />
                    <rect x="151" y="79" width="44" height="35" rx="3" fill="#dcebe4" />
                    <rect x="215" y="79" width="49" height="35" rx="3" fill="#ede8dd" />
                    <rect x="159" y="121" width="54" height="32" rx="3" fill="#ede8dd" />
                    <rect x="232" y="121" width="32" height="32" rx="3" fill="#dcebe4" />
                    <path d="M173 80v12m66-12v12m-53 30v12" />
                </g>
            ) : kind === 'actions' ? (
                <g>
                    <rect x="143" y="76" width="133" height="20" rx="5" fill="#f2eee4" />
                    <rect x="143" y="105" width="133" height="20" rx="5" fill="#e9f1ec" />
                    <rect x="143" y="134" width="95" height="14" rx="5" fill="#f0f0ea" />
                    <path d="m153 85 4 4 7-8m-11 34 4 4 7-8" stroke="#315747" strokeWidth="2" />
                    <path d="M178 86h75m-75 29h54" stroke="#8a958b" strokeWidth="3" strokeLinecap="round" />
                </g>
            ) : (
                <g>
                    <rect x="143" y="79" width="53" height="64" rx="8" fill="#18283e" />
                    <path d="M157 94v31h24" stroke="white" strokeWidth="5" strokeLinecap="round" />
                    <path d="M214 88h60m-60 18h43m-43 28h60" stroke="#b0bdb4" strokeWidth="6" strokeLinecap="round" />
                    <circle cx="302" cy="146" r="22" fill="#dcebe4" />
                    <path d="m293 146 6 6 12-14" stroke="#315747" strokeWidth="3" strokeLinecap="round" />
                </g>
            )}
        </svg>
    );
}

export default function WelcomeGuide({
    workspace,
    progress,
    visible,
    onHide,
    onSaved,
    onWalkthrough,
}: {
    workspace: Workspace;
    progress?: GuideProgress;
    visible: boolean;
    onHide: () => void;
    onSaved: (progress: GuideProgress) => void;
    onWalkthrough?: () => void;
}) {
    const base = `/businesses/${workspace.business.id}`;
    const teamHref = can(workspace, 'staff.manage') ? `${base}/access/staff` : `${base}/access/roles`;
    const steps = useMemo(
        () => [
            {
                key: 'welcome',
                title: `Welcome to ${workspace.business.name}`,
                text: 'A calmer place to manage your business. Let’s get you oriented, one small step at a time.',
                link: '',
                label: '',
            },
            {
                key: 'context',
                title: 'The right business. The right branch.',
                text: 'Use the selectors in the top bar to switch your workspace and branch context. You’ll only see places your role can access.',
                link: can(workspace, 'branches.manage') ? `${base}/settings/branches` : '',
                label: 'Explore branches',
            },
            {
                key: 'inventory',
                title: 'Every stock detail, together',
                text: 'Open Inventory & Stock in the sidebar to explore the catalogue, stock control, procurement and insights. These screens currently use sample data; stock operations arrive in the next batches.',
                link: '/admin/inventory/stock',
                label: 'Explore the inventory preview',
            },
            ...(can(workspace, 'staff.manage') || can(workspace, 'roles.manage')
                ? [
                      {
                          key: 'team',
                          title: 'Give everyone the right access',
                          text: 'Invite your team and assign roles with the right business or branch scope. Access controls are live, and changes take effect on the next request.',
                          link: teamHref,
                          label: can(workspace, 'staff.manage') ? 'Manage your team' : 'Review roles',
                      },
                  ]
                : []),
            {
                key: 'actions',
                title: 'Know what needs you next',
                text: 'Pending actions brings together approvals you can decide, invitation issues and setup gaps. The sidebar badge and dashboard stay in sync with your permissions.',
                link: `${base}/actions`,
                label: 'View pending actions',
            },
        ],
        [base, teamHref, workspace],
    );
    const [stepKey, setStepKey] = useState('welcome');
    const [saving, setSaving] = useState(false);
    const [error, setError] = useState(false);
    const wasVisible = useRef(false);
    const locked = useRef(false);
    const mounted = useRef(true);
    useEffect(() => {
        mounted.current = true;
        return () => {
            mounted.current = false;
        };
    }, []);
    useEffect(() => {
        if (visible && !wasVisible.current) {
            setStepKey(
                progress?.status === 'in_progress' && steps.some((step) => step.key === progress.step_key)
                    ? progress.step_key
                    : 'welcome',
            );
            setError(false);
        }
        wasVisible.current = visible;
    }, [visible, progress, steps]);
    const index = Math.max(
        0,
        steps.findIndex((step) => step.key === stepKey),
    );
    const step = steps[index];

    async function save(status: GuideProgress['status'], key = step.key, after?: () => void) {
        if (locked.current) return;
        locked.current = true;
        setSaving(true);
        setError(false);
        const next = { guide_key: 'workspace-welcome', version: 1, step_key: key, status };
        try {
            await adminJSON(`${base}/guide-progress/workspace-welcome`, { method: 'PUT', body: JSON.stringify(next) });
            if (!mounted.current) return;
            onSaved(next);
            setStepKey(key);
            after?.();
        } catch {
            if (mounted.current) setError(true);
        } finally {
            locked.current = false;
            if (mounted.current) setSaving(false);
        }
    }

    return (
        <Dialog
            visible={visible}
            onHide={() => {
                void save('skipped', step.key, onHide);
            }}
            header="A little guidance"
            className="pos-admin welcome-guide-dialog"
            modal
            blockScroll
            draggable={false}
            closable={!saving}
            closeOnEscape={!saving}
            dismissableMask={false}
        >
            <GuideIllustration kind={step.key} />
            <div className="welcome-guide-body">
                <p className="admin-eyebrow" aria-live="polite" aria-atomic="true">
                    YOUR LOKIPOS GUIDE · STEP {index + 1} OF {steps.length}
                </p>
                <h2>{step.title}</h2>
                <p>{step.text}</p>
                {onWalkthrough && (
                    <button
                        type="button"
                        className="admin-text-link welcome-walkthrough-link"
                        disabled={saving}
                        onClick={() => {
                            void save('completed', step.key, () => {
                                onHide();
                                onWalkthrough();
                            });
                        }}
                    >
                        <i className="pi pi-map" aria-hidden="true" />
                        Show me how to use the dashboard
                    </button>
                )}
                {step.link && (
                    <button
                        type="button"
                        className="admin-text-link"
                        disabled={saving}
                        onClick={() => {
                            void save('in_progress', step.key, () => {
                                onHide();
                                router.visit(step.link);
                            });
                        }}
                    >
                        {step.label} <i className="pi pi-arrow-up-right" aria-hidden="true" />
                    </button>
                )}
                {error && (
                    <p className="workspace-error" role="alert">
                        We couldn’t save your guide progress. Please try the action again.{' '}
                        <button type="button" className="admin-text-link" onClick={onHide}>
                            Close without saving
                        </button>
                    </p>
                )}
                <div className="welcome-guide-progress" aria-label={`Step ${index + 1} of ${steps.length}`}>
                    {steps.map((item, i) => (
                        <span key={item.key} className={i <= index ? 'is-complete' : ''} />
                    ))}
                </div>
                <div className="welcome-guide-controls">
                    <button
                        type="button"
                        className="admin-text-link"
                        disabled={saving}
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
                                disabled={saving}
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
                            disabled={saving}
                            onClick={() => {
                                if (index === steps.length - 1) void save('completed', step.key, onHide);
                                else void save('in_progress', steps[index + 1].key);
                            }}
                        >
                            {saving ? 'Saving…' : index === steps.length - 1 ? 'Finish' : 'Next'}{' '}
                            <i className="pi pi-arrow-right" aria-hidden="true" />
                        </button>
                    </div>
                </div>
            </div>
        </Dialog>
    );
}
