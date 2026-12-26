import { Link, usePage } from '@inertiajs/react';
import { Dialog } from 'primereact/dialog';
import { useState, type ReactNode } from 'react';
import AdminLayout from '../../layouts/AdminLayout';
import { PendingActionsPanel } from '../../components/AdminExperience';
import {
    adjustments,
    branches,
    counts,
    lots,
    movements,
    products,
    purchaseOrders,
    screens,
    serials,
    suppliers,
    transfers,
    type Product,
} from './fixtures';

export function Badge({ children }: { children: string }) {
    const good = ['In stock', 'Received', 'Available', 'Active', 'Reconciled', 'Posted'].includes(children);
    const danger = ['Out of stock', 'Quarantined'].includes(children);
    return (
        <span className={`admin-badge${good ? ' is-good' : danger ? ' is-danger' : ''}`}>
            <span />
            {children}
        </span>
    );
}
function Icon({ name }: { name: string }) {
    return <i className={`pi pi-${name}`} aria-hidden="true" />;
}
function Action({ children, icon = 'plus', onClick }: { children: ReactNode; icon?: string; onClick: () => void }) {
    return (
        <button type="button" className="admin-button" onClick={onClick}>
            <Icon name={icon} />
            {children}
        </button>
    );
}
function ProductCell({ product }: { product: Product }) {
    return (
        <div className="admin-product">
            <span
                className={`admin-product-thumb ${product.tone}`}
                role="img"
                aria-label={`${product.name} image placeholder`}
            >
                <Icon name={product.icon} />
            </span>
            <span>
                <strong>{product.name}</strong>
                <small>{product.variant}</small>
                <code>{product.sku}</code>
            </span>
        </div>
    );
}
function Table({ headers, rows, caption }: { headers: string[]; rows: ReactNode[][]; caption: string }) {
    return (
        <div className="admin-table-scroll" role="region" aria-label={caption} tabIndex={0}>
            <table className="admin-table">
                <caption className="admin-sr-only">{caption}</caption>
                <thead>
                    <tr>
                        {headers.map((header) => (
                            <th key={header} scope="col">
                                {header}
                            </th>
                        ))}
                    </tr>
                </thead>
                <tbody>
                    {rows.map((row, index) => (
                        <tr key={index}>
                            {row.map((cell, column) => (
                                <td key={column}>{cell}</td>
                            ))}
                        </tr>
                    ))}
                </tbody>
            </table>
        </div>
    );
}
function Panel({
    title,
    eyebrow,
    action,
    children,
}: {
    title: string;
    eyebrow?: string;
    action?: ReactNode;
    children: ReactNode;
}) {
    return (
        <section className="admin-panel">
            <div className="admin-panel-heading">
                <div>
                    {eyebrow && <span className="admin-eyebrow">{eyebrow}</span>}
                    <h2>{title}</h2>
                </div>
                {action}
            </div>
            {children}
        </section>
    );
}
function Field({
    label,
    children,
    type = 'text',
    placeholder,
}: {
    label: string;
    children?: ReactNode;
    type?: string;
    placeholder?: string;
}) {
    return (
        <label className="admin-field">
            <span>{label}</span>
            {children ?? <input type={type} placeholder={placeholder} />}
        </label>
    );
}
function BranchField({ label = 'Branch' }: { label?: string }) {
    return (
        <Field label={label}>
            <select defaultValue="">
                <option value="" disabled>
                    Select a branch
                </option>
                {branches.slice(1).map((branch) => (
                    <option key={branch}>{branch}</option>
                ))}
            </select>
        </Field>
    );
}
function ProductField() {
    return (
        <Field label="Product">
            <select defaultValue="">
                <option value="" disabled>
                    Select a product or SKU
                </option>
                {products.map((product) => (
                    <option key={product.id}>
                        {product.name} · {product.sku}
                    </option>
                ))}
            </select>
        </Field>
    );
}
function PreviewFields({ mode }: { mode: string }) {
    if (mode === 'Add product')
        return (
            <>
                <div className="admin-form-section">
                    <span className="admin-eyebrow">PRODUCT DETAILS</span>
                    <Field label="Product name" placeholder="e.g. Everyday cotton tee" />
                    <div className="admin-form-grid">
                        <Field label="SKU" placeholder="TEE-SGE-M" />
                        <Field label="Barcode" placeholder="Manufacturer or internal code" />
                    </div>
                    <div className="admin-form-grid">
                        <Field label="Category">
                            <select>
                                <option>Apparel</option>
                                <option>Home & Living</option>
                                <option>Food & Beverage</option>
                                <option>Electronics</option>
                            </select>
                        </Field>
                        <Field label="Base unit">
                            <select>
                                <option>Each</option>
                                <option>Kilogram</option>
                                <option>Litre</option>
                            </select>
                        </Field>
                    </div>
                </div>
                <div className="admin-form-section">
                    <span className="admin-eyebrow">VARIANT & PRICING</span>
                    <Field label="Variant" placeholder="Sage / Medium" />
                    <div className="admin-form-grid">
                        <Field label="Selling price (KES)" type="number" placeholder="0.00" />
                        <Field label="Cost price (KES)" type="number" placeholder="0.00" />
                    </div>
                </div>
                <div className="admin-form-section">
                    <span className="admin-eyebrow">PRODUCT IMAGES</span>
                    <div className="admin-image-placeholder">
                        <Icon name="image" />
                        <strong>Bring your product into focus</strong>
                        <span>Product and variant images will appear here.</span>
                        <button type="button" className="admin-button secondary" disabled>
                            Upload images · coming later
                        </button>
                    </div>
                </div>
            </>
        );
    if (mode === 'Start stocktake')
        return (
            <>
                <BranchField />
                <Field label="Location" placeholder="e.g. Main stockroom" />
                <Field label="Count scope">
                    <select>
                        <option>Full location stocktake</option>
                        <option>Cycle count · selected products</option>
                        <option>Category count</option>
                    </select>
                </Field>
                <Field label="Assign counter" placeholder="Select a team member" />
                <div className="admin-notice">
                    <Icon name="info-circle" />
                    <p>
                        A live stocktake will freeze movements at the counted location. This preview does not freeze or
                        change stock.
                    </p>
                </div>
            </>
        );
    if (mode === 'Blind count preview')
        return (
            <>
                <div className="admin-notice">
                    <Icon name="eye-slash" />
                    <p>Blind count · expected quantities are hidden.</p>
                </div>
                <Field label="Count reference">
                    <input value="CNT-0014 · Shelf A / Zone 01" readOnly />
                </Field>
                <div className="admin-scan">
                    <Icon name="barcode" />
                    <div>
                        <strong>Scan or search a product</strong>
                        <small>Scanner integration will be connected later.</small>
                    </div>
                    <button type="button" className="admin-icon" disabled aria-label="Camera scanning unavailable">
                        <Icon name="camera" />
                    </button>
                </div>
                <ProductField />
                <Field label="Counted quantity" type="number" placeholder="Enter the physical count" />
                <Field label="Observation notes" placeholder="e.g. Two units with damaged packaging" />
            </>
        );
    if (mode === 'Transfer stock')
        return (
            <>
                <div className="admin-form-grid">
                    <BranchField label="Source branch" />
                    <BranchField label="Destination branch" />
                </div>
                <ProductField />
                <div className="admin-form-grid">
                    <Field label="Quantity" type="number" placeholder="0" />
                    <Field label="Unit">
                        <select>
                            <option>Each</option>
                            <option>Carton · 12 each</option>
                        </select>
                    </Field>
                </div>
                <Field label="Transfer notes" placeholder="Reason for this transfer" />
            </>
        );
    if (mode === 'Receive stock')
        return (
            <>
                <Field label="Purchase order">
                    <select>
                        {purchaseOrders.map((order) => (
                            <option key={order[0]}>
                                {order[0]} · {order[1]}
                            </option>
                        ))}
                    </select>
                </Field>
                <BranchField />
                <ProductField />
                <div className="admin-form-grid">
                    <Field label="Received quantity" type="number" placeholder="0" />
                    <Field label="Unit">
                        <select>
                            <option>Each</option>
                            <option>Carton · 12 each</option>
                        </select>
                    </Field>
                </div>
                <Field label="Lot / serial reference" placeholder="If this product requires tracking" />
                <Field label="Delivery note" placeholder="Supplier delivery reference" />
            </>
        );
    if (mode === 'New adjustment')
        return (
            <>
                <BranchField />
                <ProductField />
                <Field label="Reason">
                    <select>
                        <option>Damage</option>
                        <option>Expiry</option>
                        <option>Quality inspection</option>
                        <option>Count correction</option>
                    </select>
                </Field>
                <Field label="Quantity change" type="number" placeholder="e.g. −2" />
                <Field label="Notes" placeholder="Explain the adjustment" />
            </>
        );
    if (mode === 'New purchase order')
        return (
            <>
                <Field label="Supplier">
                    <select>
                        {suppliers.map((supplier) => (
                            <option key={supplier[0]}>{supplier[0]}</option>
                        ))}
                    </select>
                </Field>
                <BranchField label="Receiving branch" />
                <ProductField />
                <div className="admin-form-grid">
                    <Field label="Quantity" type="number" placeholder="0" />
                    <Field label="Expected delivery" type="date" />
                </div>
            </>
        );
    return (
        <>
            <Field label="Supplier name" placeholder="Business or trading name" />
            <Field label="Contact person" placeholder="Full name" />
            <Field label="Email address" type="email" placeholder="orders@supplier.example" />
            <Field label="Lead time (days)" type="number" placeholder="7" />
        </>
    );
}

