// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen, within, waitFor } from '@testing-library/react';
import type { AnchorHTMLAttributes } from 'react';
import Inventory from '../pages/Admin/InventoryWorkspace';
import { screens } from '../pages/Admin/navigation';
import type { Workspace } from '../types/workspace';

const page = vi.hoisted(() => ({ url: '/admin' }));
const navigate = vi.hoisted(() => ({ get: vi.fn(), reload: vi.fn() }));
vi.mock('@inertiajs/react', () => ({
    Head: () => null,
    Link: (props: AnchorHTMLAttributes<HTMLAnchorElement>) => <a {...props} />,
    router: navigate,
    usePage: () => ({ url: page.url, props: { auth: { user: { name: 'Alex', email: 'alex@example.com' } } } }),
}));
const workspace: Workspace = {
    business: {
        id: '90071992547409931',
        name: 'Live test shop',
        currency: 'KES',
        timezone: 'Africa/Nairobi',
        entitlement_status: 'provisional',
        authz_revision: '1',
    },
    membership: { id: '20', user_id: '10', status: 'active', authz_revision: '1' },
    branches: [{ id: '30', name: 'Real branch', code: 'MAIN', timezone: 'Africa/Nairobi', status: 'active' }],
    owner: true,
    grants: [
        'catalogue.view',
        'catalogue.manage',
        'catalogue.import',
        'catalogue.export',
        'catalogue.media.manage',
        'catalogue.identifiers.manage',
        'inventory.view',
        'purchasing.view',
        'suppliers.view',
        'suppliers.manage',
        'transfers.request',
        'counts.create',
        'counts.enter',
    ].map((key) => ({ key, branch_id: '0' })),
};
beforeEach(() => {
    localStorage.clear();
    navigate.get.mockReset();
    navigate.reload.mockReset();
    vi.stubGlobal(
        'matchMedia',
        vi.fn(() => ({ matches: false, addEventListener: vi.fn(), removeEventListener: vi.fn() })),
    );
    vi.stubGlobal(
        'fetch',
        vi
            .fn()
            .mockResolvedValue({ ok: true, json: async () => ({ document_id: '90071992547409939', state: 'active' }) }),
    );
});
afterEach(() => {
    cleanup();
    vi.unstubAllGlobals();
});

