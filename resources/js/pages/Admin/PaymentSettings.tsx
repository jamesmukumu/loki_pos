import { Link, useForm } from '@inertiajs/react';
import { useState, type FormEvent, type ReactNode } from 'react';
import { Dialog } from 'primereact/dialog';
import AdminLayout from '../../layouts/AdminLayout';
import ConfirmationDialog from '../../components/ConfirmationDialog';
import type { Workspace } from '../../types/workspace';
import '../../styles/payments.css';

const methodOptions = [
    { value: 'cash', label: 'Cash' },
    { value: 'mpesa', label: 'M-Pesa' },
    { value: 'card', label: 'Card' },
    { value: 'bank_transfer', label: 'Bank transfer' },
];
const providers = [
    { value: 'mpesa-daraja', label: 'M-Pesa Daraja', fields: ['consumer_key', 'consumer_secret', 'passkey'] },
    { value: 'stripe', label: 'Stripe', fields: ['publishable_key', 'secret_key', 'webhook_secret'] },
    { value: 'paypal', label: 'PayPal', fields: ['client_id', 'client_secret'] },
    { value: 'paystack', label: 'Paystack', fields: ['public_key', 'secret_key'] },
    { value: 'pesapal', label: 'Pesapal', fields: ['consumer_key', 'consumer_secret'] },
    { value: 'flutterwave', label: 'Flutterwave', fields: ['public_key', 'secret_key', 'encryption_key'] },
    { value: 'instasend', label: 'Instasend', fields: ['publishable_key', 'secret_key'] },
    { value: 'other', label: 'Other', fields: ['api_key', 'api_secret'] },
];
type Settings = {
    payment_settings_ref: string;
    default_method: string;
    allow_split_payments: boolean;
    require_manual_reference: boolean;
};
type Method = {
    payment_method_ref: string;
    method: string;
    label: string;
    mode: string;
    is_enabled: boolean;
    display_order: number;
    payment_connection_ref: string | null;
};
type Connection = {
    payment_connection_ref: string;
    provider: string;
    merchant_ref: string;
    environment: string;
    is_active: boolean;
    verification_status: string;
    last_checked_at: string | null;
};
type Props = {
    workspace: Workspace;
    settings: Settings | null;
    methods: Method[] | null;
    connections: Connection[] | null;
    status?: string;
};
type Removal = { title: string; message: string; path: string };

function Field({ label, children }: { label: string; children: ReactNode }) {
    return (
        <label className="admin-field">
            <span>{label}</span>
            {children}
        </label>
    );
}
function Errors({ errors }: { errors: Record<string, string> }) {
    if (!Object.keys(errors).length) return null;
    return (
        <div role="alert" className="workspace-error">
            {Object.entries(errors).map(([key, message]) => (
                <p key={key}>{message}</p>
            ))}
        </div>
    );
}
function providerName(provider: string) {
    return providers.find((item) => item.value === provider)?.label ?? provider;
}

export default function PaymentSettings(props: Props) {
    return <PaymentSettingsPage key={`${props.workspace.business.id}:${JSON.stringify(props.settings)}`} {...props} />;
}

