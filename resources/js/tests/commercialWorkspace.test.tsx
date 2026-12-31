// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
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
    Dialog: ({ header, children, visible = true }: { header: string; children: ReactNode; visible?: boolean }) =>
        visible ? (
            <section role="dialog" aria-label={header}>
                {children}
            </section>
        ) : null,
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
    it('keeps optional sale amounts collapsed and shows tracking only for the selected product', () => {
        render(
            <Commercial
                workspace={workspace}
                businesses={[]}
                screen="sales"
                filters={filters}
                data={{
                    today: '2026-12-31',
                    locations: [{ id: '40', name: 'Shop shelf' }],
                    variants: [
                        { id: '41', name: 'Milk', tracking: 'none' },
                        { id: '42', name: 'Medicine', tracking: 'lot' },
                        { id: '43', name: 'Phone', tracking: 'serial' },
                    ],
                    lots: [{ id: '44', variant_id: '42', code: 'BATCH-A' }],
                    serials: [{ id: '45', variant_id: '43', code: 'PHONE-A' }],
                }}
            />,
        );
        fireEvent.click(screen.getByRole('button', { name: 'Record sale' }));
        const form = within(screen.getByRole('form', { name: 'Record sale' }));
        expect((form.getByLabelText('Stock location') as HTMLSelectElement).value).toBe('40');
        expect(form.getByLabelText('Order discount').closest('details')?.open).toBe(false);
        expect(form.queryByLabelText('Batch')).toBeNull();
        expect(form.queryByLabelText('Serial number')).toBeNull();
        fireEvent.change(form.getByLabelText('Product'), { target: { value: '42' } });
        fireEvent.change(form.getByLabelText('Batch'), { target: { value: '44' } });
        expect(form.queryByLabelText('Serial number')).toBeNull();
        fireEvent.change(form.getByLabelText('Product'), { target: { value: '43' } });
        expect(form.queryByLabelText('Batch')).toBeNull();
        expect((form.getByLabelText('Serial number') as HTMLSelectElement).value).toBe('');
        fireEvent.change(form.getByLabelText('Product'), { target: { value: '42' } });
        expect((form.getByLabelText('Batch') as HTMLSelectElement).value).toBe('');
    });
    it.each([
        ['customers', 'Record customer payment', 'Customer', 'customer_id', 'customers', 'Amina', 'Otieno'],
        [
            'supplier-finance',
            'Record supplier payment',
            'Supplier',
            'supplier_id',
            'suppliers',
            'Main wholesaler',
            'Other wholesaler',
        ],
    ])(
        'limits %s payment invoices to the selected account and clears previous selections',
        (page, action, label, partyKey, collection, first, second) => {
            render(
                <Commercial
                    workspace={workspace}
                    businesses={[]}
                    screen={page}
                    filters={filters}
                    data={{
                        [collection]: [
                            { id: '50', name: first },
                            { id: '51', name: second },
                        ],
                        invoices: [
                            { id: '60', [partyKey]: '50', reference: 'INV-A', balance_minor: '5000', status: 'posted' },
                            { id: '61', [partyKey]: '51', reference: 'INV-B', balance_minor: '7000', status: 'posted' },
                        ],
                    }}
                />,
            );
            fireEvent.click(screen.getByRole('button', { name: action }));
            const form = within(screen.getByRole('form'));
            fireEvent.change(form.getByLabelText(label), { target: { value: '50' } });
            const invoice = form.getByLabelText(page === 'customers' ? 'Invoice' : 'Supplier invoice');
            expect(within(invoice).getByRole('option', { name: /INV-A/ })).toBeTruthy();
            expect(within(invoice).queryByRole('option', { name: /INV-B/ })).toBeNull();
            fireEvent.change(invoice, { target: { value: '60' } });
            fireEvent.change(form.getByLabelText(label), { target: { value: '51' } });
            const changed = form.getByLabelText(page === 'customers' ? 'Invoice' : 'Supplier invoice');
            expect((changed as HTMLSelectElement).value).toBe('');
            expect(within(changed).queryByRole('option', { name: /INV-A/ })).toBeNull();
            expect(within(changed).getByRole('option', { name: /INV-B/ })).toBeTruthy();
        },
    );
    it('requires confirmation before sending a destructive entry', async () => {
        const fetcher = vi.fn().mockResolvedValue({ ok: true, json: async () => ({}) });
        vi.stubGlobal('fetch', fetcher);
        render(
            <Entry
                spec={{
                    title: 'Reverse payment',
                    endpoint: '/customer-receipts/60',
                    method: 'DELETE',
                    fields: [],
                    intent: 'destructive',
                }}
                close={() => {}}
                saved={() => {}}
            />,
        );
        fireEvent.click(within(screen.getByRole('form')).getByRole('button', { name: 'Save' }));
        expect(fetcher).not.toHaveBeenCalled();
        const dialogs = screen.getAllByRole('dialog');
        const confirm = within(dialogs[dialogs.length - 1]).getByRole('button', { name: 'Reverse payment' });
        expect(confirm.classList.contains('admin-button-danger')).toBe(true);
        fireEvent.click(confirm);
        await waitFor(() => expect(fetcher).toHaveBeenCalledTimes(1));
        expect(fetcher.mock.calls[0][1].method).toBe('DELETE');
    });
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
        fireEvent.click(screen.getByText('Record sale'));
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
        expect(screen.queryByText('Record customer payment')).toBeNull();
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