describe('live inventory workspace', () => {
    it('keeps all inventory navigation under one parent with children and grandchildren', () => {
        page.url = '/admin/inventory/transfers';
        render(<Inventory screen="transfers" businesses={[]} data={{}} />);
        const nav = within(screen.getByRole('navigation', { name: 'Inventory navigation' }));
        const parent = nav.getByRole('button', { name: 'Inventory & Stock' });
        expect(parent.getAttribute('aria-expanded')).toBe('true');
        expect(nav.getByRole('button', { name: 'Stock Control' }).getAttribute('aria-expanded')).toBe('true');
        expect(nav.getByRole('link', { name: 'Transfers' }).getAttribute('aria-current')).toBe('page');
        expect(nav.queryByRole('link', { name: 'Products' })).toBeNull();
        fireEvent.click(nav.getByRole('button', { name: 'Catalogue' }));
        expect(nav.getByRole('link', { name: 'Products' })).toBeDefined();
        fireEvent.click(parent);
        expect(nav.queryByRole('link')).toBeNull();
    });
    it('opens the hierarchy from the collapsed sidebar icon', () => {
        localStorage.setItem('loki-pos-sidebar-collapsed', 'true');
        page.url = '/admin/inventory/stocktaking';
        render(<Inventory screen="stocktaking" businesses={[]} data={{}} />);
        const nav = within(screen.getByRole('navigation', { name: 'Inventory navigation' }));
        expect(nav.queryByRole('link')).toBeNull();
        fireEvent.click(nav.getByRole('button', { name: 'Inventory & Stock' }));
        expect(nav.getByRole('link', { name: 'Stocktaking' }).getAttribute('aria-current')).toBe('page');
        expect(localStorage.getItem('loki-pos-sidebar-collapsed')).toBe('false');
    });
    it.each(screens)('renders $title without dummy records or sample disclosures', (item) => {
        page.url = item.path;
        render(<Inventory screen={item.key} businesses={[]} workspace={workspace} data={{}} />);
        expect(screen.getByRole('heading', { level: 1, name: item.title })).toBeDefined();
        expect(screen.queryByText('SAMPLE DATA')).toBeNull();
        expect(screen.queryByText(/Sample data|UI preview/)).toBeNull();
        expect(screen.queryByText('Everyday cotton tee')).toBeNull();
        expect(screen.queryByText('Ceramic coffee mug')).toBeNull();
    });
    it('renders only server products and submits an enabled product form', async () => {
        page.url = '/admin/inventory/products';
        render(
            <Inventory
                screen="products"
                businesses={[]}
                workspace={workspace}
                data={{
                    products: [
                        { id: '100', name: 'Actual server product', description: '', status: 'active', revision: '1' },
                    ],
                    variants: [
                        {
                            id: '101',
                            product_id: '100',
                            name: 'Default',
                            sku: 'ACTUAL-101',
                            status: 'active',
                            tracking: 'none',
                            revision: '1',
                        },
                    ],
                }}
            />,
        );
        expect(screen.getByText('Actual server product')).toBeDefined();
        expect(screen.getByText('ACTUAL-101')).toBeDefined();
        fireEvent.click(screen.getByRole('button', { name: 'Add product' }));
        const dialog = within(await screen.findByRole('dialog'));
        fireEvent.change(dialog.getByRole('textbox', { name: /Product name/ }), {
            target: { value: 'New live product' },
        });
        fireEvent.click(dialog.getByRole('button', { name: 'Save' }));
        await waitFor(() => expect(fetch).toHaveBeenCalled());
        const call = vi
            .mocked(fetch)
            .mock.calls.find(([url]) => typeof url === 'string' && url.endsWith('/catalogue/products'));
        expect(call?.[0]).toBe('/businesses/90071992547409931/inventory/catalogue/products');
        expect(JSON.parse(call?.[1]?.body as string).name).toBe('New live product');
    });
    it('keeps expected quantities and costs out of the blind counter screen', () => {
        page.url = '/admin/inventory/stocktaking';
        const counter = { ...workspace, owner: false, grants: [{ key: 'counts.enter', branch_id: '30' }] };
        render(
            <Inventory
                screen="stocktaking"
                businesses={[]}
                workspace={counter}
                data={{
                    detail: {
                        document: {
                            id: '400',
                            kind: 'count',
                            branch_id: '30',
                            reference: 'COUNT-400',
                            revision: '2',
                            status: 'counting',
                            generation: '1',
                        },
                        lines: [
                            {
                                id: '401',
                                variant_id: '101',
                                sku: 'COUNTED-ITEM',
                                name: 'Real item',
                                bucket: 'sellable',
                                conversion_id: '403',
                            },
                        ],
                        count_supervisor: false,
                        cost_visible: false,
                        assignments: [],
                        sessions: [],
                    },
                }}
            />,
        );
        expect(screen.getByText(/Blind count: expected stock/)).toBeDefined();
        expect(screen.queryByRole('columnheader', { name: 'Expected' })).toBeNull();
        expect(screen.queryByRole('columnheader', { name: 'Unit cost' })).toBeNull();
        expect(screen.queryByRole('button', { name: 'Review count line' })).toBeNull();
    });
    it('uses the server search instead of filtering sample data locally', () => {
        page.url = '/admin/inventory/products';
        render(<Inventory screen="products" businesses={[]} workspace={workspace} data={{}} />);
        fireEvent.change(screen.getByRole('textbox', { name: 'Search inventory' }), { target: { value: 'REAL-SKU' } });
        fireEvent.click(screen.getByRole('button', { name: 'Search' }));
        expect(navigate.get).toHaveBeenCalledWith(
            '/admin/inventory/products',
            expect.objectContaining({ search: 'REAL-SKU', page: 1 }),
            expect.any(Object),
        );
    });
});
