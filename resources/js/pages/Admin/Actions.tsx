import { Link, router, usePage } from '@inertiajs/react';
import { useEffect } from 'react';
import { PendingActionRow, GuideButton } from '../../components/AdminExperience';
import AdminLayout from '../../layouts/AdminLayout';
import type { ActionSummary } from '../../types/adminExperience';

export default function Actions({
    action_summary: summary,
    action_category: category,
}: {
    action_summary: ActionSummary;
    action_category: string;
}) {
    const { url } = usePage();
    const path = url.split('?')[0];
    useEffect(() => {
        const refresh = () => {
            if (document.visibilityState === 'visible') router.reload({ only: ['action_summary'] });
        };
        const timer = window.setInterval(refresh, 60_000);
        window.addEventListener('focus', refresh);
        return () => {
            window.clearInterval(timer);
            window.removeEventListener('focus', refresh);
        };
    }, []);
    const pageHref = (page: number) => `?page=${page}&category=${encodeURIComponent(category)}`;
    return (
        <AdminLayout
            title="Pending actions"
            subtitle="A focused view of what needs your attention. Only actions available to your role appear here."
        >
            <section className="admin-panel pending-panel">
                <div className="admin-panel-heading">
                    <div>
                        <span className="admin-eyebrow">A LITTLE ORDER GOES A LONG WAY</span>
                        <h2>
                            Your action centre <span className="pending-heading-count">{summary.total}</span>
                        </h2>
                    </div>
                    <GuideButton />
                </div>
                <nav className="pending-filters" aria-label="Action categories">
                    {[
                        ['', 'All actions'],
                        ['invitations', 'Invitations'],
                        ['approvals', 'Approvals'],
                        ['setup', 'Setup'],
                        ['inventory', 'Inventory'],
                    ].map(([key, label]) => (
                        <Link
                            key={key}
                            href={`${path}?category=${key}`}
                            preserveScroll
                            className={category === key ? 'is-active' : ''}
                            aria-current={category === key ? 'page' : undefined}
                        >
                            {label}
                            {key && <span>{summary.counts[key] ?? 0}</span>}
                        </Link>
                    ))}
                </nav>
                {summary.items.length > 0 ? (
                    <ul className="pending-action-list">
                        {summary.items.map((item) => (
                            <PendingActionRow key={item.key} item={item} relativeTo={summary.generated_at} />
                        ))}
                    </ul>
                ) : (
                    <div className="pending-state is-clear">
                        <i className="pi pi-check-circle" aria-hidden="true" />
                        <h3>You’re all caught up</h3>
                        <p>No {category || 'administrative'} actions need your attention in this scope.</p>
                    </div>
                )}
                {(summary.page > 1 || summary.has_more) && (
                    <div className="admin-table-footer">
                        <span>Page {summary.page}</span>
                        <div className="admin-actions">
                            {summary.page > 1 && (
                                <Link href={pageHref(summary.page - 1)} className="admin-text-link">
                                    ← Previous
                                </Link>
                            )}
                            {summary.has_more && (
                                <Link href={pageHref(summary.page + 1)} className="admin-text-link">
                                    Next →
                                </Link>
                            )}
                        </div>
                    </div>
                )}
            </section>
        </AdminLayout>
    );
}
