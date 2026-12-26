// @vitest-environment jsdom
import { afterEach, describe, expect, it, vi } from 'vitest';
import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { Provider } from 'react-redux';
import type { AnchorHTMLAttributes } from 'react';
import Complete from '../pages/Applications/Complete';
import { makeStore } from '../store';
import { reconcileServer } from '../store/applicationSlice';
import { applicationValues, type ApplicationRecord } from '../types/application';

vi.mock('../store/Provider', () => ({ useDraftReady: () => true }));
vi.mock('@inertiajs/react', () => ({
    Head: () => null,
    Link: (props: AnchorHTMLAttributes<HTMLAnchorElement>) => <a {...props} />,
    Form: () => <button>Log out</button>,
}));

const application: ApplicationRecord = {
    id: 1,
    institution_name: 'Corner Shop',
    institution_email: 'shop@example.com',
    institution_primary_phone: '+254712345678',
    institution_secondary_phone: null,
    business_type: 'Other',
    institution_number_of_employees: 2,
    common_payment_option_used: 'Mpesa',
    has_requested_demo: false,
    plans_id: 5,
    is_application_complete: true,
    completed_step: 3,
    revision: 3,
    application_ref: '2136731393785335808',
    plan: { name: 'Bronze' },
};

function mount() {
    const store = makeStore('1');
    store.dispatch(reconcileServer({ revision: 2, values: applicationValues(application, { email: '', phone: '' }) }));
    render(
        <Provider store={store}>
            <Complete application={application} auth={{ user: { id: 1, name: 'Alex', email: 'alex@example.com' } }} />
        </Provider>,
    );
    return store;
}

afterEach(() => {
    cleanup();
    vi.restoreAllMocks();
});

describe('application completion', () => {
    it('shows a compact confirmation and clears the local draft', () => {
        const store = mount();
        expect(screen.getByRole('heading', { level: 1, name: 'Application submitted' })).toBeDefined();
        expect(screen.getByText('Bronze')).toBeDefined();
        expect(screen.getByText('No payment has been taken.')).toBeDefined();
        expect(screen.getByRole('link', { name: /Back to Loki POS/ }).getAttribute('href')).toBe('/');
        expect(screen.queryByText(/THREE SMALL STEPS|next chapter|Keep this handy/)).toBeNull();
        expect(store.getState().draft).toBeNull();
    });

    it('copies the full Snowflake reference without losing precision', async () => {
        const user = userEvent.setup();
        const copy = vi.spyOn(navigator.clipboard, 'writeText').mockResolvedValue();
        mount();
        await user.click(screen.getByRole('button', { name: 'Copy application reference' }));
        expect(copy).toHaveBeenCalledWith('2136731393785335808');
        expect(await screen.findByText('Copied!')).toBeDefined();
    });

    it('keeps the reference available when clipboard access fails', async () => {
        const user = userEvent.setup();
        vi.spyOn(navigator.clipboard, 'writeText').mockRejectedValue(new Error('Clipboard blocked'));
        mount();
        await user.click(screen.getByRole('button', { name: 'Copy application reference' }));
        expect(await screen.findByText('Select and copy the reference below.')).toBeDefined();
        expect(screen.getByText(application.application_ref)).toBeDefined();
    });
});