export default function Inventory() {
    const { url } = usePage();
    const screen = screens.find((item) => item.path === url.split('?')[0]) ?? screens[0];
    const [dialog, setDialog] = useState<string | null>(null);
    const [detail, setDetail] = useState<Product | string[] | null>(null);
    const [tab, setTab] = useState('primary');
    const [search, setSearch] = useState('');
    const [status, setStatus] = useState('All statuses');
    const [branch, setBranch] = useState('All branches');
    const filtered = products.filter(
        (product) =>
            `${product.name} ${product.sku} ${product.category}`.toLowerCase().includes(search.toLowerCase()) &&
            (status === 'All statuses' || product.status === status),
    );
    const view = (value: Product | string[]) => {
        setDetail(value);
        setDialog('Details');
    };
    const detailsButton = (label: string, onClick: () => void) => (
        <button type="button" className="admin-icon" aria-label={`View ${label}`} onClick={onClick}>
            <Icon name="arrow-up-right" />
        </button>
    );
    const staticRows = (rows: string[][]) =>
        rows.map((row) => [
            ...row.slice(0, -1),
            <Badge key="status">{row[row.length - 1]}</Badge>,
            detailsButton(row[0], () => view(row)),
        ]);
    const toolbar = (
        <div className="admin-toolbar">
            <label className="admin-search">
                <Icon name="search" />
                <span className="admin-sr-only">Search products</span>
                <input
                    value={search}
                    onChange={(event) => setSearch(event.target.value)}
                    placeholder="Search product name, SKU or category…"
                />
            </label>
            <label>
                <span className="admin-sr-only">Product status</span>
                <select value={status} onChange={(event) => setStatus(event.target.value)}>
                    {['All statuses', 'In stock', 'Low stock', 'Expiring soon', 'Out of stock', 'Quarantined'].map(
                        (value) => (
                            <option key={value}>{value}</option>
                        ),
                    )}
                </select>
            </label>
            <button type="button" className="admin-button secondary" disabled>
                <Icon name="download" />
                Export
            </button>
        </div>
    );
    const movementTable = (
        <Table
            caption="Recent stock movements"
            headers={['Product', 'Branch', 'Movement', 'Quantity', 'When', 'Status']}
            rows={movements.map((movement) => [
                <ProductCell key="product" product={movement.product} />,
                movement.branch,
                <span key="type">
                    {movement.type}
                    <small className="admin-secondary">{movement.ref}</small>
                </span>,
                <strong key="quantity" className="admin-number">
                    {movement.quantity}
                </strong>,
                movement.time,
                <Badge key="status">{movement.status}</Badge>,
            ])}
        />
    );

    return (
        <AdminLayout title={screen.title} subtitle={screen.subtitle}>
            {screen.key === 'overview' && <PendingActionsPanel />}
            <div className="admin-preview-bar">
                <span>
                    <Icon name="eye" />
                    <strong>Inventory workspace preview</strong>
                    <span className="admin-preview-caption">Explore the interface with sample data.</span>
                </span>
                <span className="admin-sample-tag">SAMPLE DATA</span>
            </div>
            {screen.key === 'overview' ? (
                <>
                    <section className="admin-overview-intro">
                        <div>
                            <span className="admin-eyebrow">THE DETAILS THAT KEEP YOU MOVING</span>
                            <h2>
                                A clearer view.
                                <br />
                                <span className="admin-gradient">A better-stocked tomorrow.</span>
                            </h2>
                            <p>Your products. Your branches. Everything in the right place.</p>
                            <Link className="admin-button" href="/admin/inventory/stock">
                                Explore inventory <Icon name="arrow-right" />
                            </Link>
                        </div>
                        <div className="admin-overview-art" aria-hidden="true">
                            <div />
                            <div />
                            <div />
                            <span>
                                LOKI<small>EVERY DETAIL. CONNECTED.</small>
                            </span>
                        </div>
                    </section>
                    <section className="admin-stat-grid" aria-label="Sample inventory statistics">
                        {[
                            ['Products', '6', 'Every variant, in one place', 'box', 'brand', 'products'],
                            ['Units on hand', '186', 'Across three sample branches', 'warehouse', 'teal', 'stock'],
                            [
                                'Low-stock items',
                                '1',
                                'A little attention goes a long way',
                                'exclamation-triangle',
                                'amber',
                                'stock',
                            ],
                            ['Stock value', 'KES 189,800', 'Sample carrying value', 'wallet', 'pink', 'reports'],
                            [
                                'Pending transfers',
                                '2',
                                'Keep your branches connected',
                                'arrow-right-arrow-left',
                                'teal',
                                'transfers',
                            ],
                        ].map(([label, value, caption, icon, tone, path]) => (
                            <Link
                                key={label}
                                href={`/admin/inventory/${path}`}
                                className={`admin-stat-card tone-${tone}`}
                            >
                                <div className="admin-stat-top">
                                    <span>{label}</span>
                                    <Icon name={icon} />
                                </div>
                                <strong className={label === 'Stock value' ? 'is-currency' : ''}>{value}</strong>
                                <div className="admin-stat-bottom">
                                    <span>{caption}</span>
                                    <Icon name="arrow-up-right" />
                                </div>
                            </Link>
                        ))}
                    </section>
                    <Panel
                        title="Recent stock movements"
                        eyebrow="YOUR INVENTORY, AT A GLANCE"
                        action={
                            <Link className="admin-text-link" href="/admin/inventory/stock">
                                View stock <Icon name="arrow-right" />
                            </Link>
                        }
                    >
                        {movementTable}
                    </Panel>
                    <div className="admin-bottom-grid">
                        <Panel title="A little stock attention" eyebrow="KEEP THE SHELVES READY">
                            <div className="admin-attention">
                                {[products[1], products[3], products[2]].map((product) => (
                                    <button type="button" key={product.id} onClick={() => view(product)}>
                                        <ProductCell product={product} />
                                        <Badge>{product.status}</Badge>
                                        <Icon name="angle-right" />
                                    </button>
                                ))}
                            </div>
                        </Panel>
                        <Panel title="Your next move" eyebrow="QUICK ACTIONS">
                            <div className="admin-quick-actions">
                                {[
                                    ['Add product', 'box'],
                                    ['Receive stock', 'download'],
                                    ['Transfer stock', 'arrow-right-arrow-left'],
                                    ['Start stocktake', 'list-check'],
                                ].map(([label, icon]) => (
                                    <button type="button" key={label} onClick={() => setDialog(label)}>
                                        <Icon name={icon} />
                                        <span>{label}</span>
                                        <Icon name="arrow-up-right" />
                                    </button>
                                ))}
                            </div>
                        </Panel>
                    </div>
                </>
            ) : (
                <>
                    <div className="admin-section-actions">
                        <span className="admin-section-note">
                            <Icon name="database" />
                            Sample workspace · 3 branches
                        </span>
                        <div className="admin-actions">
                            {screen.key === 'stock' && (
                                <label className="admin-branch-select">
                                    <span className="admin-sr-only">Branch view</span>
                                    <select value={branch} onChange={(event) => setBranch(event.target.value)}>
                                        {branches.map((value) => (
                                            <option key={value}>{value}</option>
                                        ))}
                                    </select>
                                </label>
                            )}
                            {screen.key === 'products' && (
                                <Action onClick={() => setDialog('Add product')}>Add product</Action>
                            )}
                            {screen.key === 'stock' && (
                                <Action icon="download" onClick={() => setDialog('Receive stock')}>
                                    Receive stock
                                </Action>
                            )}
                            {screen.key === 'purchasing' && (
                                <Action
                                    onClick={() => setDialog(tab === 'primary' ? 'New purchase order' : 'Add supplier')}
                                >
                                    {tab === 'primary' ? 'New purchase order' : 'Add supplier'}
                                </Action>
                            )}
                            {screen.key === 'transfers' && (
                                <Action onClick={() => setDialog('Transfer stock')}>Transfer stock</Action>
                            )}
                            {screen.key === 'stocktaking' && (
                                <Action onClick={() => setDialog('Start stocktake')}>Start stocktake</Action>
                            )}
                            {screen.key === 'adjustments' && (
                                <Action onClick={() => setDialog('New adjustment')}>New adjustment</Action>
                            )}
                        </div>
                    </div>
                    {screen.key === 'products' && (
                        <Panel title="Product catalogue" eyebrow="THE FOUNDATION OF YOUR STOCK">
                            {toolbar}
                            <Table
                                caption="Product catalogue"
                                headers={['Product / SKU', 'Category', 'Selling price', 'On hand', 'Status', 'Details']}
                                rows={filtered.map((product) => [
                                    <ProductCell key="product" product={product} />,
                                    product.category,
                                    `KES ${product.price}`,
                                    product.onHand,
                                    <Badge key="status">{product.status}</Badge>,
                                    detailsButton(product.name, () => view(product)),
                                ])}
                            />
                            {filtered.length === 0 && (
                                <div className="admin-empty">
                                    <Icon name="search" />
                                    <h3>No matching products</h3>
                                    <p>Try another name, SKU or status.</p>
                                </div>
                            )}
                            <div className="admin-table-footer">
                                Showing {filtered.length} of {products.length} sample products
                                <span>Images shown as placeholders</span>
                            </div>
                        </Panel>
                    )}
                    {screen.key === 'stock' && (
                        <>
                            <Panel
                                title={
                                    branch === 'All branches'
                                        ? 'Consolidated stock position'
                                        : `${branch} · layout preview`
                                }
                                eyebrow="EVERY UNIT, ACCOUNTED FOR"
                            >
                                <div className="admin-inline-note">
                                    Quantities below are consolidated sample figures. Branch-specific data will be
                                    connected later.
                                </div>
                                <Table
                                    caption="Stock position"
                                    headers={[
                                        'Product',
                                        'On hand',
                                        'Reserved',
                                        'Unavailable',
                                        'Available',
                                        'In transit',
                                        'Details',
                                    ]}
                                    rows={products.map((product) => [
                                        <ProductCell key="product" product={product} />,
                                        product.onHand,
                                        product.reserved,
                                        product.unavailable,
                                        <strong key="available">
                                            {product.onHand - product.reserved - product.unavailable}
                                        </strong>,
                                        product.transit,
                                        detailsButton(product.name, () => view(product)),
                                    ])}
                                />
                            </Panel>
                            <div className="admin-spaced">
                                <Panel title="Movement history" eyebrow="FROM RECEIPT TO SHELF">
                                    {movementTable}
                                </Panel>
                            </div>
                        </>
                    )}
                    {screen.key === 'purchasing' && (
                        <Panel title="Purchasing workspace" eyebrow="GOOD RELATIONSHIPS. BETTER STOCK.">
                            <div className="admin-tabs" role="tablist" aria-label="Purchasing view">
                                {[
                                    ['primary', 'Purchase orders'],
                                    ['secondary', 'Suppliers'],
                                ].map(([key, label]) => (
                                    <button
                                        type="button"
                                        role="tab"
                                        aria-selected={tab === key}
                                        key={key}
                                        onClick={() => setTab(key)}
                                    >
                                        {label}
                                    </button>
                                ))}
                            </div>
                            {tab === 'primary' ? (
                                <Table
                                    caption="Purchase orders"
                                    headers={[
                                        'Reference',
                                        'Supplier',
                                        'Destination',
                                        'Quantity',
                                        'Total',
                                        'Status',
                                        'Details',
                                    ]}
                                    rows={staticRows(purchaseOrders)}
                                />
                            ) : (
                                <Table
                                    caption="Suppliers"
                                    headers={['Supplier', 'Category', 'Contact', 'Lead time', 'Status', 'Details']}
                                    rows={staticRows(suppliers)}
                                />
                            )}
                            <div className="admin-table-footer">
                                Sample purchasing records
                                <button
                                    type="button"
                                    className="admin-text-link"
                                    onClick={() => setDialog('Receive stock')}
                                >
                                    Preview receiving <Icon name="arrow-right" />
                                </button>
                            </div>
                        </Panel>
                    )}
                    {screen.key === 'transfers' && (
                        <Panel title="Branch transfers" eyebrow="CONNECTED FROM DISPATCH TO RECEIPT">
                            <Table
                                caption="Stock transfers"
                                headers={['Reference', 'From', 'To', 'Product', 'Quantity', 'Status', 'Details']}
                                rows={staticRows(transfers)}
                            />
                        </Panel>
                    )}
                    {screen.key === 'stocktaking' && (
                        <>
                            <Panel
                                title="Stocktakes & cycle counts"
                                eyebrow="CONFIDENCE IN EVERY COUNT"
                                action={
                                    <button
                                        type="button"
                                        className="admin-text-link"
                                        onClick={() => setDialog('Blind count preview')}
                                    >
                                        Preview blind count <Icon name="arrow-right" />
                                    </button>
                                }
                            >
                                <Table
                                    caption="Stocktaking sessions"
                                    headers={['Reference', 'Branch', 'Scope', 'Counter', 'Status', 'Details']}
                                    rows={staticRows(counts)}
                                />
                            </Panel>
                            <div className="admin-workflow">
                                {[
                                    ['01', 'Plan & assign', 'Choose a location, count scope and counting team.'],
                                    [
                                        '02',
                                        'Count with clarity',
                                        'Scan or enter physical quantities in blind-count mode.',
                                    ],
                                    [
                                        '03',
                                        'Review & reconcile',
                                        'Review variances before an authorized reconciliation.',
                                    ],
                                ].map(([number, title, caption]) => (
                                    <div key={number}>
                                        <span>{number}</span>
                                        <h3>{title}</h3>
                                        <p>{caption}</p>
                                    </div>
                                ))}
                            </div>
                        </>
                    )}
                    {screen.key === 'adjustments' && (
                        <Panel title="Stock adjustments" eyebrow="A REASON BEHIND EVERY CHANGE">
                            <Table
                                caption="Stock adjustments"
                                headers={['Reference', 'Product', 'Branch', 'Reason', 'Quantity', 'Status', 'Details']}
                                rows={staticRows(adjustments)}
                            />
                        </Panel>
                    )}
                    {screen.key === 'tracking' && (
                        <Panel title="Traceability register" eyebrow="THE STORY BEHIND YOUR STOCK">
                            <div className="admin-tabs" role="tablist" aria-label="Tracking view">
                                {[
                                    ['primary', 'Lots & expiry'],
                                    ['secondary', 'Serial numbers'],
                                ].map(([key, label]) => (
                                    <button
                                        type="button"
                                        key={key}
                                        role="tab"
                                        aria-selected={tab === key}
                                        onClick={() => setTab(key)}
                                    >
                                        {label}
                                    </button>
                                ))}
                            </div>
                            {tab === 'primary' ? (
                                <Table
                                    caption="Lots and expiry dates"
                                    headers={[
                                        'Lot reference',
                                        'Product',
                                        'Location',
                                        'Quantity',
                                        'Expiry',
                                        'Status',
                                        'Details',
                                    ]}
                                    rows={staticRows(lots)}
                                />
                            ) : (
                                <Table
                                    caption="Serial numbers"
                                    headers={['Serial number', 'Product', 'Location', 'Receipt', 'Status', 'Details']}
                                    rows={staticRows(serials)}
                                />
                            )}
                        </Panel>
                    )}
                    {screen.key === 'reports' && (
                        <>
                            <Panel title="Inventory insights" eyebrow="THE NUMBERS BEHIND THE NEXT MOVE">
                                <div className="admin-toolbar">
                                    <Field label="Branch">
                                        <select>
                                            {branches.map((value) => (
                                                <option key={value}>{value}</option>
                                            ))}
                                        </select>
                                    </Field>
                                    <Field label="Reporting period">
                                        <select>
                                            <option>This month · sample</option>
                                            <option>Last 30 days · sample</option>
                                        </select>
                                    </Field>
                                    <button type="button" className="admin-button secondary" disabled>
                                        <Icon name="download" />
                                        Export report
                                    </button>
                                </div>
                                <div className="admin-report-metrics">
                                    {[
                                        ['KES 189,800', 'Sample carrying value'],
                                        ['1 product', 'Below reorder level'],
                                        ['1 lot', 'Approaching expiry'],
                                    ].map(([value, label]) => (
                                        <div key={label}>
                                            <strong>{value}</strong>
                                            <span>{label}</span>
                                        </div>
                                    ))}
                                </div>
                            </Panel>
                            <div className="admin-spaced">
                                <Panel title="Top products" eyebrow="WHAT IS MOVING OFF YOUR SHELVES">
                                    <Table
                                        caption="Sample top products"
                                        headers={['Product', 'Net units sold', 'Net revenue', 'Trend']}
                                        rows={[products[0], products[2], products[5]].map((product, index) => [
                                            <ProductCell key="product" product={product} />,
                                            [128, 94, 61][index],
                                            ['KES 230,400', 'KES 117,500', 'KES 134,200'][index],
                                            <span key="trend" className="admin-trend">
                                                <Icon name="arrow-up-right" />
                                                Sample trend
                                            </span>,
                                        ])}
                                    />
                                </Panel>
                            </div>
                        </>
                    )}
                </>
            )}
            <Dialog
                visible={dialog !== null}
                onHide={() => {
                    setDialog(null);
                    setDetail(null);
                }}
                header={
                    dialog === 'Details'
                        ? detail && !Array.isArray(detail)
                            ? detail.name
                            : (detail?.[0] ?? 'Details')
                        : (dialog ?? '')
                }
                modal
                dismissableMask
                blockScroll
                draggable={false}
                className={`pos-admin admin-preview-dialog${dialog === 'Add product' || dialog === 'Details' ? ' is-drawer' : ''}`}
                position={dialog === 'Add product' || dialog === 'Details' ? 'right' : 'center'}
            >
                <div className="admin-preview-message">
                    <Icon name="info-circle" />
                    Preview only—changes are not saved.
                </div>
                <div className="admin-preview-form">
                    {dialog === 'Details' && detail ? (
                        Array.isArray(detail) ? (
                            <>
                                <div className="admin-detail-values">
                                    {detail.map((value, index) => (
                                        <span key={index}>{value}</span>
                                    ))}
                                </div>
                                <p className="admin-help">
                                    This is a sample record. Posting, approvals and traceability events will be
                                    connected during implementation.
                                </p>
                                <div className="admin-timeline">
                                    <span>
                                        <Icon name="check-circle" />
                                        Sample record created
                                    </span>
                                    <span>
                                        <Icon name="clock" />
                                        Next workflow action
                                    </span>
                                </div>
                            </>
                        ) : (
                            <>
                                <ProductCell product={detail} />
                                <dl className="admin-detail-list">
                                    {[
                                        ['Category', detail.category],
                                        ['Supplier', detail.supplier],
                                        ['Selling price', `KES ${detail.price}`],
                                        ['Cost price', `KES ${detail.cost}`],
                                        ['On hand', String(detail.onHand)],
                                        ['Reserved', String(detail.reserved)],
                                        ['Unavailable', String(detail.unavailable)],
                                        ['In transit', String(detail.transit)],
                                    ].map(([label, value]) => (
                                        <div key={label}>
                                            <dt>{label}</dt>
                                            <dd>{value}</dd>
                                        </div>
                                    ))}
                                </dl>
                                <Badge>{detail.status}</Badge>
                                <p className="admin-help">
                                    Consolidated sample stock. Branch allocations and product photos will be connected
                                    later.
                                </p>
                            </>
                        )
                    ) : (
                        <PreviewFields key={dialog} mode={dialog ?? ''} />
                    )}
                </div>
                <div className="admin-dialog-footer">
                    <button
                        type="button"
                        className="admin-button secondary"
                        onClick={() => {
                            setDialog(null);
                            setDetail(null);
                        }}
                    >
                        Close preview
                    </button>
                    {dialog !== 'Details' && (
                        <button type="button" className="admin-button" disabled>
                            Save · preview only
                        </button>
                    )}
                </div>
            </Dialog>
        </AdminLayout>
    );
}
