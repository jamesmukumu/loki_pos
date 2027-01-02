// @vitest-environment jsdom
import { afterEach, describe, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen } from '@testing-library/react';
import type { AnchorHTMLAttributes } from 'react';
import WorkspaceNavigation, { BusinessSelector } from '../components/WorkspaceNavigation';
import type { Workspace } from '../types/workspace';

const state = vi.hoisted(() => ({
    workspace: undefined as Workspace | undefined,
    url: '/businesses/90071992547409931/access/staff',
    put: vi.fn(),
}));
vi.mock('@inertiajs/react', () => ({
    Link: (props: AnchorHTMLAttributes<HTMLAnchorElement>) => <a {...props} />,
    usePage: () => ({
        url: state.url,
        props: {
            workspace: state.workspace,
            businesses: [
                { id: '90071992547409931', name: 'Main business' },
                { id: '90071992547409933', name: 'Other business' },
            ],
        },
    }),
    router: { put: state.put },
}));
function workspace(keys: string[]): Workspace {
    return {
        business: {
            id: '90071992547409931',
            name: 'Main business',
            currency: 'KES',
            timezone: 'Africa/Nairobi',
            entitlement_status: 'provisional',
            authz_revision: '1',
        },
        membership: { id: '90071992547409932', user_id: '1', status: 'active', authz_revision: '1' },
        branches: [],
        grants: keys.map((key) => ({ key, branch_id: '0' })),
        owner: false,
    };
}
afterEach(() => {
    cleanup();
    state.put.mockReset();
});

describe('workspace navigation', () => {
    it('offers setup without pretending an unactivated business has administration access', () => {
        state.workspace = undefined;
        render(<WorkspaceNavigation iconOnly={false} expandSidebar={() => {}} />);
        expect(screen.getByRole('link', { name: 'Set up workspace' }).getAttribute('href')).toBe('/admin/activation');
        expect(screen.queryByRole('button', { name: 'Users & Access' })).toBeNull();
    });
    it('shows only administration sections supported by the current capability snapshot', () => {
        state.workspace = workspace(['staff.manage']);
        render(<WorkspaceNavigation iconOnly={false} expandSidebar={() => {}} />);
        expect(screen.getByRole('link', { name: 'Staff' })).toBeDefined();
        expect(screen.getByRole('link', { name: 'Invitations' })).toBeDefined();
        expect(screen.queryByRole('link', { name: 'Roles & Permissions' })).toBeNull();
        expect(screen.queryByRole('button', { name: 'Settings' })).toBeNull();
    });
    it('uses the current snapshot after permissions are revoked and retains full Snowflake precision when switching business', () => {
        state.workspace = workspace(['roles.manage']);
        const { rerender } = render(<WorkspaceNavigation iconOnly={false} expandSidebar={() => {}} />);
        expect(screen.getByRole('link', { name: 'Roles & Permissions' })).toBeDefined();
        state.workspace = workspace([]);
        rerender(<WorkspaceNavigation iconOnly={false} expandSidebar={() => {}} />);
        expect(screen.queryByRole('link', { name: 'Roles & Permissions' })).toBeNull();
        render(<BusinessSelector />);
        fireEvent.change(screen.getByRole('combobox', { name: 'Active business' }), {
            target: { value: '90071992547409933' },
        });
        expect(state.put).toHaveBeenCalledWith(
            '/business-context',
            { business_id: '90071992547409933' },
            { preserveState: false, preserveScroll: false },
        );
    });
    it('expands the sidebar before revealing administration links from icon mode', () => {
        state.workspace = workspace(['staff.manage']);
        const expand = vi.fn();
        render(<WorkspaceNavigation iconOnly expandSidebar={expand} />);
        expect(screen.queryByRole('link', { name: 'Staff' })).toBeNull();
        fireEvent.click(screen.getByRole('button', { name: 'Users & Access' }));
        expect(expand).toHaveBeenCalledOnce();
    });
    it('opens Payments with its Settings link and hides it without business-wide permission', () => {
        state.url = '/businesses/90071992547409931/payments/settings';
        state.workspace = workspace(['payments.settings.manage']);
        const { rerender } = render(<WorkspaceNavigation iconOnly={false} expandSidebar={() => {}} />);
        expect(screen.getByRole('button', { name: 'Payments' }).getAttribute('aria-expanded')).toBe('true');
        const settings = screen.getByRole('link', { name: 'Settings' });
        expect(settings.getAttribute('href')).toBe(state.url);
        expect(settings.getAttribute('aria-current')).toBe('page');
        state.workspace = workspace([]);
        rerender(<WorkspaceNavigation iconOnly={false} expandSidebar={() => {}} />);
        expect(screen.queryByRole('button', { name: 'Payments' })).toBeNull();
        state.url = '/businesses/90071992547409931/access/staff';
    });
});
