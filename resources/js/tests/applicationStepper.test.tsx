// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { act, cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { Provider } from 'react-redux';
import type { ReactNode } from 'react';
import { makeStore } from '../store';
import { fieldsChanged } from '../store/applicationSlice';
import type { ApplicationPageProps, ApplicationRecord } from '../types/application';
import Show from '../pages/Applications/Show';

const controls = vi.hoisted(() => ({
    errors: {} as Record<string, string>,
    submitted: vi.fn(),
    reload: vi.fn(),
    succeed: undefined as ((application: ApplicationRecord) => void) | undefined,
}));
vi.mock('../store/Provider', () => ({ useDraftReady: () => true }));
vi.mock('@inertiajs/react', () => ({
    Head: () => null,
    Link: ({ children, href }: { children: ReactNode; href: string }) => <a href={href}>{children}</a>,
    router: { reload: controls.reload },
    Form: ({
        children,
        transform,
        action,
        onSuccess,
    }: {
        children: ReactNode | ((state: { errors: Record<string, string>; processing: boolean }) => ReactNode);
        transform?: () => unknown;
        action: string;
        onSuccess?: (page: { props: { application: ApplicationRecord } }) => void;
    }) => {
        if (action.startsWith('/applications'))
            controls.succeed = (application) => onSuccess?.({ props: { application } });
        return (
            <form
                onSubmit={(event) => {
                    event.preventDefault();
                    controls.submitted(action, transform?.());
                }}
            >
                {typeof children === 'function' ? children({ errors: controls.errors, processing: false }) : children}
            </form>
        );
    },
}));

const record: ApplicationRecord = {
    id: 1,
    institution_name: 'Corner Shop',
    institution_email: 'shop@example.com',
    institution_primary_phone: '+254712345678',
    institution_secondary_phone: null,
    business_type: 'Other',
    institution_number_of_employees: 2,
    common_payment_option_used: 'Mpesa',
    has_requested_demo: false,
    plans_id: null,
    is_application_complete: false,
    completed_step: 1,
    revision: 1,
    application_ref: '2136731393785335808',
};
const props: ApplicationPageProps = {
    auth: { user: { id: 1, name: 'Alex Shopkeeper', email: 'alex@example.com' } },
    application: null,
    contact: { email: 'alex@example.com', phone: '+254712345678' },
    plans: [
        {
            id: 5,
            name: 'Free Plan',
            description: 'A fresh start.',
            inclusions: ['Core sales tools'],
            exclusions: [],
            currency: 'KES',
            annualListPrice: null,
            annualPayable: null,
            discountPercentage: 0,
        },
    ],
};

function mount(overrides: Partial<ApplicationPageProps> = {}) {
    const store = makeStore('1');
    render(
        <Provider store={store}>
            <Show {...props} {...overrides} />
        </Provider>,
    );
    return store;
}

beforeEach(() => {
    controls.errors = {};
    vi.clearAllMocks();
    controls.succeed = undefined;
});
afterEach(cleanup);

