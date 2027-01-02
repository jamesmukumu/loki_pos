// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen, within } from '@testing-library/react';
import { useRef, useState, type AnchorHTMLAttributes, type ReactNode } from 'react';
import PaymentSettings from '../pages/Admin/PaymentSettings';
import type { Workspace } from '../types/workspace';

const state = vi.hoisted(() => ({ send: vi.fn() }));
vi.mock('../layouts/AdminLayout', () => ({
    default: ({ children }: { children: ReactNode }) => <main>{children}</main>,
}));
vi.mock('primereact/dialog', () => ({
    Dialog: ({ children, header, visible }: { children: ReactNode; header: string; visible: boolean }) =>
        visible ? (
            <section role="dialog" aria-label={header}>
                {children}
            </section>
        ) : null,
}));
vi.mock('@inertiajs/react', () => ({
    Link: (props: AnchorHTMLAttributes<HTMLAnchorElement>) => <a {...props} />,
    useForm: <T extends Record<string, unknown>>(initial: T) => {
        const [data, setData] = useState(initial);
        const [errors, setErrors] = useState<Record<string, string>>({});
        const transform = useRef<(value: T) => unknown>((value) => value);
        return {
            data,
            errors,
            processing: false,
            setData: (key: keyof T | T, value?: unknown) =>
                setData((old) => (typeof key === 'object' ? key : { ...old, [key]: value })),
            setError: (key: string, message: string) => setErrors((old) => ({ ...old, [key]: message })),
            clearErrors: () => setErrors({}),
            transform: (callback: (value: T) => unknown) => {
                transform.current = callback;
            },
            post: (url: string) => state.send('post', url, transform.current(data)),
            put: (url: string) => state.send('put', url, transform.current(data)),
            delete: (url: string) => state.send('delete', url),
        };
    },
}));
const workspace: Workspace = {
    business: {
        id: '90071992547409931',
        name: 'Loki Shop',
        currency: 'KES',
        timezone: 'Africa/Nairobi',
        entitlement_status: 'active',
        authz_revision: '1',
    },
    membership: { id: '21', user_id: '22', status: 'active', authz_revision: '1' },
    grants: [{ key: 'payments.settings.manage', branch_id: '0' }],
    branches: [],
    owner: true,
};
const cash = {
    payment_method_ref: '90071992547409935',
    method: 'cash',
    label: 'Cash',
    mode: 'manual',
    is_enabled: true,
    display_order: 0,
    payment_connection_ref: null,
};
const connection = {
    payment_connection_ref: '90071992547409937',
    provider: 'stripe',
    merchant_ref: 'merchant-test',
    environment: 'test',
    is_active: false,
    verification_status: 'unverified',
    last_checked_at: null,
};
const base = `/businesses/${workspace.business.id}/payments`;
beforeEach(() => state.send.mockReset());
afterEach(cleanup);

describe('payment settings', () => {
    it('shows the empty setup and prevents preferences being saved without an enabled method', () => {
        render(<PaymentSettings workspace={workspace} settings={null} methods={null} connections={null} />);
        expect(screen.getByText(/No payment methods configured/)).toBeDefined();
        expect((screen.getByRole('button', { name: 'Save preferences' }) as HTMLButtonElement).disabled).toBe(true);
        expect(screen.getByRole('link', { name: 'Settings' }).getAttribute('href')).toBe(`${base}/settings`);
        expect(screen.getByText(/Connections are saved as unverified/)).toBeDefined();
    });
    it('adds cash and edits a method using its complete numeric reference', () => {
        const view = render(<PaymentSettings workspace={workspace} settings={null} methods={[]} connections={[]} />);
        fireEvent.click(screen.getByRole('button', { name: 'Add payment method' }));
        const editor = within(screen.getByRole('dialog', { name: 'Add payment method' }));
        fireEvent.click(editor.getByRole('button', { name: 'Save method' }));
        expect(state.send).toHaveBeenLastCalledWith(
            'post',
            `${base}/methods`,
            expect.objectContaining({ method: 'cash', mode: 'manual', payment_connection_ref: null }),
        );
        view.unmount();
        render(<PaymentSettings workspace={workspace} settings={null} methods={[cash]} connections={[]} />);
        fireEvent.click(screen.getByRole('button', { name: 'Edit Cash' }));
        const edit = within(screen.getByRole('dialog', { name: 'Edit payment method' }));
        fireEvent.change(edit.getByLabelText('Checkout label'), { target: { value: 'Cash counter' } });
        fireEvent.click(edit.getByRole('button', { name: 'Save method' }));
        expect(state.send).toHaveBeenLastCalledWith(
            'put',
            `${base}/methods/${cash.payment_method_ref}`,
            expect.objectContaining({ label: 'Cash counter' }),
        );
    });
    it('keeps saved credentials unchanged unless replacement is explicitly selected', () => {
        render(<PaymentSettings workspace={workspace} settings={null} methods={[cash]} connections={[connection]} />);
        fireEvent.click(screen.getByRole('button', { name: 'Edit Stripe' }));
        const editor = within(screen.getByRole('dialog', { name: 'Edit provider connection' }));
        expect(editor.queryByLabelText('Secret Key')).toBeNull();
        fireEvent.click(editor.getByRole('button', { name: 'Save connection' }));
        expect(state.send).toHaveBeenLastCalledWith(
            'put',
            `${base}/connections/${connection.payment_connection_ref}`,
            expect.objectContaining({ credentials: null }),
        );
        fireEvent.click(editor.getByLabelText('Replace saved credentials'));
        expect((editor.getByLabelText('Secret Key') as HTMLInputElement).type).toBe('password');
        fireEvent.change(editor.getByLabelText('Secret Key'), { target: { value: 'replacement-secret' } });
        fireEvent.click(editor.getByRole('button', { name: 'Save connection' }));
        expect(state.send).toHaveBeenLastCalledWith(
            'put',
            `${base}/connections/${connection.payment_connection_ref}`,
            expect.objectContaining({ credentials: { secret_key: 'replacement-secret' } }),
        );
    });
    it('requires confirmation before deleting a connection by reference', () => {
        render(<PaymentSettings workspace={workspace} settings={null} methods={[cash]} connections={[connection]} />);
        fireEvent.click(screen.getByRole('button', { name: 'Delete Stripe' }));
        expect(state.send).not.toHaveBeenCalled();
        fireEvent.click(
            within(screen.getByRole('dialog', { name: 'Delete provider connection' })).getByRole('button', {
                name: 'Confirm',
            }),
        );
        expect(state.send).toHaveBeenCalledWith('delete', `${base}/connections/${connection.payment_connection_ref}`);
    });
    it('offers enabled defaults and submits checkout preferences', () => {
        render(
            <PaymentSettings
                workspace={workspace}
                settings={null}
                methods={[
                    cash,
                    { ...cash, payment_method_ref: '41', method: 'card', label: 'Card', is_enabled: false },
                ]}
                connections={[]}
            />,
        );
        expect(
            within(screen.getByLabelText('Default payment method')).queryByRole('option', { name: 'Card' }),
        ).toBeNull();
        fireEvent.click(screen.getByLabelText('Allow split payments'));
        fireEvent.click(screen.getByRole('button', { name: 'Save preferences' }));
        expect(state.send).toHaveBeenCalledWith('put', `${base}/settings`, {
            default_method: 'cash',
            allow_split_payments: true,
            require_manual_reference: true,
        });
    });
});
