import { randomUUID } from './uuid';
import { useRef, useState, type FormEvent } from 'react';
import { Dialog } from 'primereact/dialog';
import { can, type Workspace } from '../../types/workspace';
import { Field, Status, Table, type FieldSpec } from './Fields';
import {
    divide,
    multiply,
    InventoryError,
    label,
    request,
    rows,
    subtract,
    value,
    type Detail,
    type InventoryData,
    type Row,
} from './api';
import type { EditorState } from './Editor';
import Scanner from './Scanner';

type Action = {
    operation: string;
    title: string;
    fields?: FieldSpec[];
    initial?: Record<string, string>;
    assignment?: Row;
};
export default function Document({
    detail,
    data,
    workspace,
    base,
    close,
    reload,
    edit,
}: {
    detail: Detail;
    data: InventoryData;
    workspace: Workspace;
    base: string;
    close: () => void;
    reload: () => void;
    edit: (state: EditorState) => void;
}) {
    const doc = detail.document;
    const docId = value(doc, 'id');
    const branch = value(doc, 'branch_id');
    const kind = value(doc, 'kind');
    const state = value(doc, 'status');
    const [action, setAction] = useState<Action | null>(null);
    const [form, setForm] = useState<Record<string, string>>({});
    const [error, setError] = useState('');
    const [busy, setBusy] = useState(false);
    const [message, setMessage] = useState('');
    const [zeros, setZeros] = useState<string[]>([]);
    const retry = useRef<{ serialized: string; key: string } | null>(null);
    const path = `${base}/documents/${docId}`;
    const set = (key: string, next: string) => setForm((current) => ({ ...current, [key]: next }));
    const open = (next: Action) => {
        setAction(next);
        setForm({ reason: '', pass: '1', ...next.initial });
        setError('');
    };
    const permitted = (permission: string, scope = branch) => can(workspace, permission, scope);
    const creation = {
        opening: 'inventory.opening.create',
        purchase_order: 'purchasing.create',
        goods_receipt: 'receiving.post',
        supplier_return: 'supplier_returns.create',
        transfer: 'transfers.request',
        transfer_loss: 'transfers.dispatch',
        adjustment: 'adjustments.create',
        reclassification: 'inventory.quarantine.manage',
        count: 'counts.create',
    }[kind as 'opening'];
    const approved = value(detail.approval, 'status') === 'approved';
    const source = (target: string) => {
        const sourceLines = detail.lines.filter(
            (line) =>
                target !== 'goods_receipt' ||
                Number(
                    subtract(
                        value(line, 'quantity', '0'),
                        value(line, 'completed', '0'),
                        value(line, 'cancelled', '0'),
                    ),
                ) > 0,
        );
        edit({
            mode: 'document',
            title: target === 'goods_receipt' ? 'Receive supplier delivery' : 'Return to supplier',
            initial: {
                kind: target,
                branch_id: branch,
                location_id: value(doc, 'location_id') === '0' ? '' : value(doc, 'location_id'),
                parent_id: docId,
            },
            lines: sourceLines.map((line) => ({
                variant_id: value(line, 'variant_id'),
                conversion_id: value(line, 'conversion_id'),
                source_line_id: value(line, 'id'),
                lot_id: value(line, 'lot_id'),
                serial_id: value(line, 'serial_id'),
                quantity:
                    target === 'goods_receipt'
                        ? divide(
                              subtract(
                                  value(line, 'quantity', '0'),
                                  value(line, 'completed', '0'),
                                  value(line, 'cancelled', '0'),
                              ),
                              value(line, 'factor', '1'),
                          )
                        : '1',
                accepted:
                    target === 'goods_receipt'
                        ? divide(
                              subtract(
                                  value(line, 'quantity', '0'),
                                  value(line, 'completed', '0'),
                                  value(line, 'cancelled', '0'),
                              ),
                              value(line, 'factor', '1'),
                          )
                        : '0',
                quarantined: '0',
                rejected: '0',
                bucket: 'sellable',
            })),
        });
    };
    const submit = async (event: FormEvent) => {
        event.preventDefault();
        if (!action) return;
        setBusy(true);
        setError('');
        try {
            let target = `${path}/${action.operation}`;
            let payload: Record<string, unknown> = { revision: Number(doc.revision), reason: form.reason || '' };
            if (action.operation === 'decisions') {
                target = `${base.replace(/\/inventory$/, '')}/approvals/${value(detail.approval, 'id')}/decisions`;
                payload = { status: form.status, reason: form.reason };
            }
            if (action.operation === 'assignments')
                payload = {
                    zone: form.zone,
                    pass: Number(form.pass),
                    assignee_id: form.assignee_id,
                    revision: Number(form.revision || '0'),
                };
            if (action.operation === 'sessions' || action.operation === 'coverage')
                payload = {
                    assignment_id: value(action.assignment, 'id'),
                    device_id: '0',
                    revision: Number(action.assignment?.revision),
                };
            if (action.operation === 'dispatches')
                payload.lines = (detail.reservation_lines ?? [])
                    .filter((line) => Number(form[`quantity_${line.id}`]) > 0)
                    .map((line) => ({ reservation_line_id: value(line, 'id'), quantity: form[`quantity_${line.id}`] }));
            if (action.operation === 'receipts')
                payload.lines = (detail.allocations ?? [])
                    .filter(
                        (line) => Number(form[`accepted_${line.id}`]) > 0 || Number(form[`quarantined_${line.id}`]) > 0,
                    )
                    .map((line) => ({
                        allocation_id: value(line, 'id'),
                        accepted: form[`accepted_${line.id}`] || '0',
                        quarantined: form[`quarantined_${line.id}`] || '0',
                    }));
            if (
                (action.operation === 'dispatches' || action.operation === 'receipts') &&
                (payload.lines as unknown[]).length === 0
            )
                throw new Error('Enter a quantity on at least one line.');
            if (action.operation === 'reviews')
                payload = {
                    line_id: form.line_id,
                    zone: form.zone,
                    pass: Number(form.pass),
                    reason: form.reason,
                    unit_cost: form.unit_cost || '',
                };
            if (action.operation === 'count-submissions') payload.acknowledge_zero = zeros;
            if (action.operation === 'exceptions')
                payload = {
                    variant_id: form.variant_id,
                    lot_id: form.lot_id || '0',
                    serial_id: form.serial_id || '0',
                    bucket: form.bucket,
                    unit_cost: form.unit_cost || '0',
                    reason: form.reason,
                };
            const serialized = JSON.stringify({ target, payload });
            if (!retry.current || retry.current.serialized !== serialized)
                retry.current = { serialized, key: randomUUID() };
            await request(target, payload, 'POST', retry.current.key);
            retry.current = null;
            setMessage(`${action.title} completed.`);
            setAction(null);
            reload();
        } catch (caught) {
            setError(caught instanceof Error ? caught.message : 'Action failed. Retry with the same details.');
        } finally {
            setBusy(false);
        }
    };
    const button = (operation: string, title: string, fields?: FieldSpec[], initial?: Record<string, string>) => (
        <button
            key={operation}
            type="button"
            className={`admin-button admin-action-${['cancellations', 'returns', 'losses'].includes(operation) ? 'destructive' : 'positive'}`}
            onClick={() => open({ operation, title, fields, initial })}
        >
            {title}
        </button>
    );
    const reason: FieldSpec = { key: 'reason', label: 'Reason / review notes', type: 'textarea', required: true };
    const assignmentFields: FieldSpec[] = [
        { key: 'zone', label: 'Zone / shelf area', required: true },
        {
            key: 'pass',
            label: 'Count pass',
            options: [
                { value: '1', label: 'First count' },
                { value: '2', label: 'Independent recount' },
            ],
            required: true,
        },
        {
            key: 'assignee_id',
            label: 'Counter',
            options: rows(data, 'members').map((row) => ({ value: value(row, 'id'), label: value(row, 'name') })),
            required: true,
        },
    ];
    return (
        <section className="inv-document">
            <div className="inv-section-heading">
                <div>
                    <p className="inv-eyebrow">
                        {label(kind)} · revision {value(doc, 'revision')}
                    </p>
                    <h2>{value(doc, 'reference')}</h2>
                    <Status>{state}</Status>
                </div>
                <button type="button" className="admin-button is-secondary" onClick={close}>
                    <i className="pi pi-times" aria-hidden="true" />
                    Close
                </button>
            </div>
            {message && (
                <div role="status" className="inv-notice">
                    {message}
                </div>
            )}
            <p>{value(doc, 'reason')}</p>
            {value(doc, 'notes') && <p className="inv-muted">{value(doc, 'notes')}</p>}
            <div className="inv-document-meta">
                <span>
                    Reference ID <code>{docId}</code>
                </span>
                <span>Date {value(doc, 'document_date')}</span>
                <span>Business date {value(doc, 'business_date') || 'Set at posting'}</span>
                {detail.approval && (
                    <span>
                        Approval <Status>{value(detail.approval, 'status')}</Status>
                    </span>
                )}
            </div>
            <div className="inv-toolbar">
                {kind !== 'count' &&
                    ['draft', 'pending_approval'].includes(state) &&
                    permitted(creation, kind === 'transfer' ? value(doc, 'destination_branch_id') : branch) &&
                    (detail.cost_visible || ['transfer', 'reclassification'].includes(kind)) && (
                        <button
                            type="button"
                            className="admin-button is-secondary"
                            onClick={() =>
                                edit({
                                    mode: 'document',
                                    title: 'Revise draft document',
                                    record: doc,
                                    initial: { kind },
                                    lines: detail.lines.map((line) => ({
                                        ...Object.fromEntries(
                                            Object.entries(line).map(([key, next]) => [key, String(next ?? '')]),
                                        ),
                                        quantity: divide(value(line, 'quantity', '0'), value(line, 'factor', '1')),
                                        accepted: divide(value(line, 'accepted', '0'), value(line, 'factor', '1')),
                                        quarantined: divide(
                                            value(line, 'quarantined', '0'),
                                            value(line, 'factor', '1'),
                                        ),
                                        rejected: divide(value(line, 'rejected', '0'), value(line, 'factor', '1')),
                                        unit_cost: multiply(value(line, 'unit_cost', '0'), value(line, 'factor', '1')),
                                    })),
                                })
                            }
                        >
                            Revise draft
                        </button>
                    )}
                {['draft', 'submitted'].includes(state) &&
                    kind !== 'goods_receipt' &&
                    permitted(creation, kind === 'transfer' ? value(doc, 'destination_branch_id') : branch) &&
                    button('submissions', 'Request approval', [reason])}
                {state === 'pending_approval' &&
                    detail.approval &&
                    value(detail.approval, 'status') === 'pending' &&
                    value(detail.approval, 'requested_by') !== workspace.membership.id &&
                    permitted(value(detail.approval, 'operation')) &&
                    button('decisions', 'Review approval', [
                        {
                            key: 'status',
                            label: 'Decision',
                            required: true,
                            options: [
                                { value: 'approved', label: 'Approve' },
                                { value: 'rejected', label: 'Reject' },
                            ],
                        },
                        reason,
                    ])}
                {kind === 'purchase_order' &&
                    approved &&
                    state === 'pending_approval' &&
                    permitted('purchasing.issue') &&
                    button('issues', 'Issue purchase order', [reason])}
                {kind === 'purchase_order' && ['issued', 'partial'].includes(state) && permitted('receiving.post') && (
                    <button
                        type="button"
                        className="admin-button admin-action-positive"
                        onClick={() => source('goods_receipt')}
                    >
                        Receive delivery
                    </button>
                )}
                {kind === 'purchase_order' &&
                    ['issued', 'partial', 'received'].includes(state) &&
                    permitted('purchasing.issue') &&
                    button('closeouts', 'Close order remainder', [reason])}
                {kind === 'goods_receipt' && state === 'posted' && permitted('supplier_returns.create') && (
                    <button
                        type="button"
                        className="admin-button is-secondary admin-action-positive"
                        onClick={() => source('supplier_return')}
                    >
                        Create supplier return
                    </button>
                )}
                {((['opening', 'adjustment', 'reclassification', 'supplier_return'].includes(kind) &&
                    approved &&
                    state === 'pending_approval') ||
                    (kind === 'goods_receipt' && state === 'draft')) &&
                    permitted(
                        {
                            opening: 'inventory.opening.post',
                            adjustment: 'adjustments.post',
                            reclassification: 'inventory.quarantine.manage',
                            supplier_return: 'supplier_returns.dispatch',
                            goods_receipt: 'receiving.post',
                        }[kind as 'opening'],
                    ) &&
                    button('postings', kind === 'supplier_return' ? 'Dispatch return' : 'Post stock', [reason])}
                {kind === 'transfer' &&
                    approved &&
                    state === 'pending_approval' &&
                    permitted('transfers.allocate') &&
                    button('allocations', 'Reserve stock', [reason])}
                {kind === 'transfer' &&
                    ['allocated', 'partial', 'in_transit'].includes(state) &&
                    permitted('transfers.dispatch') &&
                    button(
                        'dispatches',
                        'Dispatch reserved stock',
                        (detail.reservation_lines ?? [])
                            .filter((line) => Number(line.remaining) > 0)
                            .map((line) => ({
                                key: `quantity_${line.id}`,
                                label: `Reservation ${line.id} · available ${line.remaining}`,
                                type: 'decimal',
                            })),
                        Object.fromEntries(
                            (detail.reservation_lines ?? []).map((line) => [`quantity_${line.id}`, '0']),
                        ),
                    )}
                {kind === 'transfer' &&
                    ['in_transit', 'partial'].includes(state) &&
                    permitted('transfers.receive', value(doc, 'destination_branch_id')) &&
                    button('receipts', 'Receive branch transfer', [
                        ...(detail.allocations ?? []).flatMap((line) => [
                            {
                                key: `accepted_${line.id}`,
                                label: `${line.id} · accepted (outstanding ${subtract(value(line, 'quantity', '0'), value(line, 'received', '0'), value(line, 'lost', '0'))})`,
                                type: 'decimal',
                            },
                            { key: `quarantined_${line.id}`, label: 'Quarantine', type: 'decimal' },
                        ]),
                        reason,
                    ])}
                {kind === 'transfer_loss' &&
                    approved &&
                    state === 'pending_approval' &&
                    permitted('transfers.resolve_loss') &&
                    button('loss-resolutions', 'Post approved transit loss', [reason])}
                {kind === 'count' &&
                    state === 'draft' &&
                    permitted('counts.assign') &&
                    button('assignments', 'Assign count zone', assignmentFields)}
                {kind === 'count' &&
                    state === 'draft' &&
                    permitted('counts.create') &&
                    button('freezes', 'Freeze location & start count', [reason])}
                {kind === 'count' &&
                    ['counting', 'recount_required'].includes(state) &&
                    permitted('counts.assign') &&
                    button('assignments', 'Assign / reassign zone', assignmentFields)}
                {kind === 'count' &&
                    ['counting', 'recount_required'].includes(state) &&
                    permitted('counts.review') &&
                    button('reviews', 'Review count line', [
                        {
                            key: 'line_id',
                            label: 'Stock line',
                            required: true,
                            options: detail.lines.map((line) => ({
                                value: value(line, 'id'),
                                label: `${line.sku} · ${line.lot_code || line.serial_code || line.bucket}`,
                            })),
                        },
                        { key: 'zone', label: 'Zone', required: true },
                        {
                            key: 'pass',
                            label: 'Accepted count pass',
                            options: [
                                { value: '1', label: 'First count' },
                                { value: '2', label: 'Independent recount' },
                            ],
                            required: true,
                        },
                        { key: 'unit_cost', label: 'Reviewed cost for newly found stock', type: 'decimal' },
                        reason,
                    ])}
                {kind === 'count' &&
                    ['counting', 'recount_required'].includes(state) &&
                    permitted('counts.review') &&
                    button('exceptions', 'Record found-stock exception', [
                        {
                            key: 'variant_id',
                            label: 'Product option',
                            required: true,
                            options: rows(data, 'variant_options').map((row) => ({
                                value: value(row, 'id'),
                                label: value(row, 'sku'),
                            })),
                        },
                        { key: 'lot_id', label: 'Existing lot ID' },
                        { key: 'serial_id', label: 'Existing serial ID' },
                        {
                            key: 'bucket',
                            label: 'Bucket',
                            required: true,
                            options: ['sellable', 'quarantine', 'damaged', 'expired', 'recalled'].map((bucket) => ({
                                value: bucket,
                                label: label(bucket),
                            })),
                        },
                        { key: 'unit_cost', label: 'Reviewed unit cost', required: true, type: 'decimal' },
                        reason,
                    ])}
                {kind === 'count' &&
                    ['counting', 'recount_required'].includes(state) &&
                    permitted('counts.review') &&
                    button('count-submissions', 'Submit completed count', [reason])}
                {kind === 'count' &&
                    approved &&
                    state === 'pending_approval' &&
                    permitted('counts.reconcile') &&
                    button('reconciliations', 'Reconcile & release freeze', [reason])}
                {['draft', 'pending_approval', 'allocated', 'counting', 'recount_required', 'submitted'].includes(
                    state,
                ) &&
                    (kind === 'count'
                        ? permitted('counts.cancel')
                        : permitted(creation, kind === 'transfer' ? value(doc, 'destination_branch_id') : branch)) &&
                    button('cancellations', 'Cancel document', [reason])}
            </div>
            {kind === 'count' && !detail.count_supervisor && (
                <div className="inv-notice">
                    Blind count: expected stock, costs and other counters’ observations are hidden. Uncounted lines do
                    not become zero automatically.
                </div>
            )}
            <Table
                title="Document lines"
                headers={[
                    'Product code / item',
                    'Tracking / bucket',
                    ...(detail.count_supervisor ? ['Quantity', 'Progress'] : []),
                    ...(detail.cost_visible ? ['Unit cost'] : []),
                    ...(kind === 'count' && detail.count_supervisor ? ['Expected', 'Counted'] : []),
                ]}
            >
                {detail.lines.map((line) => (
                    <tr key={value(line, 'id')}>
                        <td>
                            <strong>{value(line, 'sku')}</strong>
                            <small className="inv-block">{value(line, 'name')}</small>
                            <code className="inv-reference">Line {value(line, 'id')}</code>
                        </td>
                        <td>
                            {value(line, 'lot_code') || value(line, 'serial_code') || value(line, 'bucket')}
                            <small className="inv-block">{value(line, 'expires_on')}</small>
                        </td>
                        {detail.count_supervisor && (
                            <>
                                <td>{value(line, 'quantity')}</td>
                                <td>
                                    {value(line, 'completed')} completed
                                    <br />
                                    {value(line, 'rejected')} rejected
                                </td>
                            </>
                        )}
                        {detail.cost_visible && <td>{value(line, 'unit_cost')}</td>}
                        {kind === 'count' && detail.count_supervisor && (
                            <>
                                <td>{value(line, 'expected_quantity')}</td>
                                <td>{value(line, 'counted_quantity')}</td>
                            </>
                        )}
                    </tr>
                ))}
            </Table>
            {kind === 'count' && (
                <>
                    <h3>Coverage & count sessions</h3>
                    <Table title="Count coverage" headers={['Zone', 'Pass', 'Counter', 'Status', 'Actions']}>
                        {(detail.assignments ?? []).map((assignment) => (
                            <tr key={value(assignment, 'id')}>
                                <td>{value(assignment, 'zone')}</td>
                                <td>{value(assignment, 'pass')}</td>
                                <td>
                                    {rows(data, 'members').find((row) => row.id === assignment.assignee_id)?.name ??
                                        (assignment.assignee_id === workspace.membership.id
                                            ? 'You'
                                            : value(assignment, 'assignee_id'))}
                                </td>
                                <td>
                                    <Status>{value(assignment, 'status')}</Status>
                                </td>
                                <td>
                                    {assignment.assignee_id === workspace.membership.id &&
                                        assignment.status !== 'complete' &&
                                        ['counting', 'recount_required'].includes(state) && (
                                            <div className="inv-inline">
                                                <button
                                                    type="button"
                                                    className="inv-link"
                                                    onClick={() =>
                                                        open({
                                                            operation: 'sessions',
                                                            title: 'Open / resume count session',
                                                            assignment,
                                                        })
                                                    }
                                                >
                                                    Open session
                                                </button>
                                                <button
                                                    type="button"
                                                    className="inv-link admin-action-positive"
                                                    onClick={() =>
                                                        open({
                                                            operation: 'coverage',
                                                            title: 'Confirm zone completely counted',
                                                            assignment,
                                                            fields: [reason],
                                                        })
                                                    }
                                                >
                                                    Complete zone
                                                </button>
                                            </div>
                                        )}
                                </td>
                            </tr>
                        ))}
                    </Table>
                    {(detail.sessions ?? [])
                        .filter(
                            (session) => session.member_id === workspace.membership.id && session.status === 'active',
                        )
                        .map((session) => (
                            <CountEntry
                                key={`${session.id}-${session.last_sequence}`}
                                session={session}
                                detail={detail}
                                base={base}
                                branch={branch}
                                reload={reload}
                            />
                        ))}
                    {detail.decisions && detail.decisions.length > 0 && (
                        <>
                            <h3>Accepted review decisions</h3>
                            <Table
                                title="Count review decisions"
                                headers={['Line', 'Zone', 'Pass', 'Accepted quantity', 'Reason']}
                            >
                                {detail.decisions.map((decision) => (
                                    <tr key={value(decision, 'id')}>
                                        <td>{value(decision, 'document_line_id')}</td>
                                        <td>{value(decision, 'zone')}</td>
                                        <td>{value(decision, 'pass')}</td>
                                        <td>{value(decision, 'quantity')}</td>
                                        <td>{value(decision, 'reason')}</td>
                                    </tr>
                                ))}
                            </Table>
                        </>
                    )}
                </>
            )}
            {action && (
                <Dialog
                    visible
                    modal
                    className="pos-admin inv-dialog"
                    header={action.title}
                    style={{ width: 'min(680px, 96vw)' }}
                    onHide={() => {
                        if (!busy) setAction(null);
                    }}
                >
                    <form className="inv-form" onSubmit={(event) => void submit(event)}>
                        {error && (
                            <div role="alert" className="inv-notice is-error">
                                {error}
                            </div>
                        )}
                        <p className="inv-muted">
                            {value(doc, 'reference')} · revision {value(doc, 'revision')}. Stock actions are recorded in
                            the audit trail.
                        </p>
                        {action.operation === 'freezes' && (
                            <div className="inv-notice">
                                This pauses all stock movements for the entire location until this count is reconciled
                                or cancelled.
                            </div>
                        )}
                        <div className="inv-form-grid">
                            {action.fields?.map((field) => (
                                <Field key={field.key} spec={field} data={form} set={set} />
                            ))}
                        </div>
                        {action.operation === 'count-submissions' && (
                            <fieldset className="inv-line">
                                <legend>Explicit zero acknowledgements</legend>
                                <p>Select only lines confirmed absent after all assigned zones have been checked.</p>
                                {detail.lines.map((line) => (
                                    <label className="inv-check" key={value(line, 'id')}>
                                        <input
                                            type="checkbox"
                                            checked={zeros.includes(value(line, 'id'))}
                                            onChange={(event) =>
                                                setZeros((current) =>
                                                    event.target.checked
                                                        ? [...current, value(line, 'id')]
                                                        : current.filter((key) => key !== line.id),
                                                )
                                            }
                                        />
                                        {value(line, 'sku')} ·{' '}
                                        {value(line, 'lot_code') || value(line, 'serial_code') || value(line, 'bucket')}
                                    </label>
                                ))}
                            </fieldset>
                        )}
                        <div className="inv-dialog-actions">
                            <button
                                type="button"
                                className="admin-button is-secondary"
                                disabled={busy}
                                onClick={() => setAction(null)}
                            >
                                Back
                            </button>
                            <button
                                type="submit"
                                className={`admin-button admin-action-${['cancellations', 'returns', 'losses'].includes(action.operation) ? 'destructive' : 'positive'}`}
                                disabled={busy}
                            >
                                {busy ? 'Working…' : action.title}
                            </button>
                        </div>
                    </form>
                </Dialog>
            )}
        </section>
    );
}

