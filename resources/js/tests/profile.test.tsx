// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen } from '@testing-library/react';
import { useState, type ReactNode } from 'react';
import Profile from '../pages/Admin/Profile';
import type { Workspace } from '../types/workspace';

const state = vi.hoisted(() => ({ put: vi.fn(), errors: {} as Record<string, string>, processing: false }));
vi.mock('../layouts/AdminLayout', () => ({
    default: ({ title, children }: { title: string; children: ReactNode }) => (
        <main>
            <h1>{title}</h1>
            {children}
        </main>
    ),
}));
vi.mock('@inertiajs/react', () => ({
    useForm: (initial: { name: string; phone_number: string }) => {
        const [data, setData] = useState(initial);
        return {
            data,
            errors: state.errors,
            processing: state.processing,
            clearErrors: () => {},
            reset: () => setData(initial),
            setData: (key: 'name' | 'phone_number', value: string) => setData((old) => ({ ...old, [key]: value })),
            put: (url: string) => state.put(url, data),
        };
    },
}));
const profile = {
    id: '25',
    name: 'Alex Owner',
    email: 'alex@example.test',
    phone_number: '+254712345678',
    created_at: '2026-12-26T10:00:00Z',
};
const workspace: Workspace = {
    business: {
        id: '90071992547409931',
        name: 'Loki Shop',
        currency: 'KES',
        timezone: 'Africa/Nairobi',
        entitlement_status: 'provisional',
        authz_revision: '1',
    },
    membership: { id: '90071992547409932', user_id: '25', status: 'active', authz_revision: '1' },
    branches: [],
    grants: [{ key: 'profile.update', branch_id: '0' }],
    owner: true,
};
beforeEach(() => {
    state.put.mockReset();
    state.errors = {};
    state.processing = false;
});
afterEach(cleanup);

describe('personal profile', () => {
    it('shows a read-only profile without a workspace, edit controls or deletion controls', () => {
        render(<Profile profile={profile} can_edit_profile={false} />);
        expect(screen.getByRole('heading', { name: 'My profile' })).toBeDefined();
        expect(screen.getByText(/Your profile is read-only/)).toBeDefined();
        expect(screen.getAllByText(profile.email).length).toBeGreaterThan(0);
        expect(screen.getByText(profile.phone_number)).toBeDefined();
        expect(screen.queryByRole('button', { name: 'Edit profile' })).toBeNull();
        expect(document.querySelector('form')).toBeNull();
        expect(screen.queryByText(/delete account/i)).toBeNull();
    });

    it('lets an authorized owner submit only their name and phone with a string business reference', () => {
        render(<Profile profile={profile} workspace={workspace} can_edit_profile />);
        fireEvent.click(screen.getByRole('button', { name: 'Edit profile' }));
        fireEvent.change(screen.getByRole('textbox', { name: 'Name' }), { target: { value: 'Alex Updated' } });
        fireEvent.change(screen.getByRole('textbox', { name: 'Phone number' }), { target: { value: '+254799112233' } });
        expect(screen.queryByRole('textbox', { name: 'Login email' })).toBeNull();
        expect(screen.getByText('Your login email is read-only.')).toBeDefined();
        fireEvent.click(screen.getByRole('button', { name: 'Save changes' }));
        expect(state.put).toHaveBeenCalledWith('/businesses/90071992547409931/profile', {
            name: 'Alex Updated',
            phone_number: '+254799112233',
        });
    });

    it('discards edits on Cancel and resets after a server profile update', () => {
        const view = render(<Profile profile={profile} workspace={workspace} can_edit_profile />);
        fireEvent.click(screen.getByRole('button', { name: 'Edit profile' }));
        fireEvent.change(screen.getByRole('textbox', { name: 'Name' }), { target: { value: 'Discarded' } });
        fireEvent.click(screen.getByRole('button', { name: 'Cancel' }));
        fireEvent.click(screen.getByRole('button', { name: 'Edit profile' }));
        expect((screen.getByRole('textbox', { name: 'Name' }) as HTMLInputElement).value).toBe(profile.name);
        view.rerender(
            <Profile
                profile={{ ...profile, name: 'Saved Owner' }}
                workspace={workspace}
                can_edit_profile
                status="Profile updated successfully."
            />,
        );
        expect(screen.getByRole('status').textContent).toContain('Profile updated');
        expect(screen.getByRole('heading', { name: 'Saved Owner' })).toBeDefined();
        expect(screen.queryByRole('textbox')).toBeNull();
    });

    it('shows validation errors and prevents another submission while saving', () => {
        state.errors = { name: 'This name is already in use.' };
        state.processing = true;
        render(<Profile profile={profile} workspace={workspace} can_edit_profile />);
        fireEvent.click(screen.getByRole('button', { name: 'Edit profile' }));
        expect(screen.getByRole('alert').textContent).toContain('already in use');
        expect((screen.getByRole('button', { name: 'Saving…' }) as HTMLButtonElement).disabled).toBe(true);
        fireEvent.click(screen.getByRole('button', { name: 'Saving…' }));
        expect(state.put).not.toHaveBeenCalled();
    });
});
