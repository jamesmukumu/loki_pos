// @vitest-environment jsdom
import { afterEach, describe, expect, it, vi } from 'vitest';
import { cleanup, render, screen } from '@testing-library/react';
import type { AnchorHTMLAttributes } from 'react';
import SectionNavigation from '../components/SectionNavigation';
import { navigationGroups, visibleScreen } from '../pages/Admin/navigation';
import type { Workspace } from '../types/workspace';

vi.mock('@inertiajs/react', () => ({ Link: (props: AnchorHTMLAttributes<HTMLAnchorElement>) => <a {...props} /> }));
afterEach(cleanup);
const workspace = {
    branches: [{ id: '13' }],
    grants: [
        { key: 'inventory.view', branch_id: '13' },
        { key: 'transfers.view', branch_id: '13' },
    ],
} as Workspace;

describe('daily and contextual navigation', () => {
    it('keeps stock tools within Stock and highlights the original deep link', () => {
        render(<SectionNavigation url="/admin/inventory/transfers?record=50" workspace={workspace} />);
        expect(screen.getByRole('link', { name: 'Transfers' }).getAttribute('aria-current')).toBe('page');
        expect(screen.getByRole('link', { name: 'Stock levels' }).getAttribute('href')).toBe('/admin/inventory/stock');
        expect(screen.queryByRole('link', { name: 'Stock corrections' })).toBeNull();
    });
    it('removes links immediately when permissions are revoked', () => {
        const { rerender } = render(<SectionNavigation url="/admin/inventory/transfers" workspace={workspace} />);
        rerender(<SectionNavigation url="/admin/inventory/transfers" workspace={{ ...workspace, grants: [] }} />);
        expect(screen.queryByRole('link')).toBeNull();
        expect(visibleScreen({ ...workspace, grants: [] }, 'sales')).toBe(false);
    });
    it('provides a path to every specialist screen inside one daily section', () => {
        const screens = navigationGroups.flatMap((group) => group.screens);
        expect(new Set(screens).size).toBe(screens.length);
        expect(screens).toContain('tracking');
        expect(screens).toContain('supplier-finance');
        expect(screens).toContain('replenishment');
    });
});