function CountEntry({
    session,
    detail,
    base,
    branch,
    reload,
}: {
    session: Row;
    detail: Detail;
    base: string;
    branch: string;
    reload: () => void;
}) {
    const [lineId, setLineId] = useState('');
    const [quantity, setQuantity] = useState('1');
    const [mode, setMode] = useState('add');
    const [status, setStatus] = useState('Ready. Every accepted observation is saved to the server.');
    const [busy, setBusy] = useState(false);
    const pending = useRef<Record<string, unknown> | null>(null);
    const inputMethod = useRef('manual');
    const observe = async () => {
        const line = detail.lines.find((item) => value(item, 'id') === lineId);
        if (!line) {
            setStatus('Select a stock line first.');
            return;
        }
        setBusy(true);
        try {
            if (!pending.current)
                pending.current = {
                    client_event_id: randomUUID(),
                    count_generation: Number(detail.document.generation),
                    sequence: Number(session.last_sequence) + 1,
                    document_line_id: lineId,
                    conversion_id: value(line, 'conversion_id'),
                    quantity,
                    mode,
                    input_method: inputMethod.current,
                    raw_code: '',
                    reversal_of_id: '0',
                    session_id: value(session, 'id'),
                };
            const response = await request(`${base}/documents/${detail.document.id}/observations`, pending.current);
            pending.current = null;
            setStatus(
                `Saved · zone total ${String(response.zone_total)} · sequence ${String(response.last_acknowledged_sequence)}`,
            );
            reload();
        } catch (caught) {
            if (caught instanceof InventoryError) pending.current = null;
            setStatus(
                `${caught instanceof Error ? caught.message : 'Connection unavailable.'} ${pending.current ? 'Entry is paused; retry sends the same observation. Reload to discard an unacknowledged entry.' : 'Check your entry or reload the current session.'}`,
            );
        } finally {
            setBusy(false);
        }
    };
    const scanned = (result: Row) => {
        const matching = detail.lines.filter((line) => line.variant_id === result.variant_id);
        if (matching.length === 1) setLineId(value(matching[0], 'id'));
        else setStatus('Select the matching lot / serial line before counting.');
        setQuantity(multiply(value(result, 'quantity', '1'), value(result, 'factor', '1')));
        inputMethod.current = 'hid';
    };
    return (
        <div className="inv-count-entry">
            <h3>Your count session</h3>
            <code>
                Session {value(session, 'id')} · acknowledged sequence {value(session, 'last_sequence')}
            </code>
            <Scanner
                base={base}
                branch={branch}
                context="count"
                documentId={value(detail.document, 'id')}
                onScan={scanned}
            />
            <div className="inv-form-grid">
                <label className="inv-field">
                    <span>Stock line / tracking</span>
                    <select
                        value={lineId}
                        disabled={busy || !!pending.current}
                        onChange={(event) => setLineId(event.target.value)}
                    >
                        <option value="">Choose…</option>
                        {detail.lines.map((line) => (
                            <option key={value(line, 'id')} value={value(line, 'id')}>
                                {value(line, 'sku')} ·{' '}
                                {value(line, 'lot_code') || value(line, 'serial_code') || value(line, 'bucket')}
                            </option>
                        ))}
                    </select>
                </label>
                <label className="inv-field">
                    <span>Quantity</span>
                    <input
                        inputMode="decimal"
                        value={quantity}
                        disabled={busy || !!pending.current}
                        onChange={(event) => {
                            inputMethod.current = 'manual';
                            setQuantity(event.target.value);
                        }}
                    />
                </label>
                <label className="inv-field">
                    <span>Observation type</span>
                    <select
                        value={mode}
                        disabled={busy || !!pending.current}
                        onChange={(event) => setMode(event.target.value)}
                    >
                        <option value="add">Add counted quantity</option>
                        <option value="absolute">Set zone total</option>
                        <option value="correction">Signed correction</option>
                    </select>
                </label>
            </div>
            <button type="button" className="admin-button" disabled={busy || !lineId} onClick={() => void observe()}>
                {busy ? 'Saving…' : pending.current ? 'Retry observation' : 'Save observation'}
            </button>
            <p role="status" aria-live="polite">
                {status}
            </p>
        </div>
    );
}
