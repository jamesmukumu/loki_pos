// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import type { ReactNode } from 'react';
import Commercial from '../pages/Admin/CommercialWorkspace';
import Entry from '../features/commercial/Entry';
import type { Workspace } from '../types/workspace';

const navigation = vi.hoisted(() => ({ get: vi.fn(), reload: vi.fn() }));
vi.mock('@inertiajs/react', () => ({ router: navigation }));
vi.mock('../layouts/AdminLayout', () => ({
    default: ({ children }: { children: ReactNode }) => <main>{children}</main>,
}));
vi.mock('primereact/dialog', () => ({
    Dialog: ({ header, children }: { header: string; children: ReactNode }) => (
        <section aria-label={header}>{children}</section>
    ),
}));
const workspace: Workspace = {
    business: {
        id: '9007199254740993',
        name: 'Retail',
        currency: 'KES',
        timezone: 'Africa/Nairobi',
        entitlement_status: 'active',
        authz_revision: '1',
    },
    membership: { id: '11', user_id: '12', status: 'active', authz_revision: '1' },
    branches: [{ id: '13', name: 'Main', code: 'MAIN', timezone: 'Africa/Nairobi', status: 'active' }],
    grants: [
        'sales.fulfill',
        'sales.return',
        'credit.view',
        'credit.issue',
        'credit.receipts.post',
        'supplier_finance.view',
        'supplier_finance.post',
        'purchasing.view',
        'reports.inventory.view',
    ].map((key) => ({ key, branch_id: '13' })),
    owner: false,
};
const filters = { branch_id: '13', page: 1 };
beforeEach(() => vi.clearAllMocks());
afterEach(() => {
    cleanup();
    vi.unstubAllGlobals();
});
describe('commercial workspace', () => {
    it.each(['sales', 'customers', 'supplier-finance', 'replenishment', 'reports'])(
        'renders %s with empty real data',
        (name) => {
            render(
                <Commercial
                    workspace={workspace}
                    businesses={[]}
                    screen={name}
                    filters={filters}
                    data={{ today: '2026-12-31' }}
                />,
            );
            expect(screen.getByLabelText('Branch')).toBeTruthy();
            expect(screen.queryByText(/sample data/i)).toBeNull();
        },
    );
    it('offers immediate sales and order entry separately', () => {
        render(
            <Commercial
                workspace={workspace}
                businesses={[]}
                screen="sales"
                filters={filters}
                data={{ today: '2026-12-31' }}
            />,
        );
        fireEvent.click(screen.getByText('Record immediate sale'));
        expect(screen.getByLabelText('Unit price')).toBeTruthy();
        expect(screen.getByLabelText('Stock location')).toBeTruthy();
    });
    it('hides payment actions without payment permission', () => {
        render(
            <Commercial
                workspace={{ ...workspace, grants: [{ key: 'credit.view', branch_id: '13' }] }}
                businesses={[]}
                screen="customers"
                filters={filters}
                data={{}}
            />,
        );
        expect(screen.queryByText('Record payment / deposit')).toBeNull();
        expect(screen.queryByText('New customer')).toBeNull();
    });
    it('encodes currency exactly and retries an ambiguous response with the same key', async () => {
        const fetcher = vi
            .fn()
            .mockRejectedValueOnce(new Error('Connection lost'))
            .mockResolvedValueOnce({ ok: true, json: async () => ({ document_id: '99' }) });
        vi.stubGlobal('fetch', fetcher);
        const saved = vi.fn();
        render(
            <Entry
                spec={{
                    title: 'Payment',
                    endpoint: '/customer-receipts',
                    fields: [{ key: 'amount_minor', label: 'Amount' }],
                    initial: { amount_minor: '0', customer_id: '9007199254740993' },
                }}
                close={() => {}}
                saved={saved}
            />,
        );
        fireEvent.change(screen.getByLabelText('Amount'), { target: { value: '90071992547409.93' } });
        fireEvent.click(screen.getByText('Save'));
        await waitFor(() => expect(screen.getByRole('alert').textContent).toContain('Connection lost'));
        fireEvent.click(screen.getByText('Save'));
        await waitFor(() => expect(saved).toHaveBeenCalledTimes(1));
        const first = fetcher.mock.calls[0][1] as { body: string; headers: Record<string, string> };
        const second = fetcher.mock.calls[1][1] as { headers: Record<string, string> };
        expect(JSON.parse(first.body)).toMatchObject({
            amount_minor: '9007199254740993',
            customer_id: '9007199254740993',
        });
        expect(first.headers['Idempotency-Key']).toBe(second.headers['Idempotency-Key']);
    });
});
