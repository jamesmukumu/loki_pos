// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen, within, waitFor } from '@testing-library/react';
import type { AnchorHTMLAttributes } from 'react';
import Inventory from '../pages/Admin/InventoryWorkspace';
import Editor from '../features/inventory/Editor';
import Media from '../features/inventory/Media';
import { screens } from '../pages/Admin/navigation';
import type { Workspace } from '../types/workspace';

const page = vi.hoisted(() => ({ url: '/admin', workspace: undefined as Workspace | undefined }));
const navigate = vi.hoisted(() => ({ get: vi.fn(), reload: vi.fn() }));
vi.mock('@inertiajs/react', () => ({
    Head: () => null,
    Link: (props: AnchorHTMLAttributes<HTMLAnchorElement>) => <a {...props} />,
    router: navigate,
    usePage: () => ({
        url: page.url,
        props: { workspace: page.workspace, auth: { user: { name: 'Alex', email: 'alex@example.com' } } },
    }),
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
    page.workspace = workspace;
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
    document.cookie = 'XSRF-TOKEN=; Max-Age=0; path=/';
});

describe('live inventory workspace', () => {
    it('shows the seven daily sections without nested sidebar groups', () => {
        page.workspace = {
            ...workspace,
            grants: [
                'catalogue.view',
                'inventory.view',
                'sales.fulfill',
                'credit.view',
                'purchasing.view',
                'reports.inventory.view',
            ].map((key) => ({ key, branch_id: '0' })),
        };
        page.url = '/admin/inventory/products';
        render(<Inventory screen="products" businesses={[]} workspace={page.workspace} data={{}} />);
        const nav = within(screen.getByRole('navigation', { name: 'Workspace navigation' }));
        expect(nav.getAllByRole('link').map((link) => link.getAttribute('aria-label'))).toEqual([
            'Dashboard',
            'Sales',
            'Products',
            'Stock',
            'Customers',
            'Suppliers',
            'Reports',
        ]);
        expect(nav.queryByRole('button')).toBeNull();
        expect(nav.getByRole('link', { name: 'Products' }).getAttribute('aria-current')).toBe('page');
    });
    it('keeps daily destinations accessible from the collapsed sidebar', () => {
        localStorage.setItem('loki-pos-sidebar-collapsed', 'true');
        page.url = '/admin/inventory/stocktaking';
        render(<Inventory screen="stocktaking" businesses={[]} workspace={workspace} data={{}} />);
        const nav = within(screen.getByRole('navigation', { name: 'Workspace navigation' }));
        expect(nav.getByRole('link', { name: 'Stock' }).getAttribute('aria-current')).toBe('page');
        fireEvent.click(screen.getByRole('button', { name: 'Expand sidebar' }));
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
        expect(dialog.queryByPlaceholderText('Generated on save')).toBeNull();
        expect(dialog.queryByRole('textbox', { name: /Product code|SKU/ })).toBeNull();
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

it.each([
    ['category', 'Category code'],
    ['brand', 'Brand code'],
    ['supplier', 'Supplier code'],
    ['conversion', 'Pack code'],
    ['variant', 'Product code'],
])('omits the generated %s identifier from create and edit forms', (mode, label) => {
    const { rerender } = render(
        <Editor
            editor={{ mode, title: 'Create record' }}
            base="/inventory"
            workspace={workspace}
            data={{}}
            branch="30"
            close={() => {}}
            saved={() => {}}
        />,
    );
    expect(screen.queryByRole('textbox', { name: label })).toBeNull();
    expect(screen.queryByPlaceholderText('Generated on save')).toBeNull();
    rerender(
        <Editor
            key="existing"
            editor={{ mode, title: 'Edit record', record: { code: 'LEGACY-CODE', sku: 'LEGACY-SKU' } }}
            base="/inventory"
            workspace={workspace}
            data={{}}
            branch="30"
            close={() => {}}
            saved={() => {}}
        />,
    );
    expect(screen.queryByRole('textbox', { name: label })).toBeNull();
});

it('keeps manufacturer and supplier identifiers editable', () => {
    const { rerender } = render(
        <Editor
            editor={{ mode: 'barcode', title: 'Assign barcode' }}
            base="/inventory"
            workspace={workspace}
            data={{}}
            branch="30"
            close={() => {}}
            saved={() => {}}
        />,
    );
    expect((screen.getByRole('textbox', { name: /Barcode value/ }) as HTMLInputElement).readOnly).toBe(false);
    rerender(
        <Editor
            key="mapping"
            editor={{ mode: 'mapping', title: 'Supplier mapping' }}
            base="/inventory"
            workspace={workspace}
            data={{}}
            branch="30"
            close={() => {}}
            saved={() => {}}
        />,
    );
    expect((screen.getByRole('textbox', { name: 'Supplier product code' }) as HTMLInputElement).readOnly).toBe(false);
});

it('preserves a revised pack identifier without exposing a code input', async () => {
    render(
        <Editor
            editor={{ mode: 'conversion', title: 'Pack conversion', initial: { variant_id: '101' } }}
            base="/inventory"
            workspace={workspace}
            data={{ conversion_options: [{ id: '102', variant_id: '101', code: 'OLD-PACK', factor: '12' }] }}
            branch="30"
            close={() => {}}
            saved={() => {}}
        />,
    );
    const select = screen.getByRole('combobox', { name: 'Existing pack to revise (optional)' });
    fireEvent.change(select, { target: { value: '102' } });
    expect(screen.queryByRole('textbox', { name: 'Pack code' })).toBeNull();
    expect((screen.getByRole('textbox', { name: /Base units in this pack/ }) as HTMLInputElement).value).toBe('12');
    fireEvent.change(select, { target: { value: '' } });
    expect((screen.getByRole('textbox', { name: /Base units in this pack/ }) as HTMLInputElement).value).toBe('1');
    fireEvent.change(select, { target: { value: '102' } });
    fireEvent.click(screen.getByRole('button', { name: 'Save' }));
    await waitFor(() => expect(fetch).toHaveBeenCalled());
    expect(JSON.parse(vi.mocked(fetch).mock.calls[0][1]?.body as string).code).toBe('OLD-PACK');
});

it.each([
    ['Choose CSV for preview', 'imports'],
    ['Preview image manifest', 'media-manifests'],
])('uses the current CSRF cookie for %s', async (label, resource) => {
    render(<Inventory screen="products" businesses={[]} workspace={workspace} data={{}} />);
    fireEvent.click(screen.getByRole('button', { name: 'Import CSV' }));
    document.cookie = 'XSRF-TOKEN=after-login%2Btoken; path=/';
    const file = new File(['name,sku,base_unit\nProduct,SKU-1,each'], 'catalogue.csv', { type: 'text/csv' });
    fireEvent.change(screen.getByLabelText(label), { target: { files: [file] } });
    await waitFor(() => expect(fetch).toHaveBeenCalled());
    const call = vi
        .mocked(fetch)
        .mock.calls.find(([url]) => typeof url === 'string' && url.endsWith(`/catalogue/${resource}`));
    expect(call).toBeDefined();
    const headers = new Headers(call?.[1]?.headers);
    expect(headers.get('X-XSRF-TOKEN')).toBe('after-login+token');
    expect(headers.has('X-CSRF-TOKEN')).toBe(false);
    expect(headers.get('Content-Type')).toBe('text/csv');
    expect(call?.[1]?.body).toBe(file);
});

it('reads the updated CSRF cookie between media initialization and binary upload', async () => {
    const bytes = new Uint8Array([1, 2, 3]).buffer;
    vi.stubGlobal('crypto', { subtle: { digest: vi.fn().mockResolvedValue(new ArrayBuffer(32)) } });
    const send = vi
        .fn()
        .mockImplementationOnce(async () => {
            document.cookie = 'XSRF-TOKEN=rotated-during-upload; path=/';
            return { ok: true, redirected: false, json: async () => ({ document_id: '500' }) };
        })
        .mockResolvedValue({ ok: true, redirected: false });
    vi.stubGlobal('fetch', send);
    document.cookie = 'XSRF-TOKEN=before-upload; path=/';
    render(
        <Media owner={{ id: '100', name: 'Product' }} base="/inventory" data={{}} close={() => {}} reload={() => {}} />,
    );
    const file = new File(['image'], 'photo.png', { type: 'image/png' });
    Object.defineProperty(file, 'arrayBuffer', { value: async () => bytes });
    fireEvent.change(screen.getByLabelText('Upload images'), { target: { files: [file] } });
    await waitFor(() => expect(send).toHaveBeenCalledTimes(2));
    expect(new Headers(send.mock.calls[0][1].headers).get('X-XSRF-TOKEN')).toBe('before-upload');
    const upload = send.mock.calls[1];
    expect(upload[0]).toBe('/inventory/assets/media/500');
    const headers = new Headers(upload[1].headers);
    expect(headers.get('X-XSRF-TOKEN')).toBe('rotated-during-upload');
    expect(headers.has('X-CSRF-TOKEN')).toBe(false);
    expect(headers.get('Content-Type')).toBe('application/octet-stream');
    expect(upload[1].body).toBe(bytes);
});
