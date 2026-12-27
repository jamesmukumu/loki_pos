// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { useState } from 'react';
import DashboardTour from '../components/DashboardTour';
import { dashboardTourSteps } from '../components/dashboardTourSteps';
import type { GuideProgress } from '../types/adminExperience';
import type { Workspace } from '../types/workspace';

const mocks = vi.hoisted(() => ({ request: vi.fn(), visit: vi.fn(), target: vi.fn() }));
vi.mock('@inertiajs/react', () => ({ router: { visit: mocks.visit } }));
vi.mock('../components/adminRequest', () => ({ adminJSON: mocks.request }));

const owner: Workspace = {
    business: {
        id: '90071992547409931',
        name: 'Loki shop',
        currency: 'KES',
        timezone: 'Africa/Nairobi',
        entitlement_status: 'provisional',
        authz_revision: '1',
    },
    membership: { id: '90071992547409932', user_id: '1', status: 'active', authz_revision: '1' },
    branches: [{ id: '90071992547409933', name: 'Main', code: 'MAIN', timezone: 'Africa/Nairobi', status: 'active' }],
    grants: [
        'branches.manage',
        'locations.manage',
        'staff.manage',
        'roles.manage',
        'ownership.transfer',
        'approvals.manage',
        'adjustments.approve',
        'audit.view',
    ].map((key) => ({ key, branch_id: '0' })),
    owner: true,
};
const initial: GuideProgress = { guide_key: 'admin-dashboard', version: 1, step_key: 'overview', status: 'new' };
function Harness({ start = initial, workspace = owner }: { start?: GuideProgress; workspace?: Workspace }) {
    const [progress, setProgress] = useState(start);
    const [visible, setVisible] = useState(true);
    return (
        <DashboardTour
            workspace={workspace}
            progress={progress}
            visible={visible}
            onHide={() => setVisible(false)}
            onSaved={setProgress}
            onTargetChange={mocks.target}
        />
    );
}
beforeEach(() => {
    mocks.request.mockReset().mockResolvedValue({ saved: true });
    mocks.visit.mockReset();
    mocks.target.mockReset();
});
afterEach(cleanup);

describe('admin dashboard walkthrough', () => {
    it('covers the available admin tasks and gives every action an illustration and instructions', () => {
        const steps = dashboardTourSteps(owner);
        expect(new Set(steps.map((step) => step.key)).size).toBe(steps.length);
        for (const key of [
            'settings',
            'business-settings',
            'branches',
            'locations',
            'staff',
            'invitations',
            'invitation-recovery',
            'ownership',
            'roles',
            'approvals',
            'approval-policies',
            'audit',
            'catalogue',
            'stock-control',
            'actions',
            'account',
        ])
            expect(steps.some((step) => step.key === key)).toBe(true);
        expect(
            steps.every(
                (step) => step.instructions.length === 3 && step.screen && step.action && step.art && step.target,
            ),
        ).toBe(true);
    });

    it('leaves out unavailable settings, team, approval and ownership tasks', () => {
        const steps = dashboardTourSteps({ ...owner, owner: false, grants: [] });
        expect(
            steps.some((step) =>
                ['settings', 'staff', 'roles', 'ownership', 'approvals', 'locations'].includes(step.key),
            ),
        ).toBe(false);
        expect(
            steps
                .filter((step) => step.href?.startsWith('/businesses/'))
                .every((step) => step.key === 'actions' || step.key === 'attention'),
        ).toBe(true);
    });

    it('requests the real sidebar target and saves Next and Back in a separate guide', async () => {
        render(<Harness start={{ ...initial, status: 'in_progress', step_key: 'settings' }} />);
        await screen.findByRole('heading', { name: 'Your settings are here' });
        expect(mocks.target).toHaveBeenLastCalledWith('settings');
        expect(screen.getByText('Choose the setting you want to manage.')).toBeDefined();
        fireEvent.click(screen.getByRole('button', { name: 'Next' }));
        await screen.findByRole('heading', { name: 'Update business details' });
        expect(mocks.target).toHaveBeenLastCalledWith('business-settings');
        expect(mocks.request).toHaveBeenLastCalledWith(
            '/businesses/90071992547409931/guide-progress/admin-dashboard',
            expect.objectContaining({ body: expect.stringContaining('"step_key":"business-settings"') }),
        );
        fireEvent.click(screen.getByRole('button', { name: 'Back' }));
        await screen.findByRole('heading', { name: 'Your settings are here' });
        expect(mocks.visit).not.toHaveBeenCalled();
    });

    it('highlights a visible control and clears the highlight when the tour closes', async () => {
        const target = document.createElement('button');
        target.dataset.tour = 'business-selector';
        target.getClientRects = () => [{ left: 100, top: 20, width: 160, height: 40 }] as unknown as DOMRectList;
        target.getBoundingClientRect = () =>
            ({ left: 100, top: 20, right: 260, bottom: 60, width: 160, height: 40 }) as DOMRect;
        document.body.append(target);
        try {
            render(<Harness start={{ ...initial, status: 'in_progress', step_key: 'business' }} />);
            await waitFor(() =>
                expect(document.querySelector<HTMLElement>('.dashboard-tour-focus')?.style.left).toBe('95px'),
            );
            fireEvent.click(screen.getByRole('button', { name: 'Skip for now' }));
            await waitFor(() => expect(document.querySelector('.dashboard-tour-focus')).toBeNull());
            expect(mocks.target).toHaveBeenLastCalledWith(undefined);
        } finally {
            target.remove();
        }
    });

    it('opens only the selected page after saving, without submitting its task', async () => {
        render(<Harness start={{ ...initial, status: 'in_progress', step_key: 'branches' }} />);
        await screen.findByRole('heading', { name: 'Add and manage branches' });
        fireEvent.click(screen.getByRole('button', { name: 'Open page' }));
        await waitFor(() =>
            expect(mocks.visit).toHaveBeenCalledWith('/businesses/90071992547409931/settings/branches'),
        );
        expect(mocks.request).toHaveBeenCalledTimes(1);
        expect(mocks.request.mock.calls[0][0]).toContain('/guide-progress/');
    });

    it('keeps progress on a failed save and records completion on Finish', async () => {
        mocks.request.mockRejectedValueOnce(new Error('offline')).mockResolvedValue({ saved: true });
        render(<Harness start={{ ...initial, status: 'in_progress', step_key: 'finish' }} />);
        await screen.findByRole('heading', { name: 'You know your way around' });
        fireEvent.click(screen.getByRole('button', { name: 'Finish' }));
        await screen.findByRole('alert');
        fireEvent.click(screen.getByRole('button', { name: 'Finish' }));
        await waitFor(() =>
            expect(mocks.request).toHaveBeenLastCalledWith(
                expect.any(String),
                expect.objectContaining({ body: expect.stringContaining('"status":"completed"') }),
            ),
        );
    });
});
