import { decimalMoney } from '../../features/commercial/money';
import { csrfRequest } from '../../components/csrfRequest';
import { randomUUID } from '../../features/inventory/uuid';
import { Link, router } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import { Dialog } from 'primereact/dialog';
import AdminLayout from '../../layouts/AdminLayout';
import { PendingActionsPanel } from '../../components/AdminExperience';
import { can, canAny, type Business, type Workspace } from '../../types/workspace';
import Editor, { type EditorState } from '../../features/inventory/Editor';
import Document from '../../features/inventory/Document';
import Media from '../../features/inventory/Media';
import ProductImage from '../../features/inventory/ProductImage';
import Scanner from '../../features/inventory/Scanner';
import { Empty, Status, Table } from '../../features/inventory/Fields';
import { label, request, rows, value, type Detail, type InventoryData, type Row } from '../../features/inventory/api';
import { screens } from './navigation';
import '../../styles/inventory.css';

type Props = {
    workspace?: Workspace;
    businesses: Business[];
    screen: string;
    data: InventoryData;
    filters?: { search?: string; status?: string; branch?: string; page?: number; record?: string; view?: string };
};
export default function InventoryWorkspace({ workspace, screen, data, filters = {} }: Props) {
    const [editor, setEditor] = useState<EditorState | null>(null);
    const [media, setMedia] = useState<{ owner: Row; variant?: boolean; documentId?: string } | null>(null);
    const [search, setSearch] = useState(filters.search ?? '');
    const [notice, setNotice] = useState('');
    const [tab, setTab] = useState('');
    const [scanResult, setScanResult] = useState<Row | null>(null);
    const [trace, setTrace] = useState<Row[] | null>(null);
    const showTrace = async (kind: string, record: string) => {
        try {
            const result = await request(`${base}/assets/${kind}/${record}`, undefined, 'GET');
            setTrace(result.entries as Row[]);
        } catch (error) {
            setNotice(error instanceof Error ? error.message : 'Trace unavailable.');
        }
    };
    const meta = screens.find((item) => item.key === screen) ?? screens[0];
    const base = `/businesses/${workspace?.business.id}/inventory`;
    const branch = filters.branch || '0';
    const reload = () => router.reload({ only: ['data', 'workspace'] });
    const records = (key: string) => rows(data, key);
    const detail = data.detail as Detail | undefined;
    useEffect(() => {
        const pending = [...rows(data, 'label_jobs'), ...rows(data, 'media'), ...rows(data, 'imports')].some((row) =>
            ['queued', 'rendering', 'uploaded', 'processing'].includes(value(row, 'status')),
        );
        if (!pending) return;
        const timer = setTimeout(() => router.reload({ only: ['data'] }), 7000);
        return () => clearTimeout(timer);
    }, [data]);
    const visit = (next: Record<string, string | number | undefined>) =>
        router.get(meta.path, { ...filters, ...next }, { preserveState: true, preserveScroll: true });
    const create = (mode: string, title: string, initial?: Record<string, string>, record?: Row) =>
        setEditor({ mode, title, initial, record });
    const stockDocument = (kind: string) => create('document', `New ${label(kind).toLowerCase()}`, { kind });
    const permission = (key: string) => canAny(workspace, key);
    const documentTable = records('documents').length ? (
        <Table title="Stock documents" headers={['Reference', 'Type', 'Branch', 'Status', 'Date', '']}>
            {records('documents').map((doc) => (
                <tr key={value(doc, 'id')}>
                    <td>
                        <strong>{value(doc, 'reference')}</strong>
                        <code className="inv-reference">{value(doc, 'id')}</code>
                    </td>
                    <td>{label(value(doc, 'kind'))}</td>
                    <td>
                        {workspace?.branches.find((item) => item.id === doc.branch_id)?.name ?? 'Branch'}
                        {doc.destination_branch_id !== '0' && (
                            <small className="inv-block">
                                To{' '}
                                {workspace?.branches.find((item) => item.id === doc.destination_branch_id)?.name ??
                                    doc.destination_branch_id}
                            </small>
                        )}
                    </td>
                    <td>
                        <Status>{value(doc, 'status')}</Status>
                    </td>
                    <td>{value(doc, 'document_date')}</td>
                    <td>
                        <button type="button" className="inv-link" onClick={() => visit({ record: value(doc, 'id') })}>
                            Open document <i className="pi pi-arrow-up-right" aria-hidden="true" />
                        </button>
                    </td>
                </tr>
            ))}
        </Table>
    ) : (
        <Empty>No documents match this view. Create a draft to begin the workflow.</Empty>
    );
    const uploadCSV = async (file?: File, manifest = false) => {
        if (!file) return;
        try {
            if (file.size > 5 * 1024 * 1024) throw new Error('CSV files must be under 5 MB.');
            const response = await csrfRequest(`${base}/catalogue/${manifest ? 'media-manifests' : 'imports'}`, {
                method: 'POST',
                headers: {
                    Accept: 'application/json',
                    'Content-Type': 'text/csv',
                },
                body: file,
            });
            const result = (await response.json()) as { message?: string };
            if (!response.ok) throw new Error(result.message ?? 'CSV preview failed.');
            setNotice('Preview created. Review row errors before confirming the import.');
            reload();
        } catch (error) {
            setNotice(error instanceof Error ? error.message : 'Preview failed.');
        }
    };
    const markLabels = async (job: Row, action: string) => {
        try {
            await request(`${base}/assets/${action}/${job.id}`, {});
            reload();
        } catch (error) {
            setNotice(error instanceof Error ? error.message : 'Action failed.');
        }
    };
    return (
        <AdminLayout title={meta.title} subtitle={meta.subtitle}>
            {!workspace ? (
                <section className="inv-panel">
                    <Empty>Create your business workspace to start managing inventory.</Empty>
                    <Link href="/admin/activation" className="admin-button">
                        Set up workspace
                    </Link>
                </section>
            ) : (
                <>
                    <div className="inv-workspace-bar">
                        <span>
                            <i className="pi pi-shield" aria-hidden="true" />
                            {workspace.business.name}
                        </span>
                        <span>
                            <i className="pi pi-building" aria-hidden="true" />
                            {branch === '0'
                                ? 'All authorized branches'
                                : (workspace.branches.find((item) => item.id === branch)?.name ?? 'Selected branch')}
                        </span>
                        <span className="inv-live-dot">Live inventory</span>
                    </div>
                    {notice && (
                        <div className="inv-notice" role="status">
                            {notice}
                            <button type="button" className="inv-link" onClick={() => setNotice('')}>
                                Dismiss
                            </button>
                        </div>
                    )}
                    {detail ? (
                        <>
                            <Document
                                key={`${detail.document.id}-${detail.document.revision}`}
                                detail={detail}
                                data={data}
                                workspace={workspace}
                                base={base}
                                close={() => visit({ record: undefined })}
                                reload={reload}
                                edit={setEditor}
                            />
                            {can(
                                workspace,
                                {
                                    goods_receipt: 'receiving.post',
                                    supplier_return: 'supplier_returns.create',
                                    count: 'counts.review',
                                }[value(detail.document, 'kind') as 'goods_receipt'] ?? 'adjustments.create',
                                value(detail.document, 'branch_id'),
                            ) && (
                                <button
                                    type="button"
                                    className="admin-button is-secondary"
                                    onClick={() =>
                                        setMedia({ owner: detail.document, documentId: value(detail.document, 'id') })
                                    }
                                >
                                    Document images & evidence
                                </button>
                            )}
                        </>
                    ) : (
                        <>
                            {screen === 'overview' && (
                                <>
                                    <div className="inv-overview-grid">
                                        {[
                                            {
                                                title: 'Your catalogue',
                                                text: 'Products, Product codes, packs and images',
                                                path: '/admin/inventory/products',
                                                icon: 'box',
                                            },
                                            {
                                                title: 'Stock visibility',
                                                text: 'On hand, reserved and available',
                                                path: '/admin/inventory/stock',
                                                icon: 'warehouse',
                                            },
                                            {
                                                title: 'Purchasing',
                                                text: 'Orders, deliveries and suppliers',
                                                path: '/admin/inventory/purchasing',
                                                icon: 'truck',
                                            },
                                            {
                                                title: 'Stocktaking',
                                                text: 'Assign, count and reconcile',
                                                path: '/admin/inventory/stocktaking',
                                                icon: 'list-check',
                                            },
                                        ].map((card) => (
                                            <Link key={card.title} href={card.path} className="inv-overview-card">
                                                <span className="inv-card-icon">
                                                    <i className={`pi pi-${card.icon}`} aria-hidden="true" />
                                                </span>
                                                <strong>{card.title}</strong>
                                                <small>{card.text}</small>
                                                <i className="pi pi-arrow-up-right" aria-hidden="true" />
                                            </Link>
                                        ))}
                                    </div>
                                    {records('commercial_summary').length > 0 && (
                                        <Table
                                            title="Today's commercial activity"
                                            headers={[
                                                'Branch',
                                                'Net units',
                                                'Net revenue',
                                                'Gross profit',
                                                'Customer debt',
                                            ]}
                                        >
                                            {records('commercial_summary').map((row) => (
                                                <tr key={value(row, 'branch')}>
                                                    <td>{value(row, 'branch')}</td>
                                                    <td>{value(row, 'net_units', '—')}</td>
                                                    {[
                                                        'net_revenue_minor',
                                                        'gross_profit_minor',
                                                        'customer_debt_minor',
                                                    ].map((key) => (
                                                        <td key={key}>
                                                            {row[key] === undefined
                                                                ? '—'
                                                                : `${value(row, 'currency')} ${decimalMoney(value(row, key, '0'), value(row, 'currency') === 'UGX' ? 0 : 2)}`}
                                                        </td>
                                                    ))}
                                                </tr>
                                            ))}
                                        </Table>
                                    )}
                                    <PendingActionsPanel />
                                    <section className="inv-panel">
                                        <div className="inv-section-heading">
                                            <div>
                                                <h2>Recent inventory documents</h2>
                                            </div>
                                            <Link href="/admin/inventory/adjustments" className="inv-link">
                                                Opening stock & adjustments
                                            </Link>
                                        </div>
                                        {documentTable}
                                    </section>
                                </>
                            )}
                            {screen !== 'overview' && (
                                <form
                                    className="inv-filters"
                                    onSubmit={(event) => {
                                        event.preventDefault();
                                        visit({ search, page: 1 });
                                    }}
                                >
                                    <div className="inv-search">
                                        <i className="pi pi-search" aria-hidden="true" />
                                        <input
                                            aria-label="Search inventory"
                                            value={search}
                                            placeholder={
                                                screen === 'products'
                                                    ? 'Search product name or Product code'
                                                    : 'Search records'
                                            }
                                            onChange={(event) => setSearch(event.target.value)}
                                        />
                                    </div>
                                    <button type="submit" className="admin-button is-secondary">
                                        Search
                                    </button>
                                    <select
                                        aria-label="Filter by branch"
                                        value={branch}
                                        onChange={(event) => visit({ branch: event.target.value, page: 1 })}
                                    >
                                        <option value="0">All authorized branches</option>
                                        {workspace.branches.map((item) => (
                                            <option key={item.id} value={item.id}>
                                                {item.name}
                                            </option>
                                        ))}
                                    </select>
                                    {(filters.search || filters.status) && (
                                        <button
                                            type="button"
                                            className="inv-link"
                                            onClick={() => {
                                                setSearch('');
                                                visit({ search: '', status: '', page: 1 });
                                            }}
                                        >
                                            Clear filters
                                        </button>
                                    )}
                                </form>
                            )}
                            {screen === 'products' && (
                                <>
                                    <div className="inv-toolbar">
                                        {can(workspace, 'catalogue.manage') && (
                                            <>
                                                <button
                                                    type="button"
                                                    className="admin-button admin-action-positive"
                                                    onClick={() => create('product', 'Add product')}
                                                >
                                                    <i className="pi pi-plus" aria-hidden="true" />
                                                    Add product
                                                </button>
                                                <button
                                                    type="button"
                                                    className="admin-button is-secondary"
                                                    onClick={() => create('category', 'Add category')}
                                                >
                                                    Category
                                                </button>
                                                <button
                                                    type="button"
                                                    className="admin-button is-secondary"
                                                    onClick={() => create('brand', 'Add brand')}
                                                >
                                                    Brand
                                                </button>
                                                <button
                                                    type="button"
                                                    className="admin-button is-secondary"
                                                    onClick={() =>
                                                        create('assortment', 'Branch assortment & stock thresholds')
                                                    }
                                                >
                                                    Branch assortment
                                                </button>
                                            </>
                                        )}
                                        {permission('catalogue.import') && (
                                            <button
                                                type="button"
                                                className="admin-button is-secondary"
                                                onClick={() => setTab(tab === 'imports' ? '' : 'imports')}
                                            >
                                                Import CSV
                                            </button>
                                        )}
                                        {permission('catalogue.export') && (
                                            <a className="admin-button is-secondary" href={`${base}/exports/catalogue`}>
                                                Export CSV
                                            </a>
                                        )}
                                    </div>
                                    <Scanner base={base} branch={branch} onScan={setScanResult} />
                                    {scanResult && (
                                        <div className="inv-notice">
                                            <strong>{value(scanResult, 'name')}</strong> · {value(scanResult, 'sku')} ·{' '}
                                            {value(scanResult, 'unit')} × {value(scanResult, 'factor')}
                                            <button
                                                type="button"
                                                className="inv-link"
                                                onClick={() => setScanResult(null)}
                                            >
                                                Dismiss
                                            </button>
                                        </div>
                                    )}
                                    {tab === 'imports' && (
                                        <section className="inv-panel">
                                            <div className="inv-section-heading">
                                                <div>
                                                    <h2>Catalogue import</h2>
                                                </div>
                                                <a href={`${base}/exports/template`} className="inv-link">
                                                    Download CSV template
                                                </a>
                                            </div>
                                            <p className="inv-muted">
                                                Up to 5,000 rows. Required columns: name, sku, base_unit. Optional:
                                                product option, tracking, barcode, format. Stock quantities are posted
                                                through opening stock or receiving.
                                            </p>
                                            <label className="inv-upload">
                                                Choose CSV for preview
                                                <input
                                                    type="file"
                                                    accept=".csv,text/csv"
                                                    onChange={(event) => void uploadCSV(event.target.files?.[0])}
                                                />
                                            </label>
                                            {can(workspace, 'catalogue.media.manage') && (
                                                <>
                                                    <p className="inv-muted">
                                                        For bulk image mapping, upload images first, then use a manifest
                                                        to map each ready asset reference to an exact Product code. The
                                                        filename is retained for review.
                                                    </p>
                                                    <a className="inv-link" href={`${base}/exports/media-template`}>
                                                        Download image manifest template
                                                    </a>
                                                    <label className="inv-upload">
                                                        Preview image manifest
                                                        <input
                                                            type="file"
                                                            accept=".csv,text/csv"
                                                            onChange={(event) =>
                                                                void uploadCSV(event.target.files?.[0], true)
                                                            }
                                                        />
                                                    </label>
                                                    <button
                                                        type="button"
                                                        className="admin-button is-secondary"
                                                        onClick={() =>
                                                            setMedia({ owner: { id: '0', name: 'Bulk image uploads' } })
                                                        }
                                                    >
                                                        Upload images for manifest
                                                    </button>
                                                </>
                                            )}
                                            {records('imports').map((job) => (
                                                <div className="inv-import-job" key={value(job, 'id')}>
                                                    <code>{value(job, 'id')}</code>
                                                    <Status>{value(job, 'status')}</Status>
                                                    <span>
                                                        {value(job, 'posted')} posted · {value(job, 'rejected')}{' '}
                                                        rejected / {value(job, 'total')} rows
                                                    </span>
                                                    {['preview', 'partial', 'failed'].includes(
                                                        value(job, 'status'),
                                                    ) && (
                                                        <button
                                                            type="button"
                                                            className="admin-button is-secondary admin-action-positive"
                                                            onClick={() =>
                                                                void request(
                                                                    `${base}/assets/import-confirmations/${job.id}`,
                                                                    { revision: Number(job.revision) },
                                                                    'POST',
                                                                    randomUUID(),
                                                                )
                                                                    .then(() => {
                                                                        setNotice(
                                                                            'Import confirmed. Processing continues in the background.',
                                                                        );
                                                                        reload();
                                                                    })
                                                                    .catch((error: unknown) =>
                                                                        setNotice(
                                                                            error instanceof Error
                                                                                ? error.message
                                                                                : 'Confirmation failed.',
                                                                        ),
                                                                    )
                                                            }
                                                        >
                                                            Confirm valid rows
                                                        </button>
                                                    )}
                                                </div>
                                            ))}
                                            <Table
                                                title="Latest import preview"
                                                headers={['Row', 'Status', 'Validation result', '']}
                                            >
                                                {records('import_rows').map((row) => (
                                                    <tr key={value(row, 'id')}>
                                                        <td>{value(row, 'row_number')}</td>
                                                        <td>
                                                            <Status>{value(row, 'status')}</Status>
                                                        </td>
                                                        <td>{value(row, 'error') || 'Ready'}</td>
                                                        <td>
                                                            {row.status !== 'posted' &&
                                                                records('imports').find(
                                                                    (job) => job.id === row.import_id,
                                                                )?.kind !== 'media' && (
                                                                    <button
                                                                        type="button"
                                                                        className="inv-link"
                                                                        onClick={() => {
                                                                            try {
                                                                                create(
                                                                                    'importrow',
                                                                                    'Correct import row',
                                                                                    JSON.parse(
                                                                                        value(row, 'payload'),
                                                                                    ) as Record<string, string>,
                                                                                    row,
                                                                                );
                                                                            } catch {
                                                                                setNotice(
                                                                                    'Reload this import preview.',
                                                                                );
                                                                            }
                                                                        }}
                                                                    >
                                                                        Correct row
                                                                    </button>
                                                                )}
                                                        </td>
                                                    </tr>
                                                ))}
                                            </Table>
                                        </section>
                                    )}
                                    <section className="inv-panel">
                                        <div className="inv-section-heading">
                                            <div>
                                                <h2>Products & product options</h2>
                                            </div>
                                            <span className="inv-muted">
                                                {records('products').length} products on this page
                                            </span>
                                        </div>
                                        {records('products').length ? (
                                            <Table
                                                title="Product catalogue"
                                                headers={[
                                                    'Product / variant',
                                                    'Product code & tracking',
                                                    'Status',
                                                    'Controls',
                                                ]}
                                            >
                                                {records('products').flatMap((product) => {
                                                    const variants = records('variants').filter(
                                                        (row) => row.product_id === product.id,
                                                    );
                                                    return variants.map((variant, index) => (
                                                        <tr key={value(variant, 'id')}>
                                                            <td>
                                                                <div className="inv-product-cell">
                                                                    <ProductImage
                                                                        src={value(variant, 'image_url')}
                                                                        name={value(product, 'name')}
                                                                    />
                                                                    <div>
                                                                        <strong>{value(product, 'name')}</strong>
                                                                        <small className="inv-block">
                                                                            {value(variant, 'name')}
                                                                        </small>
                                                                        <small className="inv-block">
                                                                            {value(product, 'description')}
                                                                        </small>
                                                                    </div>
                                                                </div>
                                                            </td>
                                                            <td>
                                                                <code>{value(variant, 'sku')}</code>
                                                                <small className="inv-block">
                                                                    {label(value(variant, 'tracking'))} tracking · ABC{' '}
                                                                    {value(variant, 'abc_grade', 'C')}
                                                                </small>
                                                            </td>
                                                            <td>
                                                                <Status>{value(variant, 'status')}</Status>
                                                            </td>
                                                            <td>
                                                                <div className="inv-row-controls">
                                                                    {can(workspace, 'catalogue.manage') && (
                                                                        <>
                                                                            {index === 0 && (
                                                                                <button
                                                                                    type="button"
                                                                                    className="inv-link"
                                                                                    onClick={() =>
                                                                                        create(
                                                                                            'product',
                                                                                            'Edit product',
                                                                                            undefined,
                                                                                            product,
                                                                                        )
                                                                                    }
                                                                                >
                                                                                    Edit product
                                                                                </button>
                                                                            )}
                                                                            <button
                                                                                type="button"
                                                                                className="inv-link"
                                                                                onClick={() =>
                                                                                    create(
                                                                                        'variant',
                                                                                        'Edit product option',
                                                                                        { base_unit: '', tracking: '' },
                                                                                        variant,
                                                                                    )
                                                                                }
                                                                            >
                                                                                Product option
                                                                            </button>
                                                                            <button
                                                                                type="button"
                                                                                className="inv-link admin-action-positive"
                                                                                onClick={() =>
                                                                                    create(
                                                                                        'variant',
                                                                                        'Add product option',
                                                                                        {
                                                                                            product_id: value(
                                                                                                product,
                                                                                                'id',
                                                                                            ),
                                                                                        },
                                                                                    )
                                                                                }
                                                                            >
                                                                                Add product option
                                                                            </button>
                                                                            {can(
                                                                                workspace,
                                                                                'catalogue.media.manage',
                                                                            ) && (
                                                                                <button
                                                                                    type="button"
                                                                                    className="inv-link"
                                                                                    onClick={() =>
                                                                                        setMedia({
                                                                                            owner: variant,
                                                                                            variant: true,
                                                                                        })
                                                                                    }
                                                                                >
                                                                                    Images
                                                                                </button>
                                                                            )}
                                                                            {can(
                                                                                workspace,
                                                                                'catalogue.identifiers.manage',
                                                                            ) && (
                                                                                <>
                                                                                    <button
                                                                                        type="button"
                                                                                        className="inv-link"
                                                                                        onClick={() =>
                                                                                            create(
                                                                                                'barcode',
                                                                                                'Assign barcode',
                                                                                                {
                                                                                                    variant_id: value(
                                                                                                        variant,
                                                                                                        'id',
                                                                                                    ),
                                                                                                },
                                                                                            )
                                                                                        }
                                                                                    >
                                                                                        Barcode
                                                                                    </button>
                                                                                    <button
                                                                                        type="button"
                                                                                        className="inv-link"
                                                                                        onClick={() =>
                                                                                            create(
                                                                                                'conversion',
                                                                                                'Add / revise pack conversion',
                                                                                                {
                                                                                                    variant_id: value(
                                                                                                        variant,
                                                                                                        'id',
                                                                                                    ),
                                                                                                },
                                                                                            )
                                                                                        }
                                                                                    >
                                                                                        Packs
                                                                                    </button>
                                                                                </>
                                                                            )}
                                                                        </>
                                                                    )}
                                                                    {permission('barcode.print') && (
                                                                        <button
                                                                            type="button"
                                                                            className="inv-link"
                                                                            onClick={() =>
                                                                                create(
                                                                                    'labels',
                                                                                    'Print barcode labels',
                                                                                    {
                                                                                        barcode_id: value(
                                                                                            records('barcodes').find(
                                                                                                (row) =>
                                                                                                    row.variant_id ===
                                                                                                        variant.id &&
                                                                                                    row.status ===
                                                                                                        'active',
                                                                                            ),
                                                                                            'id',
                                                                                        ),
                                                                                    },
                                                                                )
                                                                            }
                                                                        >
                                                                            Labels
                                                                        </button>
                                                                    )}
                                                                </div>
                                                            </td>
                                                        </tr>
                                                    ));
                                                })}
                                            </Table>
                                        ) : (
                                            <Empty>Your catalogue is ready for its first product.</Empty>
                                        )}
                                    </section>
                                </>
                            )}
                            {['stock', 'reports'].includes(screen) && (
                                <>
                                    <div className="inv-toolbar">
                                        <button
                                            type="button"
                                            className={`admin-button ${tab !== 'movements' && tab !== 'valuation' ? '' : 'is-secondary'}`}
                                            onClick={() => setTab('')}
                                        >
                                            Availability
                                        </button>
                                        <button
                                            type="button"
                                            className="admin-button is-secondary"
                                            onClick={() => setTab('movements')}
                                        >
                                            Movement history
                                        </button>
                                        {permission('inventory.valuation.view') && (
                                            <button
                                                type="button"
                                                className="admin-button is-secondary"
                                                onClick={() => setTab('valuation')}
                                            >
                                                Branch valuation
                                            </button>
                                        )}
                                        {permission('inventory.view_other_branches') && (
                                            <button
                                                type="button"
                                                className="admin-button is-secondary"
                                                onClick={() =>
                                                    visit({
                                                        view: filters.view === 'availability' ? '' : 'availability',
                                                        page: 1,
                                                    })
                                                }
                                            >
                                                Other branch availability
                                            </button>
                                        )}
                                    </div>
                                    {screen === 'reports' && (
                                        <div className="inv-notice">
                                            Stock availability, movements and weighted average valuation are live. Sales
                                            rankings, customer credit, supplier settlement and advanced analytics follow
                                            in Batch 3.
                                        </div>
                                    )}
                                    <section className="inv-panel">
                                        <div className="inv-section-heading">
                                            <div>
                                                <h2>
                                                    {tab === 'movements'
                                                        ? 'Immutable movement history'
                                                        : tab === 'valuation'
                                                          ? 'Owned stock valuation'
                                                          : 'Stock by branch & location'}
                                                </h2>
                                            </div>
                                        </div>
                                        {tab === 'movements' ? (
                                            <Table
                                                title="Movement history"
                                                headers={[
                                                    'Journal / item',
                                                    'Branch / location',
                                                    'Bucket',
                                                    'Quantity',
                                                    'Value',
                                                    'Posted',
                                                ]}
                                            >
                                                {records('movements').map((row) => (
                                                    <tr key={value(row, 'id')}>
                                                        <td>
                                                            <code>{value(row, 'journal_id')}</code>
                                                            <small className="inv-block">
                                                                {records('variant_options').find(
                                                                    (item) => item.id === row.variant_id,
                                                                )?.sku ?? row.variant_id}
                                                            </small>
                                                        </td>
                                                        <td>
                                                            {
                                                                workspace.branches.find(
                                                                    (item) => item.id === row.branch_id,
                                                                )?.name
                                                            }
                                                            <small className="inv-block">
                                                                {records('locations').find(
                                                                    (item) => item.id === row.location_id,
                                                                )?.name ??
                                                                    (row.transit_id !== '0'
                                                                        ? 'In transit'
                                                                        : row.location_id)}
                                                            </small>
                                                        </td>
                                                        <td>{value(row, 'bucket')}</td>
                                                        <td>{value(row, 'quantity')}</td>
                                                        <td>{value(row, 'value', 'Restricted')}</td>
                                                        <td>{new Date(value(row, 'created_at')).toLocaleString()}</td>
                                                    </tr>
                                                ))}
                                            </Table>
                                        ) : tab === 'valuation' ? (
                                            <>
                                                <p className="inv-muted">
                                                    Weighted average cost is pooled by branch and product option and
                                                    includes owned stock in transit.
                                                </p>
                                                <Table
                                                    title="Branch valuation"
                                                    headers={[
                                                        'Branch',
                                                        'Product option',
                                                        'Owned quantity',
                                                        'Value',
                                                        'Average cost',
                                                    ]}
                                                >
                                                    {records('valuations').map((row) => (
                                                        <tr key={value(row, 'id')}>
                                                            <td>
                                                                {
                                                                    workspace.branches.find(
                                                                        (item) => item.id === row.branch_id,
                                                                    )?.name
                                                                }
                                                            </td>
                                                            <td>
                                                                {records('variant_options').find(
                                                                    (item) => item.id === row.variant_id,
                                                                )?.sku ?? row.variant_id}
                                                            </td>
                                                            <td>{value(row, 'quantity')}</td>
                                                            <td>
                                                                {workspace.business.currency} {value(row, 'value')}
                                                            </td>
                                                            <td>{value(row, 'average_cost', '0')}</td>
                                                        </tr>
                                                    ))}
                                                </Table>
                                            </>
                                        ) : records('balances').length ? (
                                            <Table
                                                title="Stock balances"
                                                headers={[
                                                    'Product / Product code',
                                                    'Branch / location',
                                                    'Bucket',
                                                    'On hand',
                                                    'Reserved',
                                                    'Available',
                                                    'Tracking',
                                                ]}
                                            >
                                                {records('balances').map((row) => (
                                                    <tr key={value(row, 'id')}>
                                                        <td>
                                                            <strong>{value(row, 'name')}</strong>
                                                            <code className="inv-block">{value(row, 'sku')}</code>
                                                        </td>
                                                        <td>
                                                            {
                                                                workspace.branches.find(
                                                                    (item) => item.id === row.branch_id,
                                                                )?.name
                                                            }
                                                            <small className="inv-block">
                                                                {records('locations').find(
                                                                    (item) => item.id === row.location_id,
                                                                )?.name ??
                                                                    (row.transit_id !== '0'
                                                                        ? 'In transit'
                                                                        : row.location_id)}
                                                            </small>
                                                        </td>
                                                        <td>
                                                            <Status>{value(row, 'bucket')}</Status>
                                                        </td>
                                                        <td>{value(row, 'quantity')}</td>
                                                        <td>{value(row, 'reserved')}</td>
                                                        <td>
                                                            <strong>
                                                                {row.bucket === 'sellable'
                                                                    ? value(row, 'available')
                                                                    : '0'}
                                                            </strong>
                                                        </td>
                                                        <td>
                                                            {row.lot_id !== '0'
                                                                ? `Batch ${row.lot_id}`
                                                                : row.serial_id !== '0'
                                                                  ? `Serial ${row.serial_id}`
                                                                  : '—'}
                                                        </td>
                                                    </tr>
                                                ))}
                                            </Table>
                                        ) : (
                                            <Empty>
                                                No stock balances yet. Start with approved opening stock or receive a
                                                supplier delivery.
                                            </Empty>
                                        )}
                                    </section>
                                </>
                            )}
                            {['purchasing', 'transfers', 'stocktaking', 'adjustments'].includes(screen) && (
                                <>
                                    <div className="inv-toolbar">
                                        {(
                                            {
                                                purchasing: [
                                                    ['purchase_order', 'purchasing.create'],
                                                    ['supplier_return', 'supplier_returns.create'],
                                                ],
                                                transfers: [
                                                    ['transfer', 'transfers.request'],
                                                    ['transfer_loss', 'transfers.dispatch'],
                                                ],
                                                stocktaking: [['count', 'counts.create']],
                                                adjustments: [
                                                    ['opening', 'inventory.opening.create'],
                                                    ['adjustment', 'adjustments.create'],
                                                    ['reclassification', 'inventory.quarantine.manage'],
                                                ],
                                            }[screen] ?? []
                                        )
                                            .filter(([, key]) => permission(key))
                                            .map(([kind]) => (
                                                <button
                                                    key={kind}
                                                    type="button"
                                                    className="admin-button admin-action-positive"
                                                    onClick={() => stockDocument(kind)}
                                                >
                                                    <i className="pi pi-plus" aria-hidden="true" />
                                                    New {label(kind).toLowerCase()}
                                                </button>
                                            ))}
                                        {screen === 'purchasing' && can(workspace, 'suppliers.manage') && (
                                            <>
                                                <button
                                                    type="button"
                                                    className="admin-button is-secondary admin-action-positive"
                                                    onClick={() => create('supplier', 'Add supplier')}
                                                >
                                                    Add supplier
                                                </button>
                                                <button
                                                    type="button"
                                                    className="admin-button is-secondary"
                                                    onClick={() => create('mapping', 'Supplier product terms')}
                                                >
                                                    Supplier products
                                                </button>
                                            </>
                                        )}
                                    </div>
                                    {screen === 'stocktaking' && (
                                        <div className="inv-process-strip">
                                            <span>
                                                <b>1</b> Define scope & zones
                                            </span>
                                            <i className="pi pi-angle-right" aria-hidden="true" />
                                            <span>
                                                <b>2</b> Freeze & count
                                            </span>
                                            <i className="pi pi-angle-right" aria-hidden="true" />
                                            <span>
                                                <b>3</b> Review & recount
                                            </span>
                                            <i className="pi pi-angle-right" aria-hidden="true" />
                                            <span>
                                                <b>4</b> Approve & reconcile
                                            </span>
                                        </div>
                                    )}
                                    {screen === 'transfers' && (
                                        <div className="inv-notice">
                                            Request → independent approval → reserve → dispatch → receive. Partial
                                            shipments retain their source valuation in transit. Record a separately
                                            approved transit loss when goods are missing.
                                        </div>
                                    )}
                                    <section className="inv-panel">
                                        <div className="inv-section-heading">
                                            <div>
                                                <h2>
                                                    {screen === 'stocktaking'
                                                        ? 'Stocktakes & cycle counts'
                                                        : screen === 'adjustments'
                                                          ? 'Opening stock, corrections & quarantine'
                                                          : 'Operational documents'}
                                                </h2>
                                            </div>
                                        </div>
                                        {documentTable}
                                    </section>
                                    {screen === 'purchasing' && (
                                        <section className="inv-panel">
                                            <div className="inv-section-heading">
                                                <h2>Supplier directory</h2>
                                            </div>
                                            {records('suppliers').length ? (
                                                <Table
                                                    title="Supplier directory"
                                                    headers={['Supplier', 'Contact', 'Terms', 'Status', '']}
                                                >
                                                    {records('suppliers').map((row) => (
                                                        <tr key={value(row, 'id')}>
                                                            <td>
                                                                <strong>{value(row, 'name')}</strong>
                                                                <small className="inv-block">
                                                                    {value(row, 'code')}
                                                                </small>
                                                            </td>
                                                            <td>
                                                                {value(row, 'email')}
                                                                <small className="inv-block">
                                                                    {value(row, 'phone')}
                                                                </small>
                                                            </td>
                                                            <td>{value(row, 'terms_days')} days</td>
                                                            <td>
                                                                <Status>{value(row, 'status')}</Status>
                                                            </td>
                                                            <td>
                                                                {can(workspace, 'suppliers.manage') && (
                                                                    <button
                                                                        type="button"
                                                                        className="inv-link"
                                                                        onClick={() =>
                                                                            create(
                                                                                'supplier',
                                                                                'Edit supplier',
                                                                                undefined,
                                                                                row,
                                                                            )
                                                                        }
                                                                    >
                                                                        Edit
                                                                    </button>
                                                                )}
                                                            </td>
                                                        </tr>
                                                    ))}
                                                </Table>
                                            ) : (
                                                <Empty>No suppliers in this view.</Empty>
                                            )}
                                        </section>
                                    )}
                                </>
                            )}
                            {screen === 'tracking' && (
                                <>
                                    <section className="inv-panel">
                                        <div className="inv-section-heading">
                                            <div>
                                                <h2>Batches & expiry</h2>
                                            </div>
                                        </div>
                                        <Table
                                            title="Batches"
                                            headers={['Batch', 'Product option', 'Expiry', 'Status', 'Receipt line']}
                                        >
                                            {records('lots').map((row) => (
                                                <tr key={value(row, 'id')}>
                                                    <td>
                                                        <strong>{value(row, 'code')}</strong>
                                                        <code className="inv-reference">{value(row, 'id')}</code>
                                                    </td>
                                                    <td>
                                                        {records('variant_options').find(
                                                            (item) => item.id === row.variant_id,
                                                        )?.sku ?? row.variant_id}
                                                    </td>
                                                    <td>{value(row, 'expires_on') || 'No expiry'}</td>
                                                    <td>
                                                        <Status>{value(row, 'status')}</Status>
                                                    </td>
                                                    <td>
                                                        <code>{value(row, 'receipt_line_id')}</code>
                                                        <div className="inv-row-controls">
                                                            <button
                                                                type="button"
                                                                className="inv-link"
                                                                onClick={() => void showTrace('lots', value(row, 'id'))}
                                                            >
                                                                Trace movements
                                                            </button>
                                                            {can(workspace, 'inventory.quarantine.manage') &&
                                                                row.status !== 'recalled' && (
                                                                    <button
                                                                        type="button"
                                                                        className="inv-link"
                                                                        onClick={() =>
                                                                            create(
                                                                                'recall',
                                                                                'Recall lot across business',
                                                                                { lot_id: value(row, 'id') },
                                                                            )
                                                                        }
                                                                    >
                                                                        Recall lot
                                                                    </button>
                                                                )}
                                                        </div>
                                                    </td>
                                                </tr>
                                            ))}
                                        </Table>
                                    </section>
                                    <section className="inv-panel">
                                        <div className="inv-section-heading">
                                            <h2>Serial custody</h2>
                                        </div>
                                        <Table
                                            title="Serials"
                                            headers={[
                                                'Serial',
                                                'Product option',
                                                'Location / transit',
                                                'Bucket',
                                                'Status',
                                            ]}
                                        >
                                            {records('serials').map((row) => (
                                                <tr key={value(row, 'id')}>
                                                    <td>
                                                        {value(row, 'code')}
                                                        <code className="inv-reference">{value(row, 'id')}</code>
                                                    </td>
                                                    <td>
                                                        {records('variant_options').find(
                                                            (item) => item.id === row.variant_id,
                                                        )?.sku ?? row.variant_id}
                                                    </td>
                                                    <td>
                                                        {records('locations').find(
                                                            (item) => item.id === row.location_id,
                                                        )?.name ?? `Transit ${row.transit_id}`}
                                                    </td>
                                                    <td>{value(row, 'bucket')}</td>
                                                    <td>
                                                        <Status>{value(row, 'status')}</Status>
                                                    </td>
                                                </tr>
                                            ))}
                                        </Table>
                                    </section>
                                </>
                            )}
                            {screen !== 'overview' && (
                                <div className="inv-pagination">
                                    <button
                                        type="button"
                                        className="admin-button is-secondary"
                                        disabled={(filters.page ?? 1) <= 1}
                                        onClick={() => visit({ page: (filters.page ?? 1) - 1 })}
                                    >
                                        Previous
                                    </button>
                                    <span>Page {filters.page ?? 1}</span>
                                    <button
                                        type="button"
                                        className="admin-button is-secondary"
                                        disabled={!data.has_more}
                                        onClick={() => visit({ page: (filters.page ?? 1) + 1 })}
                                    >
                                        Next
                                    </button>
                                </div>
                            )}
                        </>
                    )}
                    {permission('barcode.print') && records('label_jobs').length > 0 && (
                        <section className="inv-panel">
                            <div className="inv-section-heading">
                                <div>
                                    <h2>Label jobs</h2>
                                </div>
                                {can(workspace, 'labels.templates.manage') && (
                                    <button
                                        type="button"
                                        className="inv-link admin-action-positive"
                                        onClick={() => create('template', 'New label template version')}
                                    >
                                        New template
                                    </button>
                                )}
                            </div>
                            <Table title="Label jobs" headers={['Job', 'Labels', 'Status', 'Controls']}>
                                {records('label_jobs').map((job) => (
                                    <tr key={value(job, 'id')}>
                                        <td>
                                            <code>{value(job, 'id')}</code>
                                            <small className="inv-block">{value(job, 'error')}</small>
                                        </td>
                                        <td>{value(job, 'quantity')}</td>
                                        <td>
                                            <Status>{value(job, 'status')}</Status>
                                        </td>
                                        <td>
                                            <div className="inv-row-controls">
                                                {job.status === 'ready' && (
                                                    <>
                                                        <a
                                                            href={`${base}/assets/label-jobs/${job.id}`}
                                                            target="_blank"
                                                            rel="noreferrer"
                                                            className="inv-link"
                                                        >
                                                            Open printable PDF
                                                        </a>
                                                        {!job.printed && (
                                                            <button
                                                                type="button"
                                                                className="inv-link"
                                                                onClick={() => void markLabels(job, 'printed')}
                                                            >
                                                                Mark printed
                                                            </button>
                                                        )}
                                                        <button
                                                            type="button"
                                                            className="inv-link"
                                                            onClick={() =>
                                                                void request(
                                                                    `${base}/catalogue/label-jobs`,
                                                                    {
                                                                        branch_id: value(job, 'branch_id'),
                                                                        template_id: value(job, 'template_id'),
                                                                        lines: [],
                                                                        reprint_of_id: value(job, 'id'),
                                                                    },
                                                                    'POST',
                                                                    randomUUID(),
                                                                )
                                                                    .then(reload)
                                                                    .catch((error: unknown) =>
                                                                        setNotice(
                                                                            error instanceof Error
                                                                                ? error.message
                                                                                : 'Reprint failed.',
                                                                        ),
                                                                    )
                                                            }
                                                        >
                                                            Reprint snapshot
                                                        </button>
                                                    </>
                                                )}
                                                {job.status === 'queued' && (
                                                    <button
                                                        type="button"
                                                        className="inv-link"
                                                        onClick={() => void markLabels(job, 'label-cancellations')}
                                                    >
                                                        Cancel job
                                                    </button>
                                                )}
                                            </div>
                                        </td>
                                    </tr>
                                ))}
                            </Table>
                        </section>
                    )}
                    {permission('devices.manage') && ['products', 'tracking'].includes(screen) && (
                        <section className="inv-panel">
                            <div className="inv-section-heading">
                                <div>
                                    <h2>Scanners & label settings</h2>
                                </div>
                                <div className="inv-inline">
                                    <button
                                        type="button"
                                        className="admin-button is-secondary admin-action-positive"
                                        onClick={() => create('scanner', 'Add scanner profile')}
                                    >
                                        Add scanner
                                    </button>
                                    {can(workspace, 'devices.manage') &&
                                        can(workspace, 'catalogue.identifiers.manage') && (
                                            <button
                                                type="button"
                                                className="admin-button is-secondary"
                                                onClick={() =>
                                                    create('parser', 'Configure weight barcode profile', {
                                                        enabled: 'false',
                                                    })
                                                }
                                            >
                                                Weight barcode profile
                                            </button>
                                        )}
                                    {can(workspace, 'labels.templates.manage') && (
                                        <button
                                            type="button"
                                            className="admin-button is-secondary"
                                            onClick={() => create('template', 'Add label template')}
                                        >
                                            Label template
                                        </button>
                                    )}
                                </div>
                            </div>
                            <p className="inv-muted">
                                Use USB / Bluetooth scanners in keyboard mode with an Enter or Tab suffix. Keep the scan
                                field focused. Manual entry and supported browser cameras are available. Hardware
                                certification is recorded after physical tests.
                            </p>
                            <Table
                                title="Scanner profiles"
                                headers={['Scanner', 'Mode', 'Terminator', 'Physical validation', '']}
                            >
                                {records('scanners').map((row) => (
                                    <tr key={value(row, 'id')}>
                                        <td>{value(row, 'name')}</td>
                                        <td>{value(row, 'mode')}</td>
                                        <td>{value(row, 'suffix')}</td>
                                        <td>{row.certified ? 'Recorded' : 'Not yet certified'}</td>
                                        <td>
                                            <button
                                                type="button"
                                                className="inv-link"
                                                onClick={() =>
                                                    create('scanner', 'Edit scanner profile', undefined, row)
                                                }
                                            >
                                                Edit
                                            </button>
                                        </td>
                                    </tr>
                                ))}
                            </Table>
                        </section>
                    )}
                    {trace && (
                        <Dialog
                            visible
                            modal
                            header="Tracking movement history"
                            style={{ width: 'min(900px,96vw)' }}
                            onHide={() => setTrace(null)}
                        >
                            <Table
                                title="Trace"
                                headers={['Business date', 'Branch', 'Document', 'Bucket', 'Quantity', 'Reason']}
                            >
                                {trace.map((row) => (
                                    <tr key={value(row, 'id')}>
                                        <td>{value(row, 'business_date')}</td>
                                        <td>{workspace.branches.find((item) => item.id === row.branch_id)?.name}</td>
                                        <td>
                                            <code>{value(row, 'document_id')}</code>
                                        </td>
                                        <td>{value(row, 'bucket')}</td>
                                        <td>{value(row, 'quantity')}</td>
                                        <td>{value(row, 'reason')}</td>
                                    </tr>
                                ))}
                            </Table>
                            <p className="inv-muted">Showing up to 500 movements within your authorized branches.</p>
                        </Dialog>
                    )}
                    {records('failed_jobs').length > 0 && (
                        <section className="inv-panel">
                            <div className="inv-section-heading">
                                <div>
                                    <h2>Inventory processing issues</h2>
                                </div>
                            </div>
                            <Table title="Failed inventory jobs" headers={['Task', 'Issue', '']}>
                                {records('failed_jobs').map((job) => (
                                    <tr key={value(job, 'id')}>
                                        <td>
                                            {value(job, 'event_type')}
                                            <code className="inv-reference">{value(job, 'aggregate_id')}</code>
                                        </td>
                                        <td>{value(job, 'last_error')}</td>
                                        <td>
                                            <button
                                                type="button"
                                                className="inv-link admin-action-positive"
                                                onClick={() =>
                                                    void request(`${base}/assets/job-retries/${job.id}`, {})
                                                        .then(() => {
                                                            setNotice(
                                                                'Retry queued. Check the source job after processing.',
                                                            );
                                                            reload();
                                                        })
                                                        .catch((error: unknown) =>
                                                            setNotice(
                                                                error instanceof Error
                                                                    ? error.message
                                                                    : 'Retry failed.',
                                                            ),
                                                        )
                                                }
                                            >
                                                Retry after fixing the issue
                                            </button>
                                        </td>
                                    </tr>
                                ))}
                            </Table>
                        </section>
                    )}
                    {editor && (
                        <Editor
                            key={`${editor.mode}-${editor.record?.id ?? 'new'}`}
                            editor={editor}
                            base={base}
                            workspace={workspace}
                            data={data}
                            branch={branch}
                            close={() => setEditor(null)}
                            saved={reload}
                        />
                    )}
                    {media && (
                        <Media
                            owner={media.owner}
                            variant={media.variant}
                            documentId={media.documentId}
                            base={base}
                            data={data}
                            close={() => setMedia(null)}
                            reload={reload}
                        />
                    )}
                </>
            )}
        </AdminLayout>
    );
}
