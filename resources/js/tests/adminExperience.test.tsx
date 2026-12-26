// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { useState, type AnchorHTMLAttributes } from 'react';
import {
    AdminExperienceProvider,
    GuideButton,
    PendingActionsNavigation,
    PendingActionsPanel,
} from '../components/AdminExperience';
import ConfirmationDialog from '../components/ConfirmationDialog';
import WelcomeGuide from '../components/WelcomeGuide';
import AdminLayout from '../layouts/AdminLayout';
import WorkspaceNavigation from '../components/WorkspaceNavigation';
import { DashboardTourButton } from '../components/AdminExperience';
import type { GuideProgress } from '../types/adminExperience';
import type { Workspace } from '../types/workspace';

const state = vi.hoisted(() => ({
    props: {} as Record<string, unknown>,
    url: '/admin',
    request: vi.fn(),
    visit: vi.fn(),
}));
vi.mock('@inertiajs/react', () => ({
    Head: () => null,
    Link: (props: AnchorHTMLAttributes<HTMLAnchorElement>) => <a {...props} />,
    usePage: () => ({ props: state.props, url: state.url }),
    router: { visit: state.visit, on: () => () => {} },
}));
vi.mock('../components/adminRequest', () => ({ adminJSON: state.request }));

const workspace: Workspace = {
    business: {
        id: '90071992547409931',
        name: 'Loki Shop',
        currency: 'KES',
        timezone: 'Africa/Nairobi',
        entitlement_status: 'provisional',
        authz_revision: '1',
    },
    membership: { id: '90071992547409932', user_id: '1', status: 'active', authz_revision: '1' },
    branches: [],
    grants: [{ key: 'staff.manage', branch_id: '0' }],
    owner: false,
};
const summary = {
    total: 1,
    counts: { invitations: 1 },
    page: 1,
    has_more: false,
    generated_at: '2026-12-26T10:00:00Z',
    items: [
        {
            key: 'invitation:42',
            category: 'invitations',
            title: 'Invitation has expired',
            description: 'staff@example.test needs a fresh invitation.',
            branch_id: '0',
            branch_name: '',
            created_at: '2026-12-25T10:00:00Z',
            href: '/businesses/90071992547409931/access/invitations?record=42',
            label: 'Review invitation',
            severity: 'attention',
        },
    ],
};
const progress: GuideProgress = { guide_key: 'workspace-welcome', version: 1, step_key: 'welcome', status: 'new' };

beforeEach(() => {
    state.url = '/admin';
    state.props = { workspace };
    state.request.mockReset();
    state.visit.mockReset();
    state.request.mockResolvedValue({ summary, guide_progress: { ...progress, status: 'skipped' } });
});
afterEach(() => {
    cleanup();
    vi.unstubAllGlobals();
});

function GuideHarness({ initial = progress, member = workspace }: { initial?: GuideProgress; member?: Workspace }) {
    const [current, setCurrent] = useState(initial);
    const [visible, setVisible] = useState(true);
    return (
        <WelcomeGuide
            workspace={member}
            progress={current}
            visible={visible}
            onSaved={setCurrent}
            onHide={() => setVisible(false)}
        />
    );
}

