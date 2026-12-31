import { router } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import AdminLayout from '../../layouts/AdminLayout';
import { decimalMoney } from '../../features/commercial/money';
import Entry, { type EntrySpec } from '../../features/commercial/Entry';
import { Empty, Table, Status, type FieldSpec } from '../../features/inventory/Fields';
import { label, request, rows, value, type Row, type InventoryData } from '../../features/inventory/api';
import { randomUUID } from '../../features/inventory/uuid';
import { can, type Business, type Workspace } from '../../types/workspace';
import { screens } from './navigation';
import '../../styles/inventory.css';

type Filters = {
    branch_id: string;
    record_id?: string;
    page: number;
    kind?: string;
    rank?: string;
    variant_id?: string;
    category_id?: string;
    supplier_id?: string;
    location_id?: string;
    from?: string;
    to?: string;
};
type Report = {
    kind: string;
    rows: Record<string, string>[];
    generated_at: string;
    data_through: string;
    source: string;
    timezone: string;
};
type Props = { workspace: Workspace; businesses: Business[]; screen: string; data: InventoryData; filters: Filters };
export default function CommercialWorkspace({ workspace, screen, data, filters }: Props) {
    const [entry, setEntry] = useState<EntrySpec | null>(null);
    const [notice, setNotice] = useState('');
    const [busy, setBusy] = useState(false);
    const actionAttempt = useRef({ payload: '', key: '' });
    const base = `/businesses/${workspace.business.id}`;
    const branch = filters.branch_id;
    const meta = screens.find((item) => item.key === screen) ?? screens[0];
    const list = (key: string) => rows(data, key);
    const permission = (key: string) => can(workspace, key, branch);
    const visit = (next: Partial<Filters>) => router.get(meta.path, { ...filters, ...next }, { preserveScroll: true });
    const reload = () => router.reload({ only: ['data', 'workspace'] });
    useEffect(() => {
        if (!rows(data, 'exports').some((job) => value(job, 'status') === 'queued')) return;
        const timer = setTimeout(() => router.reload({ only: ['data'] }), 5000);
        return () => clearTimeout(timer);
    }, [data]);
    const options = (key: string, name = 'name') =>
        list(key).map((item) => ({ value: value(item, 'id'), label: value(item, name, value(item, 'id')) }));
    const field = (key: string, title: string, source?: string, type?: string): FieldSpec => ({
        key,
        label: title,
        type,
        ...(source ? { options: options(source) } : {}),
    });
    const today = typeof data.today === 'string' ? data.today : '';
    const exponent = workspace.business.currency === 'UGX' ? 0 : 2;
    const money = (row: Row | undefined, key: string) => decimalMoney(value(row, key, '0'), exponent);

    const open = (
        title: string,
        endpoint: string,
        fields: FieldSpec[],
        initial: Record<string, string> = {},
        extra: Partial<EntrySpec> = {},
    ) =>
        setEntry({
            title,
            exponent,
            endpoint: base + endpoint,
            fields,
            initial: { branch_id: branch, document_date: today, ...initial },
            ...extra,
        });
    const act = async (endpoint: string, body: unknown) => {
        if (busy) return;
        setBusy(true);
        try {
            const payload = endpoint + JSON.stringify(body);
            if (actionAttempt.current.payload !== payload) actionAttempt.current = { payload, key: randomUUID() };
            await request(base + endpoint, body, 'POST', actionAttempt.current.key);
            reload();
        } catch (error) {
            setNotice(error instanceof Error ? error.message : 'Operation failed.');
        } finally {
            setBusy(false);
        }
    };
    const sale = data.sale as Row | undefined;
    const newSale = (immediate = false) =>
        open(
            immediate ? 'Record immediate sale' : 'Create sales order',
            immediate ? '/recorded-sales' : '/sales',
            [
                field('location_id', 'Stock location', 'locations'),
                field('customer_id', 'Customer (optional)', 'customers'),
                field('credit_minor', 'Deferred amount'),
                field('deposit_minor', 'Deposit to apply'),
                field('order_discount_minor', 'Order discount'),
            ],
            { customer_id: '0', credit_minor: '0', deposit_minor: '0', order_discount_minor: '0' },
            {
                lineInitial: {
                    variant_id: '0',
                    conversion_id: '0',
                    lot_id: '0',
                    serial_id: '0',
                    quantity: '1',
                    unit_price_minor: '0',
                    discount_minor: '0',
                    tax_rate: '0',
                },
                lineFields: (line) => [
                    field('variant_id', 'Product', 'variants'),
                    {
                        ...field('conversion_id', 'Unit'),
                        options: list('conversions')
                            .filter((c) => c.variant_id === line.variant_id)
                            .map((c) => ({ value: value(c, 'id'), label: value(c, 'name', value(c, 'factor')) })),
                    },
                    field('quantity', 'Quantity', undefined, 'decimal'),
                    field('unit_price_minor', 'Unit price'),
                    field('discount_minor', 'Line discount'),
                    field('tax_rate', 'Tax %'),
                    field('lot_id', 'Lot (optional)', 'lots'),
                    field('serial_id', 'Serial (if tracked)', 'serials'),
                ],
                body: (form, lines) => ({
                    ...form,
                    customer_id: form.customer_id || '0',
                    lines: lines.map((line) => ({
                        ...line,
                        lot_id: line.lot_id || '0',
                        serial_id: line.serial_id || '0',
                    })),
                }),
            },
        );
    const newCustomer = (customer?: Row) => {
        const account = list('accounts').find((a) => a.customer_id === customer?.id);
        open(
            customer ? 'Edit customer' : 'New customer',
            customer ? `/customers/${value(customer, 'id')}` : '/customers',
            [
                field('name', 'Name'),
                field('email', 'Email', undefined, 'email'),
                field('phone', 'Phone'),
                {
                    ...field('status', 'Account status'),
                    options: [
                        { value: 'active', label: 'Active' },
                        { value: 'suspended', label: 'Suspended' },
                    ],
                },
                ...(can(workspace, 'credit.limits.manage', '0')
                    ? [field('limit_minor', 'Credit limit'), field('terms_days', 'Payment terms (days)')]
                    : []),
            ],
            {
                name: value(customer, 'name'),
                email: value(customer, 'email'),
                phone: value(customer, 'phone'),
                status: value(customer, 'status', 'active'),
                revision: value(customer, 'revision', '0'),
                limit_minor: value(account, 'limit_minor', '0'),
                terms_days: value(account, 'terms_days', '0'),
            },
            {
                method: customer ? 'PUT' : 'POST',
                body: (form) => ({ ...form, revision: Number(form.revision), terms_days: Number(form.terms_days) }),
            },
        );
    };
    const receipt = () =>
        open(
            'Record customer payment',
            '/customer-receipts',
            [
                field('customer_id', 'Customer', 'customers'),
                field('amount_minor', 'Amount received'),
                field('reference', 'External payment reference'),
                field('document_date', 'Payment date', undefined, 'date'),
                {
                    ...field('deposit', 'Excess payment'),
                    options: [
                        { value: 'no', label: 'Allocate the whole amount' },
                        { value: 'yes', label: 'Record excess as customer deposit' },
                    ],
                },
            ],
            { deposit: 'no' },
            {
                lineKey: 'allocations',
                lineInitial: { invoice_id: '0', amount_minor: '0' },
                lineFields: () => [
                    {
                        ...field('invoice_id', 'Invoice'),
                        options: list('invoices')
                            .filter((i) => BigInt(value(i, 'balance_minor', '0')) > 0n)
                            .map((i) => ({
                                value: value(i, 'id'),
                                label: `${value(i, 'id')} · ${money(i, 'balance_minor')} due`,
                            })),
                    },
                    field('amount_minor', 'Allocation'),
                ],
                body: (form, lines) => ({
                    ...form,
                    deposit: form.deposit === 'yes',
                    allocations: lines.filter((line) => line.invoice_id !== '0' && line.invoice_id !== ''),
                }),
            },
        );
    const supplierInvoice = () =>
        open(
            'Supplier invoice',
            '/supplier-invoices',
            [
                field('supplier_id', 'Supplier', 'suppliers'),
                field('reference', 'Supplier invoice reference'),
                field('document_date', 'Invoice date', undefined, 'date'),
                field('due_on', 'Due date', undefined, 'date'),
            ],
            { due_on: today, reason: '' },
            {
                lineInitial: { receipt_line_id: '0', quantity: '1', amount_minor: '0' },
                lineFields: () => [
                    {
                        ...field('receipt_line_id', 'Received goods'),
                        options: list('receipt_lines').map((l) => ({
                            value: value(l, 'id'),
                            label: `${value(l, 'sku')} · ${value(l, 'accepted')} accepted · ${value(l, 'id')}`,
                        })),
                    },
                    field('quantity', 'Invoiced base quantity', undefined, 'decimal'),
                    field('amount_minor', 'Line total including tax'),
                ],
            },
        );
    const supplierPayment = () =>
        open(
            'Supplier payment',
            '/supplier-payments',
            [
                field('supplier_id', 'Supplier', 'suppliers'),
                field('reference', 'Payment reference'),
                field('amount_minor', 'Amount paid'),
                field('document_date', 'Payment date', undefined, 'date'),
            ],
            {},
            {
                lineKey: 'allocations',
                lineInitial: { invoice_id: '0', amount_minor: '0' },
                lineFields: () => [
                    {
                        ...field('invoice_id', 'Supplier invoice'),
                        options: list('invoices')
                            .filter((i) => value(i, 'status') !== 'draft')
                            .map((i) => ({
                                value: value(i, 'id'),
                                label: `${value(i, 'reference')} · ${money(i, 'balance_minor')} due`,
                            })),
                    },
                    field('amount_minor', 'Allocation'),
                ],
            },
        );
    const report = data.report as Report | undefined;
    const reportKinds = [
        'stock',
        'movements',
        'valuation',
        'sales',
        'abc',
        'sell_through',
        'turnover',
        'cover',
        'dead_stock',
        'shrinkage',
        'expiry',
        'supplier_performance',
        'transit',
        'customer_aging',
        'supplier_aging',
    ];
    const simpleTable = (title: string, entries: Row[], columns: string[]) =>
        entries.length ? (
            <Table title={title} headers={columns.map((key) => label(key.replace(/_minor$/, '')))}>
                {entries.map((row, index) => (
                    <tr key={value(row, 'id', String(index))}>
                        {columns.map((key) => (
                            <td key={key}>{key.endsWith('_minor') ? money(row, key) : value(row, key, '—')}</td>
                        ))}
                    </tr>
                ))}
            </Table>
        ) : (
            <Empty>No {title.toLowerCase()} in this view.</Empty>
        );
    return (
        <AdminLayout title={meta.title} subtitle={meta.subtitle}>
            <div className="inv-toolbar">
                <label>
                    Branch{' '}
                    <select
                        aria-label="Branch"
                        value={branch}
                        onChange={(e) => visit({ branch_id: e.target.value, record_id: undefined, page: 1 })}
                    >
                        {workspace.branches.map((b) => (
                            <option key={b.id} value={b.id}>
                                {b.name}
                            </option>
                        ))}
                    </select>
                </label>
                <span>{workspace.business.currency} · </span>
            </div>
            {notice && (
                <p role="alert" className="inv-notice">
                    {notice}
                    <button type="button" className="inv-link" onClick={() => setNotice('')}>
                        Dismiss
                    </button>
                </p>
            )}
            {screen === 'sales' && (
                <>
                    {permission('sales.fulfill') && (
                        <>
                            <button className="admin-btn admin-btn-primary" onClick={() => newSale(true)}>
                                Record immediate sale
                            </button>
                            <button className="admin-btn" onClick={() => newSale(false)}>
                                Create sales order
                            </button>
                        </>
                    )}
                    {permission('credit.issue') && (
                        <button className="inv-link" onClick={() => newCustomer()}>
                            New customer
                        </button>
                    )}
                    <Table title="Sales" headers={['Reference', 'Status', 'Total', 'Fulfilled', '']}>
                        {list('sales').map((item) => (
                            <tr key={value(item, 'id')}>
                                <td>{value(item, 'reference')}</td>
                                <td>
                                    <Status>{value(item, 'status')}</Status>
                                </td>
                                <td>{money(item, 'total_minor')}</td>
                                <td>{money(item, 'fulfilled_minor')}</td>
                                <td>
                                    <button
                                        className="inv-link"
                                        onClick={() => visit({ record_id: value(item, 'id') })}
                                    >
                                        Open sale
                                    </button>
                                </td>
                            </tr>
                        ))}
                    </Table>
                    {sale && (
                        <section className="admin-card">
                            <h2>{value(sale, 'reference')}</h2>
                            {simpleTable('Sale lines', list('lines'), [
                                'id',
                                'sku',
                                'name',
                                'quantity',
                                'fulfilled',
                                'returned',
                                'total_minor',
                            ])}
                            <div className="inv-toolbar">
                                {['draft', 'partially_fulfilled'].includes(value(sale, 'status')) && (
                                    <>
                                        <button
                                            className="admin-btn"
                                            disabled={busy}
                                            onClick={() =>
                                                void act(`/sales/${value(sale, 'id')}/reservations`, {
                                                    revision: Number(sale.revision),
                                                    approval_id: value(list('approvals')[0], 'id', '0'),
                                                })
                                            }
                                        >
                                            Reserve stock and credit
                                        </button>
                                        {permission('credit.issue') && (
                                            <button
                                                className="inv-link"
                                                onClick={() =>
                                                    open(
                                                        'Request credit exception',
                                                        `/sales/${value(sale, 'id')}/credit-exceptions`,
                                                        [field('reason', 'Reason')],
                                                    )
                                                }
                                            >
                                                Request credit exception
                                            </button>
                                        )}
                                    </>
                                )}
                                {['reserved', 'partially_reserved'].includes(value(sale, 'status')) && (
                                    <>
                                        <button
                                            className="admin-btn"
                                            disabled={busy}
                                            onClick={() =>
                                                void act(`/sales/${value(sale, 'id')}/fulfillments`, {
                                                    revision: Number(sale.revision),
                                                    lines: [],
                                                })
                                            }
                                        >
                                            Fulfill remaining goods
                                        </button>
                                        <button
                                            className="inv-link"
                                            onClick={() =>
                                                open(
                                                    'Partial fulfillment',
                                                    `/sales/${value(sale, 'id')}/fulfillments`,
                                                    [],
                                                    {},
                                                    {
                                                        lineInitial: { line_id: '0', quantity: '1' },
                                                        lineFields: () => [
                                                            {
                                                                ...field('line_id', 'Sale line'),
                                                                options: list('lines').map((l) => ({
                                                                    value: value(l, 'id'),
                                                                    label: value(l, 'sku'),
                                                                })),
                                                            },
                                                            field('quantity', 'Base quantity', undefined, 'decimal'),
                                                        ],
                                                        body: (_, lines) => ({
                                                            revision: Number(sale.revision),
                                                            lines,
                                                        }),
                                                    },
                                                )
                                            }
                                        >
                                            Partial fulfillment
                                        </button>
                                    </>
                                )}
                                {!['fulfilled', 'cancelled'].includes(value(sale, 'status')) && (
                                    <button
                                        className="inv-link"
                                        onClick={() =>
                                            open(
                                                'Cancel remaining order',
                                                `/sales/${value(sale, 'id')}/cancellations`,
                                                [field('reason', 'Cancellation reason')],
                                                {},
                                                { body: (form) => ({ ...form, revision: Number(sale.revision) }) },
                                            )
                                        }
                                    >
                                        Cancel remaining order
                                    </button>
                                )}
                            </div>
                            <h3>Fulfilled goods</h3>
                            <Table title="Fulfilled goods" headers={['Product line', 'Quantity', 'Returned', '']}>
                                {list('fulfillments').map((f) => (
                                    <tr key={value(f, 'id')}>
                                        <td>{list('lines').find((l) => l.id === f.sale_line_id)?.sku}</td>
                                        <td>{value(f, 'quantity')}</td>
                                        <td>{value(f, 'returned')}</td>
                                        <td>
                                            {permission('sales.return') && (
                                                <button
                                                    className="inv-link"
                                                    onClick={() =>
                                                        open(
                                                            'Return goods',
                                                            `/sales/${value(sale, 'id')}/returns`,
                                                            [
                                                                field('location_id', 'Receiving location', 'locations'),
                                                                field(
                                                                    'quantity',
                                                                    'Base quantity',
                                                                    undefined,
                                                                    'decimal',
                                                                ),
                                                                {
                                                                    ...field('bucket', 'Inspection'),
                                                                    options: [
                                                                        {
                                                                            value: 'quarantine',
                                                                            label: 'Quarantine pending inspection',
                                                                        },
                                                                        {
                                                                            value: 'sellable',
                                                                            label: 'Inspected and sellable',
                                                                        },
                                                                    ],
                                                                },
                                                                {
                                                                    ...field('settlement', 'Settled portion'),
                                                                    options: [
                                                                        {
                                                                            value: 'refund',
                                                                            label: 'Record an external refund',
                                                                        },
                                                                        ...(sale.customer_id !== '0'
                                                                            ? [
                                                                                  {
                                                                                      value: 'deposit',
                                                                                      label: 'Keep as customer deposit',
                                                                                  },
                                                                              ]
                                                                            : []),
                                                                    ],
                                                                },
                                                                field('reason', 'Return reason'),
                                                            ],
                                                            {
                                                                fulfillment_id: value(f, 'id'),
                                                                quantity: '1',
                                                                bucket: 'quarantine',
                                                                settlement: 'refund',
                                                            },
                                                            {
                                                                body: (form) => ({
                                                                    ...form,
                                                                    revision: Number(sale.revision),
                                                                }),
                                                            },
                                                        )
                                                    }
                                                >
                                                    Return
                                                </button>
                                            )}
                                        </td>
                                    </tr>
                                ))}
                            </Table>
                        </section>
                    )}
                </>
            )}
            {screen === 'customers' && (
                <>
                    <div className="inv-toolbar">
                        {permission('credit.issue') && (
                            <button className="admin-btn admin-btn-primary" onClick={() => newCustomer()}>
                                New customer
                            </button>
                        )}
                        {permission('credit.receipts.post') && (
                            <button className="admin-btn" onClick={receipt}>
                                Record payment / deposit
                            </button>
                        )}
                    </div>
                    <Table
                        title="Customer accounts"
                        headers={['Customer', 'Limit', 'Debt', 'Held credit', 'Deposit', '']}
                    >
                        {list('customers').map((c) => {
                            const account = list('accounts').find((a) => a.customer_id === c.id);
                            return (
                                <tr key={value(c, 'id')}>
                                    <td>{value(c, 'name')}</td>
                                    {['limit_minor', 'balance_minor', 'held_minor', 'deposit_minor'].map((key) => (
                                        <td key={key}>{money(account, key)}</td>
                                    ))}
                                    <td>
                                        <button
                                            className="inv-link"
                                            onClick={() => visit({ record_id: value(c, 'id') })}
                                        >
                                            Statement
                                        </button>
                                        {permission('credit.issue') && (
                                            <button className="inv-link" onClick={() => newCustomer(c)}>
                                                Edit
                                            </button>
                                        )}
                                    </td>
                                </tr>
                            );
                        })}
                    </Table>
                    <h2>Invoices</h2>
                    {simpleTable('Customer invoices', list('invoices'), [
                        'id',
                        'customer_id',
                        'total_minor',
                        'balance_minor',
                        'due_on',
                        'status',
                    ])}
                    {permission('credit.view') && (
                        <button
                            className="inv-link"
                            onClick={() =>
                                open(
                                    'Request invoice write-off',
                                    '/customer-invoices/0/writeoff-requests',
                                    [
                                        {
                                            ...field('invoice_id', 'Invoice'),
                                            options: list('invoices').map((i) => ({
                                                value: value(i, 'id'),
                                                label: value(i, 'id'),
                                            })),
                                        },
                                        field('amount_minor', 'Write-off amount'),
                                        field('reason', 'Reason'),
                                    ],
                                    {},
                                    {
                                        body: (form) => {
                                            return form;
                                        },
                                        endpoint: (form) =>
                                            base + '/customer-invoices/' + form.invoice_id + '/writeoff-requests',
                                    },
                                )
                            }
                        >
                            Request write-off
                        </button>
                    )}
                    {permission('credit.receipts.post') && (
                        <button
                            className="inv-link"
                            onClick={() =>
                                open(
                                    'Apply deposit, refund or write off',
                                    '/credit-adjustments',
                                    [
                                        field('customer_id', 'Customer', 'customers'),
                                        {
                                            ...field('invoice_id', 'Invoice'),
                                            options: list('invoices').map((i) => ({
                                                value: value(i, 'id'),
                                                label: value(i, 'id'),
                                            })),
                                        },
                                        {
                                            ...field('kind', 'Operation'),
                                            options: [
                                                { value: 'deposit_application', label: 'Apply deposit to invoice' },
                                                { value: 'deposit_refund', label: 'Record external deposit refund' },
                                                { value: 'writeoff', label: 'Post independently approved write-off' },
                                            ],
                                        },
                                        field('amount_minor', 'Amount'),
                                        {
                                            ...field('approval_id', 'Approved write-off request'),
                                            options: options('approvals', 'document_ref'),
                                        },
                                        field('reason', 'Reason'),
                                        field('document_date', 'Date', undefined, 'date'),
                                    ],
                                    { kind: 'deposit_application', invoice_id: '0', approval_id: '0' },
                                )
                            }
                        >
                            Apply deposit / record refund / write off
                        </button>
                    )}
                    <h2>Payments</h2>
                    <Table title="Customer payments" headers={['Reference', 'Amount', 'Status', '']}>
                        {list('receipts').map((p) => (
                            <tr key={value(p, 'id')}>
                                <td>{value(p, 'reference')}</td>
                                <td>{money(p, 'amount_minor')}</td>
                                <td>{value(p, 'status')}</td>
                                <td>
                                    {permission('credit.receipts.post') && p.status === 'posted' && (
                                        <button
                                            className="inv-link"
                                            onClick={() =>
                                                open(
                                                    'Reverse payment',
                                                    `/customer-receipts/${value(p, 'id')}`,
                                                    [
                                                        field('reason', 'Reason'),
                                                        field('document_date', 'Reversal date', undefined, 'date'),
                                                    ],
                                                    {},
                                                    { method: 'DELETE' },
                                                )
                                            }
                                        >
                                            Reverse
                                        </button>
                                    )}
                                </td>
                            </tr>
                        ))}
                    </Table>
                    {filters.record_id && (
                        <>
                            <h2>Customer statement</h2>
                            {simpleTable('Statement entries', list('statement'), [
                                'document_date',
                                'invoice_id',
                                'source_type',
                                'amount_minor',
                            ])}
                            {simpleTable('Deposit entries', list('deposits'), [
                                'document_date',
                                'source_type',
                                'amount_minor',
                            ])}
                        </>
                    )}
                </>
            )}
            {screen === 'supplier-finance' && (
                <>
                    {permission('supplier_finance.post') && (
                        <div className="inv-toolbar">
                            <button className="admin-btn admin-btn-primary" onClick={supplierInvoice}>
                                Record supplier invoice
                            </button>
                            <button className="admin-btn" onClick={supplierPayment}>
                                Record supplier payment
                            </button>
                            <button
                                className="inv-link"
                                onClick={() =>
                                    open('Settle supplier return credit', '/supplier-credits', [
                                        {
                                            ...field('invoice_id', 'Supplier invoice'),
                                            options: options('invoices', 'reference'),
                                        },
                                        {
                                            ...field('return_id', 'Posted supplier return'),
                                            options: options('supplier_returns', 'reference'),
                                        },
                                        field('amount_minor', 'Credit amount'),
                                        field('reason', 'Reason'),
                                        field('document_date', 'Credit date', undefined, 'date'),
                                    ])
                                }
                            >
                                Record return credit
                            </button>
                        </div>
                    )}
                    <Table title="Supplier invoices" headers={['Reference', 'Total', 'Due', 'Status', '']}>
                        {list('invoices').map((i) => (
                            <tr key={value(i, 'id')}>
                                <td>{value(i, 'reference')}</td>
                                <td>{money(i, 'amount_minor')}</td>
                                <td>{money(i, 'balance_minor')}</td>
                                <td>{value(i, 'status')}</td>
                                <td>
                                    {permission('supplier_finance.post') && i.status === 'draft' && (
                                        <button
                                            className="inv-link"
                                            onClick={() =>
                                                open(
                                                    'Match and post invoice',
                                                    `/supplier-invoices/${value(i, 'id')}/postings`,
                                                    [
                                                        field(
                                                            'reason',
                                                            'Resolution reason (required for a price discrepancy)',
                                                        ),
                                                    ],
                                                    {},
                                                    { body: (form) => ({ ...form, revision: Number(i.revision) }) },
                                                )
                                            }
                                        >
                                            Match and post
                                        </button>
                                    )}
                                </td>
                            </tr>
                        ))}
                    </Table>
                    {can(workspace, 'supplier_finance.post', '0') && can(workspace, 'inventory.cost.view', '0') && (
                        <button
                            className="inv-link"
                            onClick={() =>
                                open('Record late landed cost', '/landed-costs', [
                                    {
                                        ...field('receipt_line_id', 'Original receipt line'),
                                        options: list('receipt_lines').map((l) => ({
                                            value: value(l, 'id'),
                                            label: `${value(l, 'sku')} · ${value(l, 'id')}`,
                                        })),
                                    },
                                    field('amount', 'Additional cost'),
                                    field('source_reference', 'Cost invoice / source reference'),
                                    field('reason', 'Reason'),
                                ])
                            }
                        >
                            Record late landed cost
                        </button>
                    )}
                    <h2>Payments</h2>
                    {simpleTable('Supplier payments', list('payments'), ['reference', 'amount_minor', 'document_date'])}
                    <h2>Supplier credits</h2>
                    {simpleTable('Supplier credits', list('credits'), [
                        'id',
                        'supplier_id',
                        'amount_minor',
                        'available_minor',
                    ])}
                    {permission('supplier_finance.post') && (
                        <button
                            className="inv-link"
                            onClick={() =>
                                open('Apply supplier credit', '/supplier-credit-allocations', [
                                    {
                                        ...field('credit_id', 'Unapplied supplier credit'),
                                        options: list('credits')
                                            .filter((c) => BigInt(value(c, 'available_minor', '0')) > 0n)
                                            .map((c) => ({ value: value(c, 'id'), label: value(c, 'id') })),
                                    },
                                    {
                                        ...field('invoice_id', 'Supplier invoice'),
                                        options: options('invoices', 'reference'),
                                    },
                                    field('amount_minor', 'Amount to allocate'),
                                    field('document_date', 'Date', undefined, 'date'),
                                ])
                            }
                        >
                            Apply supplier credit
                        </button>
                    )}
                    <h2>Payable statement</h2>
                    {simpleTable('Payable entries', list('statement'), [
                        'supplier_id',
                        'invoice_id',
                        'document_date',
                        'source_type',
                        'amount_minor',
                    ])}
                </>
            )}
            {screen === 'reports' && (
                <>
                    <div className="inv-toolbar">
                        {permission('inventory.period.close') && (
                            <button
                                className="inv-link"
                                onClick={() =>
                                    open(
                                        'Close posting period',
                                        '/inventory-periods',
                                        [
                                            field('closed_through', 'Close through', undefined, 'date'),
                                            field('reason', 'Closure reason'),
                                        ],
                                        { closed_through: today },
                                    )
                                }
                            >
                                Close period
                            </button>
                        )}

                        <label>
                            Report{' '}
                            <select
                                aria-label="Report"
                                value={report?.kind ?? 'stock'}
                                onChange={(e) => visit({ kind: e.target.value })}
                            >
                                {reportKinds
                                    .filter((kind) => {
                                        const key = [
                                            'sales',
                                            'abc',
                                            'sell_through',
                                            'turnover',
                                            'cover',
                                            'dead_stock',
                                        ].includes(kind)
                                            ? 'reports.sales.view'
                                            : kind === 'customer_aging'
                                              ? 'reports.credit.view'
                                              : ['supplier_aging', 'supplier_performance'].includes(kind)
                                                ? 'supplier_finance.view'
                                                : 'reports.inventory.view';
                                        return (
                                            permission(key) &&
                                            (kind !== 'valuation' || permission('inventory.valuation.view'))
                                        );
                                    })
                                    .map((kind) => (
                                        <option key={kind} value={kind}>
                                            {label(kind)}
                                        </option>
                                    ))}
                            </select>
                        </label>
                        <label>
                            From{' '}
                            <input
                                type="date"
                                aria-label="From"
                                defaultValue={filters.from}
                                onChange={(e) => visit({ from: e.target.value })}
                            />
                        </label>
                        <label>
                            Through{' '}
                            <input
                                type="date"
                                aria-label="Through"
                                defaultValue={filters.to}
                                onChange={(e) => visit({ to: e.target.value })}
                            />
                        </label>
                        {permission('reports.export') && (
                            <button
                                className="admin-btn"
                                disabled={busy}
                                onClick={() =>
                                    void act('/report-exports', {
                                        kind: report?.kind,
                                        branch_id: branch,
                                        from: filters.from ?? '',
                                        to: filters.to ?? '',
                                    })
                                }
                            >
                                Prepare private CSV
                            </button>
                        )}
                    </div>
                    <div className="inv-toolbar">
                        <label>
                            Rank by{' '}
                            <select
                                aria-label="Rank by"
                                value={filters.rank ?? 'revenue'}
                                onChange={(e) => visit({ rank: e.target.value })}
                            >
                                <option value="revenue">Net revenue</option>
                                <option value="units">Net units</option>
                                {permission('reports.margin.view') && permission('inventory.cost.view') && (
                                    <option value="profit">Gross profit</option>
                                )}
                            </select>
                        </label>
                        <label>
                            Product{' '}
                            <select
                                aria-label="Report product"
                                value={filters.variant_id ?? '0'}
                                onChange={(e) => visit({ variant_id: e.target.value })}
                            >
                                <option value="0">All products</option>
                                {options('variants', 'sku').map((o) => (
                                    <option key={o.value} value={o.value}>
                                        {o.label}
                                    </option>
                                ))}
                            </select>
                        </label>
                        <label>
                            Category{' '}
                            <select
                                aria-label="Report category"
                                value={filters.category_id ?? '0'}
                                onChange={(e) => visit({ category_id: e.target.value })}
                            >
                                <option value="0">All categories</option>
                                {options('categories').map((o) => (
                                    <option key={o.value} value={o.value}>
                                        {o.label}
                                    </option>
                                ))}
                            </select>
                        </label>
                        <label>
                            Supplier{' '}
                            <select
                                aria-label="Report supplier"
                                value={filters.supplier_id ?? '0'}
                                onChange={(e) => visit({ supplier_id: e.target.value })}
                            >
                                <option value="0">All suppliers</option>
                                {options('suppliers').map((o) => (
                                    <option key={o.value} value={o.value}>
                                        {o.label}
                                    </option>
                                ))}
                            </select>
                        </label>
                        <label>
                            Location{' '}
                            <select
                                aria-label="Report location"
                                value={filters.location_id ?? '0'}
                                onChange={(e) => visit({ location_id: e.target.value })}
                            >
                                <option value="0">All locations</option>
                                {options('locations').map((o) => (
                                    <option key={o.value} value={o.value}>
                                        {o.label}
                                    </option>
                                ))}
                            </select>
                        </label>
                    </div>
                    {report && (
                        <>
                            <p>
                                {label(report.source)} · {report.timezone} · Data through {report.data_through}
                            </p>
                            {simpleTable('Report results', report.rows, Object.keys(report.rows[0] ?? {}))}
                        </>
                    )}
                    {list('exports').map((job) => (
                        <p key={value(job, 'id')}>
                            Export {value(job, 'kind')}:{' '}
                            {job.status === 'ready' ? (
                                <a href={`${base}/report-exports/${value(job, 'id')}`}>Download private CSV</a>
                            ) : (
                                value(job, 'status')
                            )}
                        </p>
                    ))}
                </>
            )}
            {screen === 'replenishment' && (
                <Table
                    title="Replenishment suggestions"
                    headers={[
                        'SKU',
                        'Position',
                        'Min / Max',
                        'Safety stock',
                        'Lead time',
                        'Suggested',
                        'Warehouse surplus',
                        '',
                    ]}
                >
                    {list('suggestions').map((s) => (
                        <tr key={value(s, 'variant_id')}>
                            <td>{value(s, 'sku')}</td>
                            <td>{value(s, 'position')}</td>
                            <td>
                                {value(s, 'minimum')} / {value(s, 'maximum')}
                            </td>
                            <td>{value(s, 'safety_stock')}</td>
                            <td>{value(s, 'lead_time_days')} days</td>
                            <td>{value(s, 'suggested')}</td>
                            <td>{value(s, 'warehouse_surplus')}</td>
                            <td>
                                <button
                                    className="inv-link"
                                    onClick={() =>
                                        open(
                                            'Create replenishment draft',
                                            '/replenishments',
                                            [
                                                {
                                                    ...field('kind', 'Source'),
                                                    options: [
                                                        { value: 'purchase_order', label: 'Supplier purchase order' },
                                                        ...(s.warehouse_branch_id !== '0'
                                                            ? [
                                                                  {
                                                                      value: 'transfer',
                                                                      label: 'Transfer warehouse surplus',
                                                                  },
                                                              ]
                                                            : []),
                                                    ],
                                                },
                                                field('location_id', 'Destination location', 'locations'),
                                                field(
                                                    'source_location_id',
                                                    'Warehouse location (transfer only)',
                                                    'warehouse_locations',
                                                ),
                                                field('quantity', 'Base quantity', undefined, 'decimal'),
                                            ],
                                            {
                                                kind: 'purchase_order',
                                                variant_id: value(s, 'variant_id'),
                                                quantity: value(s, 'suggested'),
                                                source_branch_id: value(s, 'warehouse_branch_id'),
                                                source_location_id: '0',
                                            },
                                        )
                                    }
                                >
                                    Prepare draft
                                </button>
                            </td>
                        </tr>
                    ))}
                </Table>
            )}
            {['sales', 'customers', 'supplier-finance'].includes(screen) && (
                <div className="inv-toolbar">
                    <button
                        className="admin-btn"
                        disabled={filters.page <= 1}
                        onClick={() => visit({ page: filters.page - 1 })}
                    >
                        Previous
                    </button>
                    <span>Page {filters.page}</span>
                    <button className="admin-btn" onClick={() => visit({ page: filters.page + 1 })}>
                        Next
                    </button>
                </div>
            )}
            {entry && (
                <Entry
                    spec={entry}
                    close={() => setEntry(null)}
                    saved={() => {
                        setEntry(null);
                        reload();
                    }}
                />
            )}
        </AdminLayout>
    );
}
