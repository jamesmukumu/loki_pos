// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen, within } from '@testing-library/react';
import type { AnchorHTMLAttributes } from 'react';
import Inventory from '../pages/Admin/Inventory';
import { screens } from '../pages/Admin/fixtures';

const page = vi.hoisted(() => ({ url: '/admin' }));
vi.mock('@inertiajs/react', () => ({
    Head: () => null,
    Link: (props: AnchorHTMLAttributes<HTMLAnchorElement>) => <a {...props} />,
    usePage: () => ({ url: page.url, props: { auth: { user: { name: 'Alex', email: 'alex@example.com' } } } }),
}));

beforeEach(() => {
    localStorage.clear();
    vi.stubGlobal(
        'matchMedia',
        vi.fn().mockImplementation(() => ({ matches: false, addEventListener: vi.fn(), removeEventListener: vi.fn() })),
    );
});
afterEach(() => {
    cleanup();
    vi.unstubAllGlobals();
});

describe('static inventory workspace', () => {
    it('groups all inventory navigation under one parent with expandable children and grandchildren', () => {
        page.url = '/admin/inventory/transfers';
        render(<Inventory />);
        const nav = within(screen.getByRole('navigation', { name: 'Inventory navigation' }));
        const parent = nav.getByRole('button', { name: 'Inventory & Stock' });
        expect(parent.getAttribute('aria-expanded')).toBe('true');
        expect(nav.getByRole('button', { name: 'Stock Control' }).getAttribute('aria-expanded')).toBe('true');
        expect(nav.getByRole('link', { name: 'Transfers' }).getAttribute('aria-current')).toBe('page');
        expect(nav.queryByRole('link', { name: 'Products' })).toBeNull();
        fireEvent.click(nav.getByRole('button', { name: 'Catalogue' }));
        expect(nav.getByRole('link', { name: 'Products' })).toBeDefined();
        expect(nav.getByRole('link', { name: 'Lots & Serials' })).toBeDefined();
        fireEvent.click(parent);
        expect(nav.queryByRole('link')).toBeNull();
        fireEvent.click(parent);
        expect(nav.getByRole('link', { name: 'Transfers' })).toBeDefined();
    });

    it('opens the inventory hierarchy from its collapsed sidebar icon', () => {
        localStorage.setItem('loki-pos-sidebar-collapsed', 'true');
        page.url = '/admin/inventory/stocktaking';
        render(<Inventory />);
        const nav = within(screen.getByRole('navigation', { name: 'Inventory navigation' }));
        expect(nav.queryByRole('link')).toBeNull();
        fireEvent.click(nav.getByRole('button', { name: 'Inventory & Stock' }));
        expect(nav.getByRole('link', { name: 'Stocktaking' }).getAttribute('aria-current')).toBe('page');
        expect(localStorage.getItem('loki-pos-sidebar-collapsed')).toBe('false');
    });

    it.each(screens)('renders $title with its active navigation and sample-data disclosure', (item) => {
        page.url = item.path;
        render(<Inventory />);
        expect(screen.getByRole('heading', { level: 1, name: item.title })).toBeDefined();
        const nav = within(screen.getByRole('navigation', { name: 'Inventory navigation' }));
        expect(nav.getByRole('link', { name: item.title }).getAttribute('aria-current')).toBe('page');
        expect(screen.getByText('SAMPLE DATA')).toBeDefined();
        expect(document.querySelector('form')).toBeNull();
    });

    it('opens a product drawer with editable preview inputs and no enabled save or upload action', async () => {
        page.url = '/admin/inventory/products';
        render(<Inventory />);
        fireEvent.click(screen.getByRole('button', { name: 'Add product' }));
        const dialog = within(await screen.findByRole('dialog'));
        fireEvent.change(dialog.getByLabelText('Product name'), { target: { value: 'Test item' } });
        expect((dialog.getByLabelText('Product name') as HTMLInputElement).value).toBe('Test item');
        expect(dialog.getByText('Preview only—changes are not saved.')).toBeDefined();
        expect((dialog.getByRole('button', { name: 'Save · preview only' }) as HTMLButtonElement).disabled).toBe(true);
        expect(
            (dialog.getByRole('button', { name: 'Upload images · coming later' }) as HTMLButtonElement).disabled,
        ).toBe(true);
        fireEvent.click(dialog.getByRole('button', { name: 'Close preview' }));
    });

    it('keeps expected quantities out of the blind-count preview and does not enable scanning or saving', async () => {
        page.url = '/admin/inventory/stocktaking';
        render(<Inventory />);
        fireEvent.click(screen.getByRole('button', { name: 'Preview blind count' }));
        const dialog = within(await screen.findByRole('dialog'));
        expect(dialog.getByText('Blind count · expected quantities are hidden.')).toBeDefined();
        expect(dialog.getByLabelText('Counted quantity')).toBeDefined();
        expect(dialog.queryByText('On hand')).toBeNull();
        expect(
            (dialog.getByRole('button', { name: 'Camera scanning unavailable' }) as HTMLButtonElement).disabled,
        ).toBe(true);
        expect((dialog.getByRole('button', { name: 'Save · preview only' }) as HTMLButtonElement).disabled).toBe(true);
    });

    it('switches purchasing tabs and filters only the local sample catalogue', () => {
        page.url = '/admin/inventory/purchasing';
        const { unmount } = render(<Inventory />);
        fireEvent.click(screen.getByRole('tab', { name: 'Suppliers' }));
        expect(screen.getByRole('table', { name: 'Suppliers' })).toBeDefined();
        expect(screen.getByRole('button', { name: 'Add supplier' })).toBeDefined();
        unmount();
        page.url = '/admin/inventory/products';
        render(<Inventory />);
        fireEvent.change(screen.getByRole('textbox', { name: 'Search products' }), { target: { value: 'TEE-SGE-M' } });
        const table = within(screen.getByRole('table', { name: 'Product catalogue' }));
        expect(table.getByText('Everyday cotton tee')).toBeDefined();
        expect(table.queryByText('Ceramic coffee mug')).toBeNull();
    });
});