describe('application stepper', () => {
    it('locks future steps until the previous step has saved', () => {
        mount();
        expect((screen.getByRole('button', { name: /Business setup/ }) as HTMLButtonElement).disabled).toBe(true);
        expect((screen.getByRole('button', { name: /Choose a plan/ }) as HTMLButtonElement).disabled).toBe(true);
        expect((screen.getByLabelText('Business email') as HTMLInputElement).value).toBe('alex@example.com');
    });

    it('requires saving earlier edits before navigating forward', async () => {
        const user = userEvent.setup();
        mount({ application: record });
        await user.click(screen.getByRole('button', { name: /Step 1: Business details/ }));
        await user.type(screen.getByLabelText('Business name'), ' changed');
        await user.click(screen.getByRole('button', { name: /Business setup/ }));
        expect(screen.getByRole('heading', { level: 1 }).textContent).toBe('Business details');
        expect(screen.getByText('Save your changes with Continue before moving ahead.')).toBeDefined();
    });

    it('submits contact edits with their revision and without any owner ID', async () => {
        const user = userEvent.setup();
        mount();
        await user.type(screen.getByLabelText('Business name'), 'My Shop');
        await user.click(screen.getByRole('button', { name: 'Save & continue' }));
        expect(controls.submitted).toHaveBeenCalledWith('/applications/steps/1', {
            revision: 0,
            institution_name: 'My Shop',
            institution_email: 'alex@example.com',
            institution_primary_phone: '+254712345678',
            institution_secondary_phone: '',
        });
        expect(screen.getByRole('heading', { level: 1 }).textContent).toBe('Business details');
    });

    it('requires choosing an available seeded plan before final submission', async () => {
        const user = userEvent.setup();
        mount({ application: { ...record, completed_step: 2, revision: 2 } });
        const submit = screen.getByRole('button', { name: 'Submit application' }) as HTMLButtonElement;
        expect(submit.disabled).toBe(true);
        await user.click(screen.getByRole('radio', { name: /Free Plan/ }));
        expect(submit.disabled).toBe(false);
        await user.click(submit);
        expect(controls.submitted).toHaveBeenCalledWith('/applications/submissions', { revision: 2, plans_id: '5' });
    });

    it('shows the empty catalogue and disables submission', () => {
        mount({ application: { ...record, completed_step: 2 }, plans: [] });
        expect(screen.getByText('Our plans are getting ready.')).toBeDefined();
        expect((screen.getByRole('button', { name: 'Submit application' }) as HTMLButtonElement).disabled).toBe(true);
    });

    it('preserves annual price and discount details in the compact plan cards', () => {
        mount({
            application: { ...record, completed_step: 2 },
            plans: [
                {
                    ...props.plans[0],
                    name: 'Bronze',
                    annualListPrice: 25000,
                    annualPayable: 23000,
                    discountPercentage: 8,
                },
            ],
        });
        const card = screen.getByRole('radio', { name: /Bronze/ }).closest('label');
        expect(card?.textContent).toContain('23,000');
        expect(card?.textContent).toContain('25,000');
        expect(card?.textContent).toContain('Save 8%');
        expect(screen.getByText('Per year, paid upfront')).toBeDefined();
    });

    it('blocks final submission when earlier fields have unsaved edits', () => {
        const store = mount({ application: { ...record, completed_step: 2 } });
        act(() => {
            store.dispatch(fieldsChanged({ institution_name: 'Unsent name' }));
        });
        expect(
            screen.getByText('You have unsaved changes in an earlier step. Go back and save them before submitting.'),
        ).toBeDefined();
        expect((screen.getByRole('button', { name: 'Submit application' }) as HTMLButtonElement).disabled).toBe(true);
    });

    it('keeps the page focused on one heading and removes promotional copy', () => {
        mount();
        expect(screen.getAllByRole('heading', { level: 1 })).toHaveLength(1);
        expect(
            screen.queryByText(/Small steps|Big possibilities|YOUR BUSINESS, YOUR WAY|Built for your next big thing/),
        ).toBeNull();
        expect(screen.getByText('Add your business contact details.')).toBeDefined();
    });

    it('advances only after a saved response and gives forward/back transitions keyboard focus', async () => {
        const user = userEvent.setup();
        const store = makeStore('1');
        const view = (application: ApplicationRecord | null) => (
            <Provider store={store}>
                <Show {...props} application={application} />
            </Provider>
        );
        const { container, rerender } = render(view(null));
        await user.type(screen.getByLabelText('Business name'), 'Corner Shop');
        await user.click(screen.getByRole('button', { name: 'Save & continue' }));
        expect(screen.getByRole('heading', { level: 1 }).textContent).toBe('Business details');
        act(() => {
            controls.succeed?.(record);
            rerender(view(record));
        });
        const heading = screen.getByRole('heading', { level: 1 });
        expect(heading.textContent).toBe('Business setup');
        expect(document.activeElement).toBe(heading);
        expect(container.querySelector('.onboard-step-content')?.getAttribute('data-direction')).toBe('forward');
        expect(
            screen.getByRole('button', { name: /Step 1: Business details/ }).getAttribute('data-completed-now'),
        ).toBe('true');
        await user.click(screen.getByRole('button', { name: 'Back' }));
        expect(container.querySelector('.onboard-step-content')?.getAttribute('data-direction')).toBe('backward');
        expect(document.activeElement).toBe(screen.getByRole('heading', { level: 1 }));
        const content = container.querySelector('.onboard-step-content');
        await user.type(screen.getByLabelText('Business name'), ' updated');
        expect(container.querySelector('.onboard-step-content')).toBe(content);
    });

    it('preserves visible field validation and expanded plan terms', async () => {
        controls.errors = { institution_email: 'Please enter a valid business email.' };
        const first = mount();
        expect(screen.getByLabelText('Business email').getAttribute('aria-invalid')).toBe('true');
        expect(screen.getByText('Please enter a valid business email.')).toBeDefined();
        expect(first.getState().draft?.values.institution_email).toBe('alex@example.com');
        cleanup();
        controls.errors = {};
        const user = userEvent.setup();
        mount({ application: { ...record, completed_step: 2, revision: 2 } });
        await user.click(screen.getByRole('radio', { name: /Free Plan/ }));
        expect(screen.getByText('For your first two months')).toBeDefined();
        expect(screen.getByText('No payment is taken here.')).toBeDefined();
        const summary = screen.getByText('Everything in Free Plan');
        await user.click(summary);
        expect(summary.closest('details')?.open).toBe(true);
    });
});