function PaymentSettingsPage({ workspace, settings, methods: methodRows, connections: connectionRows, status }: Props) {
    const methods = methodRows ?? [];
    const connections = connectionRows ?? [];
    const base = `/businesses/${workspace.business.id}/payments`;
    const [methodEditor, setMethodEditor] = useState<{ item?: Method } | null>(null);
    const [connectionEditor, setConnectionEditor] = useState<{ item?: Connection } | null>(null);
    const [removal, setRemoval] = useState<Removal | null>(null);
    const deletion = useForm({});
    const preferences = useForm({
        default_method: settings?.default_method ?? methods.find((method) => method.is_enabled)?.method ?? '',
        allow_split_payments: settings?.allow_split_payments ?? false,
        require_manual_reference: settings?.require_manual_reference ?? true,
    });
    function savePreferences(event: FormEvent) {
        event.preventDefault();
        if (!preferences.processing) preferences.put(`${base}/settings`, { preserveScroll: true });
    }
    function remove() {
        if (!removal || deletion.processing) return;
        deletion.delete(removal.path, { preserveScroll: true, onSuccess: () => setRemoval(null) });
    }
    return (
        <AdminLayout
            title="Payment settings"
            subtitle={`Manage how ${workspace.business.name} accepts payments at checkout.`}
        >
            <nav className="admin-section-nav" aria-label="Payments sections">
                <Link href={`${base}/settings`} aria-current="page">
                    Settings
                </Link>
            </nav>
            {status && (
                <p role="status" className="admin-notice">
                    {status}
                </p>
            )}
            <section className="admin-panel payment-panel" aria-labelledby="payment-preferences-title">
                <div className="admin-panel-heading">
                    <div>
                        <h2 id="payment-preferences-title">Checkout preferences</h2>
                        <p>These settings apply to your whole business.</p>
                    </div>
                    {settings && (
                        <button
                            type="button"
                            className="admin-button admin-button-secondary"
                            onClick={() => {
                                deletion.clearErrors();
                                setRemoval({
                                    title: 'Reset payment preferences',
                                    message:
                                        'Remove saved preferences? Your payment methods and provider connections will remain available.',
                                    path: `${base}/settings`,
                                });
                            }}
                        >
                            Reset preferences
                        </button>
                    )}
                </div>
                <form className="workspace-form payment-form" onSubmit={savePreferences}>
                    <Field label="Default payment method">
                        <select
                            required
                            value={preferences.data.default_method}
                            onChange={(event) => preferences.setData('default_method', event.target.value)}
                        >
                            <option value="">Choose an enabled method</option>
                            {methods
                                .filter((method) => method.is_enabled)
                                .map((method) => (
                                    <option key={method.payment_method_ref} value={method.method}>
                                        {method.label}
                                    </option>
                                ))}
                        </select>
                    </Field>
                    <label className="payment-checkbox">
                        <input
                            type="checkbox"
                            checked={preferences.data.allow_split_payments}
                            onChange={(event) => preferences.setData('allow_split_payments', event.target.checked)}
                        />
                        Allow split payments
                    </label>
                    <label className="payment-checkbox">
                        <input
                            type="checkbox"
                            checked={preferences.data.require_manual_reference}
                            onChange={(event) => preferences.setData('require_manual_reference', event.target.checked)}
                        />
                        Require a reference for manually recorded non-cash payments
                    </label>
                    {!methods.some((method) => method.is_enabled) && (
                        <p className="admin-notice">
                            Add and enable a payment method before saving checkout preferences.
                        </p>
                    )}
                    <Errors errors={preferences.errors} />
                    <div>
                        <button
                            type="submit"
                            className="admin-button"
                            disabled={preferences.processing || !methods.some((method) => method.is_enabled)}
                        >
                            {preferences.processing ? 'Saving…' : 'Save preferences'}
                        </button>
                    </div>
                </form>
            </section>
            <section className="admin-panel payment-panel" aria-labelledby="payment-methods-title">
                <div className="admin-panel-heading">
                    <div>
                        <h2 id="payment-methods-title">Accepted methods</h2>
                        <p>Choose what cashiers can select at checkout.</p>
                    </div>
                    <button
                        type="button"
                        className="admin-button"
                        disabled={methods.length >= methodOptions.length}
                        onClick={() => setMethodEditor({})}
                    >
                        Add payment method
                    </button>
                </div>
                {!methods.length ? (
                    <p className="payment-empty">No payment methods configured. Start with cash or manual M-Pesa.</p>
                ) : (
                    <div className="payment-table-scroll">
                        <table className="admin-table">
                            <caption className="admin-sr-only">Accepted payment methods</caption>
                            <thead>
                                <tr>
                                    <th>Method</th>
                                    <th>Collection</th>
                                    <th>Status</th>
                                    <th>Order</th>
                                    <th>Actions</th>
                                </tr>
                            </thead>
                            <tbody>
                                {methods.map((method) => (
                                    <tr key={method.payment_method_ref}>
                                        <td>
                                            <strong>{method.label}</strong>
                                            <small className="payment-detail">
                                                {methodOptions.find((item) => item.value === method.method)?.label}
                                                {settings?.default_method === method.method ? ' · Default' : ''}
                                            </small>
                                        </td>
                                        <td>{method.mode === 'integrated' ? 'Integrated' : 'Manual'}</td>
                                        <td>{method.is_enabled ? 'Enabled' : 'Disabled'}</td>
                                        <td>{method.display_order}</td>
                                        <td>
                                            <div className="payment-actions">
                                                <button
                                                    type="button"
                                                    className="admin-text-link"
                                                    aria-label={`Edit ${method.label}`}
                                                    onClick={() => setMethodEditor({ item: method })}
                                                >
                                                    Edit
                                                </button>
                                                <button
                                                    type="button"
                                                    className="admin-text-link"
                                                    aria-label={`Delete ${method.label}`}
                                                    onClick={() => {
                                                        deletion.clearErrors();
                                                        setRemoval({
                                                            title: 'Delete payment method',
                                                            message: `Remove ${method.label} from checkout? If it is the default, choose another default first.`,
                                                            path: `${base}/methods/${method.payment_method_ref}`,
                                                        });
                                                    }}
                                                >
                                                    Delete
                                                </button>
                                            </div>
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                )}
            </section>
            <section className="admin-panel payment-panel" aria-labelledby="payment-connections-title">
                <div className="admin-panel-heading">
                    <div>
                        <h2 id="payment-connections-title">Provider connections</h2>
                        <p>Store merchant details and credentials for integrated payments.</p>
                    </div>
                    <button
                        type="button"
                        className="admin-button"
                        disabled={connections.length >= providers.length}
                        onClick={() => setConnectionEditor({})}
                    >
                        Add provider connection
                    </button>
                </div>
                <p className="admin-notice">
                    Connections are saved as unverified. Provider testing and activation will be available with payment
                    integration.
                </p>
                {!connections.length ? (
                    <p className="payment-empty">
                        No providers connected. Cash and manual recording work without a connection.
                    </p>
                ) : (
                    <div className="payment-table-scroll">
                        <table className="admin-table">
                            <caption className="admin-sr-only">Provider connections</caption>
                            <thead>
                                <tr>
                                    <th>Provider</th>
                                    <th>Merchant reference</th>
                                    <th>Environment</th>
                                    <th>Status</th>
                                    <th>Actions</th>
                                </tr>
                            </thead>
                            <tbody>
                                {connections.map((connection) => (
                                    <tr key={connection.payment_connection_ref}>
                                        <td>{providerName(connection.provider)}</td>
                                        <td>{connection.merchant_ref || '—'}</td>
                                        <td>{connection.environment === 'live' ? 'Live' : 'Test'}</td>
                                        <td>
                                            {connection.verification_status === 'verified'
                                                ? connection.is_active
                                                    ? 'Active'
                                                    : 'Verified · Inactive'
                                                : connection.verification_status === 'failed'
                                                  ? 'Verification failed'
                                                  : 'Unverified'}
                                        </td>
                                        <td>
                                            <div className="payment-actions">
                                                <button
                                                    type="button"
                                                    className="admin-text-link"
                                                    aria-label={`Edit ${providerName(connection.provider)}`}
                                                    onClick={() => setConnectionEditor({ item: connection })}
                                                >
                                                    Edit
                                                </button>
                                                <button
                                                    type="button"
                                                    className="admin-text-link"
                                                    aria-label={`Delete ${providerName(connection.provider)}`}
                                                    onClick={() => {
                                                        deletion.clearErrors();
                                                        setRemoval({
                                                            title: 'Delete provider connection',
                                                            message: `Remove ${providerName(connection.provider)} and its saved credentials? Detach any payment methods using this connection first.`,
                                                            path: `${base}/connections/${connection.payment_connection_ref}`,
                                                        });
                                                    }}
                                                >
                                                    Delete
                                                </button>
                                            </div>
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                )}
            </section>
            {methodEditor && (
                <MethodEditor
                    item={methodEditor.item}
                    methods={methods}
                    connections={connections}
                    base={base}
                    close={() => setMethodEditor(null)}
                />
            )}
            {connectionEditor && (
                <ConnectionEditor
                    item={connectionEditor.item}
                    connections={connections}
                    base={base}
                    close={() => setConnectionEditor(null)}
                />
            )}
            <ConfirmationDialog
                visible={removal !== null}
                title={removal?.title ?? 'Delete'}
                confirmLabel="Confirm"
                busy={deletion.processing}
                error={Object.values(deletion.errors).join(' ')}
                onCancel={() => setRemoval(null)}
                onConfirm={remove}
            >
                <p>{removal?.message}</p>
            </ConfirmationDialog>
        </AdminLayout>
    );
}

function MethodEditor({
    item,
    methods,
    connections,
    base,
    close,
}: {
    item?: Method;
    methods: Method[];
    connections: Connection[];
    base: string;
    close: () => void;
}) {
    const available = methodOptions.filter(
        (option) => option.value === item?.method || !methods.some((method) => method.method === option.value),
    );
    const form = useForm({
        method: item?.method ?? available[0]?.value ?? 'cash',
        label: item?.label ?? available[0]?.label ?? 'Cash',
        mode: item?.mode ?? 'manual',
        is_enabled: item?.is_enabled ?? true,
        display_order: item?.display_order ?? methods.length,
        payment_connection_ref: item?.payment_connection_ref ?? '',
    });
    function submit(event: FormEvent) {
        event.preventDefault();
        if (form.processing) return;
        form.transform((data) => ({
            ...data,
            payment_connection_ref: data.mode === 'integrated' ? data.payment_connection_ref || null : null,
        }));
        const options = { preserveScroll: true, onSuccess: close };
        if (item) form.put(`${base}/methods/${item.payment_method_ref}`, options);
        else form.post(`${base}/methods`, options);
    }
    return (
        <Dialog
            visible
            header={item ? 'Edit payment method' : 'Add payment method'}
            onHide={() => {
                if (!form.processing) close();
            }}
            className="pos-admin payment-dialog"
            modal
            blockScroll
            draggable={false}
            closable={!form.processing}
        >
            <form className="workspace-form" onSubmit={submit}>
                <Field label="Payment method">
                    <select
                        value={form.data.method}
                        disabled={Boolean(item)}
                        onChange={(event) => {
                            const method = event.target.value;
                            form.setData({
                                ...form.data,
                                method,
                                label: methodOptions.find((option) => option.value === method)?.label ?? '',
                                mode: 'manual',
                                payment_connection_ref: '',
                            });
                        }}
                    >
                        {available.map((option) => (
                            <option key={option.value} value={option.value}>
                                {option.label}
                            </option>
                        ))}
                    </select>
                </Field>
                <Field label="Checkout label">
                    <input
                        required
                        maxLength={80}
                        value={form.data.label}
                        onChange={(event) => form.setData('label', event.target.value)}
                    />
                </Field>
                <Field label="Collection mode">
                    <select value={form.data.mode} onChange={(event) => form.setData('mode', event.target.value)}>
                        <option value="manual">Manual recording</option>
                        {form.data.method !== 'cash' && <option value="integrated">Integrated provider</option>}
                    </select>
                </Field>
                {form.data.mode === 'integrated' && (
                    <Field label="Provider connection">
                        <select
                            required
                            value={form.data.payment_connection_ref}
                            onChange={(event) => form.setData('payment_connection_ref', event.target.value)}
                        >
                            <option value="">Choose a connection</option>
                            {connections.map((connection) => (
                                <option
                                    key={connection.payment_connection_ref}
                                    value={connection.payment_connection_ref}
                                >
                                    {providerName(connection.provider)} · {connection.environment}
                                    {!connection.is_active || connection.verification_status !== 'verified'
                                        ? ' · Not ready'
                                        : ''}
                                </option>
                            ))}
                        </select>
                    </Field>
                )}
                <Field label="Display order">
                    <input
                        type="number"
                        min="0"
                        required
                        value={form.data.display_order}
                        onChange={(event) => form.setData('display_order', Number(event.target.value))}
                    />
                </Field>
                <label className="payment-checkbox">
                    <input
                        type="checkbox"
                        checked={form.data.is_enabled}
                        onChange={(event) => form.setData('is_enabled', event.target.checked)}
                    />
                    Enabled at checkout
                </label>
                {form.data.mode === 'integrated' && (
                    <p className="admin-notice">
                        Integrated methods can be saved disabled until their connection is verified and activated.
                    </p>
                )}
                <Errors errors={form.errors} />
                <div className="payment-actions">
                    <button
                        type="button"
                        className="admin-button admin-button-secondary"
                        disabled={form.processing}
                        onClick={close}
                    >
                        Cancel
                    </button>
                    <button type="submit" className="admin-button" disabled={form.processing}>
                        {form.processing ? 'Saving…' : 'Save method'}
                    </button>
                </div>
            </form>
        </Dialog>
    );
}

function ConnectionEditor({
    item,
    connections,
    base,
    close,
}: {
    item?: Connection;
    connections: Connection[];
    base: string;
    close: () => void;
}) {
    const available = providers.filter(
        (provider) =>
            provider.value === item?.provider ||
            !connections.some((connection) => connection.provider === provider.value),
    );
    const [replaceCredentials, setReplaceCredentials] = useState(!item);
    const form = useForm({
        provider: item?.provider ?? available[0]?.value ?? 'mpesa-daraja',
        merchant_ref: item?.merchant_ref ?? '',
        environment: item?.environment ?? 'test',
        credentials: {} as Record<string, string>,
    });
    const fields = providers.find((provider) => provider.value === form.data.provider)?.fields ?? [];
    function submit(event: FormEvent) {
        event.preventDefault();
        if (form.processing) return;
        const credentials = Object.fromEntries(
            Object.entries(form.data.credentials).filter(([, value]) => value.trim() !== ''),
        );
        if (item && replaceCredentials && !Object.keys(credentials).length) {
            form.setError(
                'credentials',
                'Enter replacement credentials or turn off replacement to keep the saved values.',
            );
            return;
        }
        form.transform((data) => ({
            ...data,
            credentials: replaceCredentials && Object.keys(credentials).length ? credentials : null,
        }));
        const options = { preserveScroll: true, onSuccess: close, onFinish: () => form.setData('credentials', {}) };
        if (item) form.put(`${base}/connections/${item.payment_connection_ref}`, options);
        else form.post(`${base}/connections`, options);
    }
    return (
        <Dialog
            visible
            header={item ? 'Edit provider connection' : 'Add provider connection'}
            onHide={() => {
                if (!form.processing) close();
            }}
            className="pos-admin payment-dialog"
            modal
            blockScroll
            draggable={false}
            closable={!form.processing}
        >
            <form className="workspace-form" onSubmit={submit} autoComplete="off">
                <Field label="Provider">
                    <select
                        value={form.data.provider}
                        disabled={Boolean(item)}
                        onChange={(event) =>
                            form.setData({ ...form.data, provider: event.target.value, credentials: {} })
                        }
                    >
                        {available.map((provider) => (
                            <option key={provider.value} value={provider.value}>
                                {provider.label}
                            </option>
                        ))}
                    </select>
                </Field>
                <Field label="Merchant reference">
                    <input
                        maxLength={100}
                        value={form.data.merchant_ref}
                        onChange={(event) => form.setData('merchant_ref', event.target.value)}
                        placeholder="Till, shortcode or merchant account reference"
                    />
                </Field>
                <Field label="Environment">
                    <select
                        value={form.data.environment}
                        onChange={(event) => form.setData('environment', event.target.value)}
                    >
                        <option value="test">Test</option>
                        <option value="live">Live</option>
                    </select>
                </Field>
                {item && (
                    <label className="payment-checkbox">
                        <input
                            type="checkbox"
                            checked={replaceCredentials}
                            onChange={(event) => {
                                setReplaceCredentials(event.target.checked);
                                form.setData('credentials', {});
                            }}
                        />
                        Replace saved credentials
                    </label>
                )}
                {replaceCredentials ? (
                    <fieldset className="payment-credentials">
                        <legend>Credentials</legend>
                        <p>
                            {item
                                ? 'Enter the complete replacement set. Saved values are never displayed.'
                                : 'You can save details now and add credentials later.'}
                        </p>
                        {fields.map((key) => (
                            <Field
                                key={key}
                                label={key
                                    .split('_')
                                    .map((word) => word[0].toUpperCase() + word.slice(1))
                                    .join(' ')}
                            >
                                <input
                                    type="password"
                                    autoComplete="new-password"
                                    value={form.data.credentials[key] ?? ''}
                                    onChange={(event) =>
                                        form.setData('credentials', {
                                            ...form.data.credentials,
                                            [key]: event.target.value,
                                        })
                                    }
                                />
                            </Field>
                        ))}
                    </fieldset>
                ) : (
                    <p className="admin-notice">Saved credentials will be kept unchanged.</p>
                )}
                <Errors errors={form.errors} />
                <div className="payment-actions">
                    <button
                        type="button"
                        className="admin-button admin-button-secondary"
                        disabled={form.processing}
                        onClick={close}
                    >
                        Cancel
                    </button>
                    <button type="submit" className="admin-button" disabled={form.processing}>
                        {form.processing ? 'Saving…' : 'Save connection'}
                    </button>
                </div>
            </form>
        </Dialog>
    );
}