describe('workspace guidance and attention', () => {
    it('shows View profile and Sign out in the account menu without tour links', () => {
        vi.stubGlobal(
            'matchMedia',
            vi.fn().mockImplementation(() => ({
                matches: false,
                addEventListener: vi.fn(),
                removeEventListener: vi.fn(),
            })),
        );
        render(
            <AdminLayout title="Workspace" subtitle="Account navigation">
                <p>Dashboard</p>
            </AdminLayout>,
        );
        fireEvent.click(document.querySelector<HTMLButtonElement>('.admin-account-button')!);
        const menu = within(document.getElementById('admin-account-menu')!);
        expect(menu.getByRole('link', { name: 'View profile' }).getAttribute('href')).toBe('/admin/profile');
        expect(menu.getByText('Sign out')).toBeDefined();
        expect(menu.queryByText('Take a tour')).toBeNull();
        expect(menu.queryByText('Dashboard walkthrough')).toBeNull();
        expect(within(screen.getByRole('banner')).getByRole('button', { name: 'Dashboard tour' })).toBeDefined();
    });
    it('keeps the dashboard tour visible in the header on an inventory subpage', async () => {
        state.url = '/admin/inventory/stock';
        vi.stubGlobal(
            'matchMedia',
            vi.fn().mockImplementation(() => ({
                matches: false,
                addEventListener: vi.fn(),
                removeEventListener: vi.fn(),
            })),
        );
        render(
            <AdminLayout title="Stock by Branch" subtitle="Inventory">
                <p>Stock content</p>
            </AdminLayout>,
        );
        const tour = within(screen.getByRole('banner')).getByRole('button', { name: 'Dashboard tour' });
        await waitFor(() => expect((tour as HTMLButtonElement).disabled).toBe(false));
        fireEvent.click(tour);
        expect(state.visit).toHaveBeenCalledWith('/admin?walkthrough=dashboard');
    });
    it('opens the actual settings menu for a resumed walkthrough and restores it on exit', async () => {
        state.props = {
            workspace: { ...workspace, grants: [...workspace.grants, { key: 'branches.manage', branch_id: '0' }] },
        };
        state.request.mockResolvedValue({
            summary,
            guide_progress: { ...progress, status: 'skipped' },
            dashboard_guide_progress: {
                guide_key: 'admin-dashboard',
                version: 1,
                status: 'in_progress',
                step_key: 'settings',
            },
        });
        render(
            <AdminExperienceProvider>
                <WorkspaceNavigation iconOnly={false} expandSidebar={() => {}} />
                <DashboardTourButton />
            </AdminExperienceProvider>,
        );
        expect(document.querySelector('[data-tour="settings"]')?.getAttribute('aria-expanded')).toBe('false');
        const start = screen.getByRole('button', { name: 'Dashboard walkthrough' });
        await waitFor(() => expect((start as HTMLButtonElement).disabled).toBe(false));
        fireEvent.click(start);
        await screen.findByRole('heading', { name: 'Your settings are here' });
        await waitFor(() =>
            expect(document.querySelector('[data-tour="settings"]')?.getAttribute('aria-expanded')).toBe('true'),
        );
        fireEvent.click(screen.getByRole('button', { name: 'Skip for now' }));
        await waitFor(() =>
            expect(document.querySelector('[data-tour="settings"]')?.getAttribute('aria-expanded')).toBe('false'),
        );
    });
    it('uses a focused confirmation dialog with a safe cancellation and a disabled in-flight action', async () => {
        const confirm = vi.fn();
        const cancel = vi.fn();
        const props = {
            visible: true,
            title: 'Cancel this invitation?',
            confirmLabel: 'Cancel invitation',
            cancelLabel: 'Keep invitation',
            busyLabel: 'Cancelling…',
            busy: false,
            onCancel: cancel,
            onConfirm: confirm,
        };
        const view = render(
            <ConfirmationDialog {...props}>
                <p>staff@example.test will lose this link.</p>
            </ConfirmationDialog>,
        );
        const dialog = within(await screen.findByRole('dialog'));
        await waitFor(() =>
            expect(document.activeElement).toBe(dialog.getByRole('button', { name: 'Keep invitation' })),
        );
        fireEvent.click(dialog.getByRole('button', { name: 'Keep invitation' }));
        expect(cancel).toHaveBeenCalledOnce();
        expect(confirm).not.toHaveBeenCalled();
        view.rerender(
            <ConfirmationDialog {...props} busy error="Access changed. Reload and try again.">
                <p>staff@example.test</p>
            </ConfirmationDialog>,
        );
        fireEvent.click(dialog.getByRole('button', { name: 'Cancelling…' }));
        expect(confirm).not.toHaveBeenCalled();
        expect(dialog.getByRole('alert').textContent).toContain('Access changed');
    });

    it('saves Next, Back, Skip and resumes the saved step with string workspace IDs', async () => {
        state.request.mockResolvedValue({ saved: true });
        render(<GuideHarness initial={{ ...progress, status: 'in_progress', step_key: 'context' }} />);
        await screen.findByRole('heading', { name: 'The right business. The right branch.' });
        fireEvent.click(screen.getByRole('button', { name: 'Next' }));
        await screen.findByRole('heading', { name: 'Every stock detail, together' });
        expect(state.request).toHaveBeenLastCalledWith(
            '/businesses/90071992547409931/guide-progress/workspace-welcome',
            expect.objectContaining({ method: 'PUT', body: expect.stringContaining('"step_key":"inventory"') }),
        );
        fireEvent.click(screen.getByRole('button', { name: 'Back' }));
        await screen.findByRole('heading', { name: 'The right business. The right branch.' });
        fireEvent.click(screen.getByRole('button', { name: 'Skip for now' }));
        await waitFor(() =>
            expect(state.request).toHaveBeenLastCalledWith(
                expect.any(String),
                expect.objectContaining({ body: expect.stringContaining('"status":"skipped"') }),
            ),
        );
    });

    it('filters the team step, marks inventory as a preview and finishes the guide', async () => {
        state.request.mockResolvedValue({ saved: true });
        render(<GuideHarness member={{ ...workspace, grants: [] }} />);
        for (const title of [
            'The right business. The right branch.',
            'Every stock detail, together',
            'Know what needs you next',
        ]) {
            fireEvent.click(screen.getByRole('button', { name: 'Next' }));
            await screen.findByRole('heading', { name: title });
        }
        expect(screen.queryByText('Give everyone the right access')).toBeNull();
        expect(screen.getByText(/STEP 4 OF 4/)).toBeDefined();
        fireEvent.click(screen.getByRole('button', { name: 'Finish' }));
        await waitFor(() =>
            expect(state.request).toHaveBeenLastCalledWith(
                expect.any(String),
                expect.objectContaining({ body: expect.stringContaining('"status":"completed"') }),
            ),
        );
    });

    it('keeps a failed guide save visible and allows retrying', async () => {
        state.request.mockRejectedValueOnce(new Error('offline')).mockResolvedValue({ saved: true });
        render(<GuideHarness />);
        fireEvent.click(screen.getByRole('button', { name: 'Next' }));
        expect((await screen.findByRole('alert')).textContent).toContain('couldn’t save');
        expect(screen.getByRole('heading', { name: 'Welcome to Loki Shop' })).toBeDefined();
        fireEvent.click(screen.getByRole('button', { name: 'Next' }));
        await screen.findByRole('heading', { name: 'The right business. The right branch.' });
    });

    it('shows the same live task in the dashboard and sidebar and supports replay', async () => {
        render(
            <AdminExperienceProvider>
                <PendingActionsNavigation iconOnly={false} />
                <PendingActionsPanel />
            </AdminExperienceProvider>,
        );
        await screen.findByText('Invitation has expired');
        expect(screen.getByRole('link', { name: 'Pending actions, 1' })).toBeDefined();
        expect(screen.queryByRole('dialog')).toBeNull();
        fireEvent.click(screen.getByRole('button', { name: 'Take a tour' }));
        await screen.findByRole('dialog');
    });

    it('automatically shows a new guide only on the workspace dashboard', async () => {
        state.request.mockResolvedValue({ summary, guide_progress: progress });
        const view = render(
            <AdminExperienceProvider>
                <GuideButton />
            </AdminExperienceProvider>,
        );
        await screen.findByRole('dialog');
        view.unmount();
        state.url = '/businesses/90071992547409931/access/staff';
        render(
            <AdminExperienceProvider>
                <GuideButton />
            </AdminExperienceProvider>,
        );
        await waitFor(() => expect(state.request).toHaveBeenCalledTimes(2));
        expect(screen.queryByRole('dialog')).toBeNull();
    });

    it('shows a retry state rather than an empty queue on errors', async () => {
        state.request.mockRejectedValueOnce(new Error('offline')).mockResolvedValue({
            summary: { ...summary, total: 0, items: [] },
            guide_progress: { ...progress, status: 'completed' },
        });
        render(
            <AdminExperienceProvider>
                <PendingActionsNavigation iconOnly />
                <PendingActionsPanel />
            </AdminExperienceProvider>,
        );
        fireEvent.click(await screen.findByRole('button', { name: 'Try again' }));
        await screen.findByText('You’re all caught up');
        expect(screen.getByRole('link', { name: 'Pending actions, 0' })).toBeDefined();
    });

    it('discards an old workspace response when context changes', async () => {
        let resolveOld!: (value: unknown) => void;
        state.request.mockImplementationOnce(
            () =>
                new Promise((resolve) => {
                    resolveOld = resolve;
                }),
        );
        const view = render(
            <AdminExperienceProvider>
                <PendingActionsPanel />
            </AdminExperienceProvider>,
        );
        state.props = { workspace: { ...workspace, business: { ...workspace.business, id: '90071992547409939' } } };
        state.request.mockResolvedValue({
            summary: { ...summary, total: 0, items: [] },
            guide_progress: { ...progress, status: 'completed' },
        });
        view.rerender(
            <AdminExperienceProvider>
                <PendingActionsPanel />
            </AdminExperienceProvider>,
        );
        await screen.findByText('You’re all caught up');
        resolveOld({ summary, guide_progress: progress });
        await waitFor(() => expect(screen.queryByText('Invitation has expired')).toBeNull());
    });
});
