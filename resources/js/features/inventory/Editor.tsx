import { randomUUID } from './uuid';
import { useRef, useState, type FormEvent } from 'react';
import { Dialog } from 'primereact/dialog';
import { can, type Workspace } from '../../types/workspace';
import { Field, type FieldSpec, type Option } from './Fields';
import { id, label, request, rows, value, type InventoryData, type Row } from './api';
import Scanner from './Scanner';

export type EditorState = {
    mode: string;
    title: string;
    record?: Row;
    initial?: Record<string, string>;
    lines?: Record<string, string>[];
};
export default function Editor({
    editor,
    base,
    workspace,
    data,
    branch,
    close,
    saved,
}: {
    editor: EditorState;
    base: string;
    workspace: Workspace;
    data: InventoryData;
    branch: string;
    close: () => void;
    saved: () => void;
}) {
    const existing = editor.record;
    const [form, setForm] = useState<Record<string, string>>(() => ({
        name: '',
        status: 'active',
        revision: value(existing, 'revision', '1'),
        base_unit: 'each',
        tracking: 'none',
        abc_grade: 'C',
        terms_days: '0',
        quantity: '1',
        unit_cost: '0',
        moq: '0',
        order_multiple: '1',
        lead_time_days: '0',
        factor: '1',
        format: 'EAN13',
        minimum: '0',
        maximum: '0',
        safety_stock: '0',
        enabled: 'true',
        mode: 'hid',
        locale: 'en',
        suffix: 'Enter',
        width_mm: '50',
        height_mm: '30',
        margin_mm: '2',
        gap_mm: '2',
        dpi: '300',
        orientation: 'P',
        sheet: 'false',
        kind: 'opening',
        branch_id: branch === '0' ? (workspace.branches[0]?.id ?? '') : branch,
        location_id: '',
        parent_id: '0',
        blind: 'true',
        scope_mode: 'full',
        scope_abc: 'A',
        scope_category: '',
        threshold: '0',
        landed_cost: '0',
        pass: '1',
        ...Object.fromEntries(Object.entries(existing ?? {}).map(([key, next]) => [key, String(next ?? '')])),
        ...editor.initial,
    }));
    const [lines, setLines] = useState<Record<string, string>[]>(
        editor.lines ?? [
            {
                variant_id: '',
                conversion_id: '0',
                quantity: '1',
                unit_cost: '0',
                tax_rate: '0',
                accepted: '1',
                quarantined: '0',
                rejected: '0',
                bucket: 'sellable',
                target_bucket: 'quarantine',
            },
        ],
    );
    const [busy, setBusy] = useState(false);
    const [error, setError] = useState('');
    const retry = useRef<{ path: string; body: string; key: string } | null>(null);
    const set = (key: string, next: string) =>
        setForm((current) => {
            if (editor.mode === 'conversion' && key === 'conversion_id') {
                const pack = rows(data, 'conversion_options').find((row) => value(row, 'id') === next);
                return {
                    ...current,
                    conversion_id: next,
                    code: value(pack, 'code'),
                    factor: value(pack, 'factor', '1'),
                };
            }
            return { ...current, [key]: next };
        });
    const options = (key: string, text = 'name'): Option[] =>
        rows(data, key).map((row) => ({ value: value(row, 'id'), label: value(row, text) }));
    const variants = rows(data, 'variant_options');
    const conversions = rows(data, 'conversion_options');
    const variantOptions = variants.map((row) => ({
        value: value(row, 'id'),
        label: `${value(row, 'sku')} · ${value(row, 'name')}`,
    }));
    const branchOptions = workspace.branches.map((row) => ({ value: row.id, label: row.name }));
    const select = (key: string, title: string, choices: Option[], required = true): FieldSpec => ({
        key,
        label: title,
        options: choices,
        required,
    });
    const text = (key: string, title: string, required = false, type = 'text'): FieldSpec => ({
        key,
        label: title,
        required,
        type,
    });
    const states = [
        { value: 'active', label: 'Active' },
        { value: 'archived', label: 'Archived' },
    ];
    const variantFields: FieldSpec[] = [
        text('name', 'Product option name', true),
        text('sku', 'Product code'),
        select(
            'base_unit',
            'Base unit',
            ['each', 'kg', 'g', 'l', 'ml', 'm'].map((unit) => ({ value: unit, label: unit })),
        ),
        select(
            'tracking',
            'Tracking',
            ['none', 'lot', 'serial'].map((type) => ({ value: type, label: label(type) })),
        ),
        select(
            'abc_grade',
            'ABC counting group',
            ['A', 'B', 'C'].map((grade) => ({ value: grade, label: grade })),
        ),
        text('attributes', 'Attributes / specification'),
        select('status', 'Status', states),
    ];
    const schemas: Record<string, FieldSpec[]> = {
        product: [
            text('name', 'Product name', true),
            text('description', 'Description', false, 'textarea'),
            select('category_id', 'Category', options('categories'), false),
            select('brand_id', 'Brand', options('brands'), false),
            select('status', 'Status', states),
            ...(!existing
                ? [
                      text('sku', 'First product option Product code'),
                      select(
                          'base_unit',
                          'Base unit',
                          ['each', 'kg', 'g', 'l', 'ml', 'm'].map((unit) => ({ value: unit, label: unit })),
                      ),
                      select(
                          'tracking',
                          'Tracking',
                          ['none', 'lot', 'serial'].map((type) => ({ value: type, label: label(type) })),
                      ),
                  ]
                : []),
        ],
        variant: existing
            ? variantFields.filter((field) => !['base_unit', 'tracking'].includes(field.key))
            : variantFields,
        category: [
            text('name', 'Category name', true),
            text('code', 'Category code', true),
            select('status', 'Status', states),
        ],
        brand: [text('name', 'Brand name', true), text('code', 'Brand code', true), select('status', 'Status', states)],
        supplier: [
            text('name', 'Supplier name', true),
            text('code', 'Supplier code', true),
            text('email', 'Email', false, 'email'),
            text('phone', 'Phone'),
            text('address', 'Address', false, 'textarea'),
            text('terms_days', 'Payment terms (days)', true, 'number'),
            select('status', 'Status', states),
        ],
        mapping: [
            select('supplier_id', 'Supplier', options('supplier_options')),
            select('variant_id', 'Product option', variantOptions),
            select(
                'conversion_id',
                'Purchase unit',
                conversions
                    .filter((row) => value(row, 'variant_id') === form.variant_id)
                    .map((row) => ({
                        value: value(row, 'id'),
                        label: `${value(row, 'code')} · ${value(row, 'factor')} base units`,
                    })),
            ),
            text('supplier_sku', 'Supplier product code'),
            text('unit_cost', 'Cost per purchase unit', true, 'decimal'),
            text('moq', 'Minimum order (purchase units)', true, 'decimal'),
            text('order_multiple', 'Order multiple (purchase units)', true, 'decimal'),
            text('lead_time_days', 'Lead time (days)', true, 'number'),
        ],
        barcode: [
            text('value', 'Barcode value', true),
            select(
                'format',
                'Symbology',
                ['EAN8', 'EAN13', 'UPCA', 'CODE128'].map((type) => ({ value: type, label: type })),
            ),
            select(
                'conversion_id',
                'Unit / pack',
                conversions
                    .filter((row) => value(row, 'variant_id') === form.variant_id)
                    .map((row) => ({ value: value(row, 'id'), label: value(row, 'code') })),
            ),
            select('status', 'Status', [
                { value: 'active', label: 'Active' },
                { value: 'inactive', label: 'Inactive' },
            ]),
        ],
        conversion: [
            ...(conversions.some((row) => value(row, 'variant_id') === form.variant_id && Number(row.factor) !== 1)
                ? [
                      select(
                          'conversion_id',
                          'Existing pack to revise (optional)',
                          conversions
                              .filter((row) => value(row, 'variant_id') === form.variant_id && Number(row.factor) !== 1)
                              .map((row) => ({
                                  value: value(row, 'id'),
                                  label: `${value(row, 'code')} × ${value(row, 'factor')}`,
                              })),
                          false,
                      ),
                  ]
                : []),
            text('code', 'Pack code'),
            text('factor', 'Base units in this pack', true, 'decimal'),
        ],
        assortment: [
            select('branch_id', 'Branch', branchOptions),
            select('variant_id', 'Product option', variantOptions),
            select('enabled', 'Available for ordering', [
                { value: 'true', label: 'Enabled' },
                { value: 'false', label: 'Disabled' },
            ]),
            text('minimum', 'Minimum stock', true, 'decimal'),
            text('maximum', 'Maximum stock', true, 'decimal'),
            text('safety_stock', 'Safety stock', true, 'decimal'),
            select('supplier_id', 'Preferred supplier', options('supplier_options'), false),
            text('lead_time_days', 'Lead time (days)', true, 'number'),
        ],
        scanner: [
            text('name', 'Scanner name', true),
            select('branch_id', 'Branch', [{ value: '0', label: 'All branches' }, ...branchOptions]),
            select(
                'mode',
                'Input method',
                ['hid', 'camera', 'manual'].map((type) => ({
                    value: type,
                    label: type === 'hid' ? 'USB / Bluetooth keyboard scanner' : label(type),
                })),
            ),
            text('locale', 'Keyboard locale', true),
            text('prefix', 'Scanner prefix'),
            select('suffix', 'Terminator', [
                { value: 'Enter', label: 'Enter' },
                { value: 'Tab', label: 'Tab' },
            ]),
            select('parser_id', 'Weight parser', options('parsers'), false),
            select('label_template_id', 'Preferred label template', options('label_templates'), false),
        ],
        template: [
            text('name', 'Template name', true),
            text('width_mm', 'Label width (mm)', true, 'decimal'),
            text('height_mm', 'Label height (mm)', true, 'decimal'),
            text('margin_mm', 'Margin / quiet space (mm)', true, 'decimal'),
            text('gap_mm', 'Gap between labels (mm)', true, 'decimal'),
            select(
                'dpi',
                'Printer resolution',
                ['203', '300', '600'].map((dpi) => ({ value: dpi, label: `${dpi} DPI` })),
            ),
            select('sheet', 'Paper', [
                { value: 'false', label: 'Individual thermal labels' },
                { value: 'true', label: 'A4 sheet' },
            ]),
            select('orientation', 'Orientation', [
                { value: 'P', label: 'Portrait' },
                { value: 'L', label: 'Landscape' },
            ]),
        ],
        parser: [
            text('name', 'Weight label profile name', true),
            text('prefix', 'Barcode prefix', true),
            text('variant_start', 'Product code start position (from 0)', true, 'number'),
            text('variant_length', 'Product code length', true, 'number'),
            text('quantity_start', 'Quantity start position (from 0)', true, 'number'),
            text('quantity_length', 'Quantity length', true, 'number'),
            text('decimal_places', 'Quantity decimal places', true, 'number'),
            text(
                'fixture_lines',
                'Expected scans: one raw barcode | Product code | quantity per line',
                true,
                'textarea',
            ),
            select('enabled', 'Parser status', [
                { value: 'false', label: 'Disabled' },
                { value: 'true', label: 'Enable after fixture validation' },
            ]),
        ],
        importrow: [
            text('name', 'Product name', true),
            text('variant', 'Product option name'),
            text('sku', 'Product code', true),
            select(
                'base_unit',
                'Base unit',
                ['each', 'kg', 'g', 'l', 'ml', 'm'].map((unit) => ({ value: unit, label: unit })),
            ),
            select(
                'tracking',
                'Tracking',
                ['none', 'lot', 'serial'].map((type) => ({ value: type, label: type })),
            ),
            text('barcode', 'Barcode'),
            select(
                'format',
                'Barcode format',
                ['CODE128', 'EAN8', 'EAN13', 'UPCA'].map((type) => ({ value: type, label: type })),
            ),
        ],
        recall: [text('reason', 'Reason for business-wide lot recall', true, 'textarea')],
        labels: [
            select('branch_id', 'Printing branch', branchOptions),
            select('template_id', 'Label template', options('label_templates')),
            select(
                'barcode_id',
                'Barcode',
                rows(data, 'barcodes')
                    .filter((row) => value(row, 'status') === 'active')
                    .map((row) => ({ value: value(row, 'id'), label: value(row, 'value') })),
            ),
            text('quantity', 'Number of labels (maximum 5,000)', true, 'number'),
        ],
    };
    const documentFields: FieldSpec[] = [
        select(
            'kind',
            'Document type',
            (editor.initial?.kind
                ? [editor.initial.kind]
                : [
                      'opening',
                      'purchase_order',
                      'goods_receipt',
                      'supplier_return',
                      'transfer',
                      'transfer_loss',
                      'adjustment',
                      'reclassification',
                      'count',
                  ]
            )
                .filter((kind) =>
                    can(
                        workspace,
                        {
                            opening: 'inventory.opening.create',
                            purchase_order: 'purchasing.create',
                            goods_receipt: 'receiving.post',
                            supplier_return: 'supplier_returns.create',
                            transfer: 'transfers.request',
                            transfer_loss: 'transfers.dispatch',
                            adjustment: 'adjustments.create',
                            reclassification: 'inventory.quarantine.manage',
                            count: 'counts.create',
                        }[kind] ?? '',
                        kind === 'transfer' ? form.destination_branch_id : form.branch_id,
                    ),
                )
                .map((kind) => ({ value: kind, label: label(kind) })),
        ),
        select('branch_id', 'Source / owning branch', branchOptions),
        ...(form.kind !== 'purchase_order' && form.kind !== 'transfer_loss'
            ? [
                  select(
                      'location_id',
                      'Stock location',
                      rows(data, 'locations')
                          .filter((row) => value(row, 'branch_id') === form.branch_id)
                          .map((row) => ({ value: value(row, 'id'), label: value(row, 'name') })),
                  ),
              ]
            : []),
        ...(form.kind === 'transfer'
            ? [
                  select('destination_branch_id', 'Destination branch', branchOptions),
                  select(
                      'destination_location_id',
                      'Destination location',
                      rows(data, 'locations')
                          .filter((row) => value(row, 'branch_id') === form.destination_branch_id)
                          .map((row) => ({ value: value(row, 'id'), label: value(row, 'name') })),
                  ),
              ]
            : []),
        ...(form.kind === 'purchase_order' ? [select('supplier_id', 'Supplier', options('supplier_options'))] : []),
        ...(['goods_receipt', 'supplier_return', 'transfer_loss'].includes(form.kind)
            ? [text('parent_id', 'Source document reference ID', true)]
            : []),
        text('document_date', 'Document date', false, 'date'),
        ...(form.kind === 'purchase_order' ? [text('expected_on', 'Expected delivery', false, 'date')] : []),
        text('reason', 'Reason', true, 'textarea'),
        text('notes', 'Notes', false, 'textarea'),
        ...(form.kind === 'goods_receipt'
            ? [text('landed_cost', 'Delivery / landed cost total', true, 'decimal')]
            : []),
    ];
    if (form.kind === 'count')
        documentFields.push(
            select(
                'scope_mode',
                'Count scope',
                ['full', 'category', 'abc'].map((mode) => ({ value: mode, label: label(mode) })),
            ),
            ...(form.scope_mode === 'category'
                ? [select('scope_category', 'Count category', options('categories'))]
                : []),
            ...(form.scope_mode === 'abc'
                ? [
                      select(
                          'scope_abc',
                          'ABC group',
                          ['A', 'B', 'C'].map((grade) => ({ value: grade, label: grade })),
                      ),
                  ]
                : []),
            text('threshold', 'Variance % requiring independent recount', true, 'decimal'),
        );
    const submit = async (event: FormEvent) => {
        event.preventDefault();
        setBusy(true);
        setError('');
        try {
            let path = '';
            let method = existing ? 'PUT' : 'POST';
            let payload: Record<string, unknown> = { ...form };
            for (const key of Object.keys(payload)) if (key.endsWith('_id')) payload[key] = id(String(payload[key]));
            if (editor.mode === 'document') {
                path = existing ? `/documents/${value(existing, 'id')}` : '/documents';
                method = existing ? 'PUT' : 'POST';
                payload = {
                    ...payload,
                    revision: Number(form.revision),
                    blind: true,
                    scope: JSON.stringify({
                        mode: form.scope_mode,
                        category_id: id(form.scope_category),
                        abc: form.scope_abc,
                        recount_threshold_percent: form.threshold || '0',
                    }),
                    lines:
                        form.kind === 'count'
                            ? []
                            : lines.map((line) => {
                                  const next: Record<string, string> = { ...line };
                                  for (const key of [
                                      'variant_id',
                                      'conversion_id',
                                      'source_line_id',
                                      'location_id',
                                      'destination_location_id',
                                      'lot_id',
                                      'serial_id',
                                  ])
                                      next[key] = id(next[key]);
                                  return next;
                              }),
                };
            } else if (editor.mode === 'importrow') {
                path = `/assets/import-corrections/${value(existing, 'id')}`;
                method = 'POST';
            } else if (editor.mode === 'recall') {
                path = `/assets/lot-recalls/${form.lot_id}`;
                method = 'POST';
            } else if (editor.mode === 'barcode' || editor.mode === 'conversion') {
                path = `/assets/${editor.mode === 'barcode' ? 'barcodes' : 'conversions'}/${form.variant_id}`;
                method = 'POST';
            } else {
                const resource = {
                    product: 'products',
                    variant: 'variants',
                    category: 'categories',
                    brand: 'brands',
                    supplier: 'suppliers',
                    mapping: 'supplier-products',
                    assortment: 'assortments',
                    scanner: 'scanners',
                    template: 'label-templates',
                    labels: 'label-jobs',
                    parser: 'parsers',
                }[editor.mode as 'product'];
                path = `/catalogue/${resource}${existing ? `/${value(existing, 'id')}` : ''}`;
                if (editor.mode === 'product')
                    payload = {
                        ...payload,
                        revision: Number(form.revision),
                        variants: [
                            { name: 'Default', sku: form.sku, base_unit: form.base_unit, tracking: form.tracking },
                        ],
                    };
                if (editor.mode === 'variant' || editor.mode === 'supplier') payload.revision = Number(form.revision);
                if (editor.mode === 'supplier') payload.terms_days = Number(form.terms_days);
                if (editor.mode === 'mapping' || editor.mode === 'assortment')
                    payload.lead_time_days = Number(form.lead_time_days);
                if (editor.mode === 'assortment') payload.enabled = form.enabled === 'true';
                if (editor.mode === 'scanner')
                    payload = {
                        ...payload,
                        revision: Number(form.revision),
                        formats: ['EAN8', 'EAN13', 'UPCA', 'CODE128'],
                    };
                if (editor.mode === 'template')
                    payload = { ...payload, dpi: Number(form.dpi), sheet: form.sheet === 'true' };
                if (editor.mode === 'parser') {
                    payload = {
                        ...payload,
                        revision: Number(form.revision),
                        enabled: form.enabled === 'true',
                        fixtures: form.fixture_lines
                            .split('\n')
                            .filter(Boolean)
                            .map((line) => {
                                const [raw, sku, quantity] = line.split('|').map((cell) => cell.trim());
                                return { raw, sku, quantity };
                            }),
                    };
                    for (const key of [
                        'variant_start',
                        'variant_length',
                        'quantity_start',
                        'quantity_length',
                        'decimal_places',
                    ])
                        payload[key] = Number(form[key]);
                }
                if (editor.mode === 'labels')
                    payload = {
                        branch_id: form.branch_id,
                        template_id: form.template_id,
                        lines: [{ barcode_id: form.barcode_id, quantity: Number(form.quantity), lot_id: '0' }],
                        reprint_of_id: '0',
                    };
            }
            const serialized = JSON.stringify(payload);
            if (!retry.current || retry.current.path !== path || retry.current.body !== serialized)
                retry.current = { path, body: serialized, key: randomUUID() };
            await request(`${base}${path}`, payload, method, retry.current.key);
            retry.current = null;
            saved();
            close();
        } catch (caught) {
            setError(caught instanceof Error ? caught.message : 'Save failed. Check your connection and retry.');
        } finally {
            setBusy(false);
        }
    };
    const changeLine = (index: number, key: string, next: string) =>
        setLines((current) =>
            current.map((line, position) =>
                position === index
                    ? { ...line, [key]: next, ...(key === 'variant_id' ? { conversion_id: '0' } : {}) }
                    : line,
            ),
        );
    return (
        <Dialog
            header={editor.title}
            visible
            modal
            draggable={false}
            className="inv-dialog"
            style={{ width: editor.mode === 'document' ? 'min(1100px, 96vw)' : 'min(720px, 96vw)' }}
            onHide={() => {
                if (!busy) close();
            }}
        >
            <form onSubmit={(event) => void submit(event)} className="inv-form">
                {error && (
                    <div className="inv-notice is-error" role="alert">
                        {error}
                    </div>
                )}
                <div className="inv-form-grid">
                    {(editor.mode === 'document' ? documentFields : (schemas[editor.mode] ?? []))
                        .filter((spec) => editor.mode === 'importrow' || !['code', 'sku'].includes(spec.key))
                        .map((spec) => (
                            <Field key={spec.key} spec={spec} data={form} set={set} />
                        ))}
                </div>
                {editor.mode === 'document' && form.kind !== 'count' && (
                    <>
                        <Scanner
                            base={base}
                            branch={form.branch_id}
                            onScan={(scan) =>
                                setLines((current) => [
                                    ...current,
                                    {
                                        variant_id: value(scan, 'variant_id'),
                                        conversion_id: value(scan, 'conversion_id'),
                                        quantity: value(scan, 'quantity', '1'),
                                        accepted: value(scan, 'quantity', '1'),
                                        unit_cost: '0',
                                        quarantined: '0',
                                        rejected: '0',
                                        bucket: 'sellable',
                                        lot_code: value(scan, 'lot'),
                                        serial_code: value(scan, 'serial'),
                                        expires_on: value(scan, 'expires_on'),
                                    },
                                ])
                            }
                        />
                        <p className="inv-muted">
                            Quantities and costs use the selected pack. Use one line per lot or serial. Scanning adds a
                            line for review.
                        </p>
                        {lines.map((line, index) => (
                            <fieldset key={index} className="inv-line">
                                <legend>Line {index + 1}</legend>
                                <div className="inv-form-grid">
                                    <Field
                                        spec={select('variant_id', 'Product option', variantOptions)}
                                        data={line}
                                        set={(key, next) => changeLine(index, key, next)}
                                    />
                                    <Field
                                        spec={select('conversion_id', 'Unit / pack', [
                                            { value: '0', label: 'Base unit' },
                                            ...conversions
                                                .filter((row) => value(row, 'variant_id') === line.variant_id)
                                                .map((row) => ({
                                                    value: value(row, 'id'),
                                                    label: `${value(row, 'code')} × ${value(row, 'factor')}`,
                                                })),
                                        ])}
                                        data={line}
                                        set={(key, next) => changeLine(index, key, next)}
                                    />
                                    {[
                                        text(
                                            'quantity',
                                            form.kind === 'adjustment'
                                                ? 'Signed adjustment quantity'
                                                : 'Physical quantity',
                                            true,
                                            'decimal',
                                        ),
                                        ...(['opening', 'purchase_order', 'adjustment'].includes(form.kind)
                                            ? [text('unit_cost', 'Cost per selected unit', true, 'decimal')]
                                            : []),
                                        ...(form.kind === 'purchase_order'
                                            ? [text('tax_rate', 'Tax %', true, 'decimal')]
                                            : []),
                                        ...(['goods_receipt', 'supplier_return', 'transfer_loss'].includes(form.kind)
                                            ? [
                                                  text(
                                                      'source_line_id',
                                                      form.kind === 'transfer_loss'
                                                          ? 'Transit allocation ID'
                                                          : 'Source line ID',
                                                      true,
                                                  ),
                                              ]
                                            : []),
                                        ...(form.kind === 'goods_receipt'
                                            ? [
                                                  text('accepted', 'Accepted', true, 'decimal'),
                                                  text('quarantined', 'Quarantined', true, 'decimal'),
                                                  text('rejected', 'Rejected (not owned)', true, 'decimal'),
                                              ]
                                            : []),
                                        text('lot_code', 'Batch code (lot-tracked items)'),
                                        text('serial_code', 'Serial number (serial-tracked items)'),
                                        text('expires_on', 'Expiry date', false, 'date'),
                                        ...(['adjustment', 'reclassification', 'supplier_return'].includes(form.kind)
                                            ? [
                                                  text('lot_id', 'Existing lot ID'),
                                                  text('serial_id', 'Existing serial ID'),
                                                  select(
                                                      'bucket',
                                                      'Source bucket',
                                                      ['sellable', 'quarantine', 'damaged', 'expired', 'recalled'].map(
                                                          (bucket) => ({ value: bucket, label: label(bucket) }),
                                                      ),
                                                  ),
                                              ]
                                            : []),
                                        ...(form.kind === 'reclassification'
                                            ? [
                                                  select(
                                                      'target_bucket',
                                                      'Target bucket',
                                                      ['sellable', 'quarantine', 'damaged', 'expired', 'recalled'].map(
                                                          (bucket) => ({ value: bucket, label: label(bucket) }),
                                                      ),
                                                  ),
                                              ]
                                            : []),
                                    ].map((spec) => (
                                        <Field
                                            key={spec.key}
                                            spec={spec}
                                            data={line}
                                            set={(key, next) => changeLine(index, key, next)}
                                        />
                                    ))}
                                </div>
                                <button
                                    type="button"
                                    className="inv-link admin-action-destructive"
                                    disabled={lines.length === 1}
                                    onClick={() =>
                                        setLines((current) => current.filter((_, position) => position !== index))
                                    }
                                >
                                    Remove line
                                </button>
                            </fieldset>
                        ))}
                        <button
                            type="button"
                            className="admin-button is-secondary admin-action-positive"
                            onClick={() =>
                                setLines((current) => [
                                    ...current,
                                    {
                                        variant_id: '',
                                        conversion_id: '0',
                                        quantity: '1',
                                        unit_cost: '0',
                                        accepted: '1',
                                        quarantined: '0',
                                        rejected: '0',
                                        bucket: 'sellable',
                                    },
                                ])
                            }
                        >
                            Add line
                        </button>
                    </>
                )}
                {editor.mode === 'document' && form.kind === 'count' && (
                    <div className="inv-notice">
                        Assign counting zones before freezing the location. All stock movements pause until
                        reconciliation or supervised cancellation. Expected stock stays hidden from counters.
                    </div>
                )}
                {editor.mode === 'labels' && (
                    <p className="inv-muted">
                        A PDF job is prepared after layout validation. Print at 100% / actual size, with browser headers
                        and margins disabled. Validate the first printed barcode with your scanner.
                    </p>
                )}
                <div className="inv-dialog-actions">
                    <button type="button" className="admin-button is-secondary" disabled={busy} onClick={close}>
                        Cancel
                    </button>
                    <button type="submit" className="admin-button" disabled={busy}>
                        {busy ? 'Saving…' : editor.mode === 'document' ? 'Save draft' : 'Save'}
                    </button>
                </div>
            </form>
        </Dialog>
    );
}
