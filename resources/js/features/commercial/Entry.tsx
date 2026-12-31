import { useRef, useState } from 'react';
import { Dialog } from 'primereact/dialog';
import { Field, type FieldSpec } from '../inventory/Fields';
import { request } from '../inventory/api';
import { decimalMoney, minorMoney } from './money';
import { randomUUID } from '../inventory/uuid';
import Button, { type ButtonIntent } from '../../components/ui/Button';
import ConfirmationDialog from '../../components/ConfirmationDialog';

export type EntrySpec = {
    title: string;
    exponent?: number;
    endpoint: string | ((data: Record<string, string>) => string);
    method?: string;
    fields: FieldSpec[];
    formFields?: (data: Record<string, string>) => FieldSpec[];
    intent?: ButtonIntent | ((data: Record<string, string>) => ButtonIntent);
    submitLabel?: string;
    initial?: Record<string, string>;
    lineFields?: (line: Record<string, string>, data: Record<string, string>) => FieldSpec[];
    lineInitial?: Record<string, string>;
    lineKey?: string;
    body?: (data: Record<string, string>, lines: Record<string, string>[]) => unknown;
};
export default function Entry({ spec, close, saved }: { spec: EntrySpec; close: () => void; saved: () => void }) {
    const exponent = spec.exponent ?? 2;
    const display = (form: Record<string, string>) =>
        Object.fromEntries(
            Object.entries(form).map(([key, amount]) => [
                key,
                key.endsWith('_minor') ? decimalMoney(amount, exponent) : amount,
            ]),
        );
    const encode = (form: Record<string, string>) =>
        Object.fromEntries(
            Object.entries(form).map(([key, amount]) => [
                key,
                key.endsWith('_minor') ? minorMoney(amount || '0', exponent) : amount,
            ]),
        );
    const [data, setData] = useState(() => display(spec.initial ?? {}));
    const [lines, setLines] = useState<Record<string, string>[]>([display({ ...spec.lineInitial })]);
    const [busy, setBusy] = useState(false);
    const [error, setError] = useState('');
    const [confirming, setConfirming] = useState(false);
    const intent = typeof spec.intent === 'function' ? spec.intent(data) : (spec.intent ?? 'positive');
    const fields = spec.formFields?.(data) ?? spec.fields;
    const change = (key: string, next: string) => {
        setData((old) => ({
            ...old,
            [key]: next,
            ...(['customer_id', 'supplier_id'].includes(key) ? { invoice_id: '0' } : {}),
            ...(key === 'kind' ? { invoice_id: '0', approval_id: '0', source_location_id: '0' } : {}),
        }));
        if (['customer_id', 'supplier_id'].includes(key) && spec.lineKey === 'allocations')
            setLines([display({ ...spec.lineInitial })]);
    };
    const fieldGroup = (
        items: FieldSpec[],
        values: Record<string, string>,
        set: (key: string, next: string) => void,
    ) => (
        <>
            <div className="inv-form-grid">
                {items
                    .filter((field) => !field.optional)
                    .map((field) => (
                        <Field key={field.key} spec={field} data={values} set={set} />
                    ))}
            </div>
            {items.some((field) => field.optional) && (
                <details className="admin-more-options">
                    <summary>More options</summary>
                    <div className="inv-form-grid">
                        {items
                            .filter((field) => field.optional)
                            .map((field) => (
                                <Field key={field.key} spec={field} data={values} set={set} />
                            ))}
                    </div>
                </details>
            )}
        </>
    );
    const attempt = useRef({ payload: '', key: '' });
    const submit = async () => {
        if (busy) return;
        let body: unknown;
        let endpoint: string;
        try {
            const form = encode(data);
            endpoint = typeof spec.endpoint === 'function' ? spec.endpoint(form) : spec.endpoint;
            const encodedLines = lines.map(encode);
            body = spec.body
                ? spec.body(form, encodedLines)
                : { ...form, ...(spec.lineFields ? { [spec.lineKey ?? 'lines']: encodedLines } : {}) };
        } catch (problem) {
            setError(problem instanceof Error ? problem.message : 'Enter valid amounts.');
            return;
        }
        const payload = endpoint + JSON.stringify(body);
        if (attempt.current.payload !== payload) attempt.current = { payload, key: randomUUID() };
        setBusy(true);
        setError('');
        try {
            await request(endpoint, body, spec.method ?? 'POST', attempt.current.key);
            saved();
        } catch (problem) {
            setError(problem instanceof Error ? problem.message : 'Could not save.');
        } finally {
            setBusy(false);
        }
    };
    return (
        <>
            <Dialog
                visible
                header={spec.title}
                className="pos-admin inv-dialog commercial-dialog"
                modal
                blockScroll
                draggable={false}
                closable={!busy && !confirming}
                closeOnEscape={!busy && !confirming}
                dismissableMask={false}
                onHide={() => {
                    if (!busy && !confirming) close();
                }}
                style={{ width: 'min(900px, 95vw)' }}
            >
                <div className="inv-form" role="form" aria-label={spec.title}>
                    {fieldGroup(fields, data, change)}
                    {spec.lineFields && (
                        <section aria-label="Entry lines">
                            {lines.map((line, index) => (
                                <fieldset className="inv-line" key={index}>
                                    <legend>
                                        {spec.lineKey === 'allocations' ? 'Invoice' : 'Item'} {index + 1}
                                    </legend>
                                    {fieldGroup(spec.lineFields?.(line, data) ?? [], line, (key, next) =>
                                        setLines((old) =>
                                            old.map((item, position) =>
                                                position === index
                                                    ? {
                                                          ...item,
                                                          [key]: next,
                                                          ...(key === 'variant_id'
                                                              ? { conversion_id: '0', lot_id: '0', serial_id: '0' }
                                                              : {}),
                                                      }
                                                    : item,
                                            ),
                                        ),
                                    )}
                                    {lines.length > 1 && (
                                        <Button
                                            intent="destructive"
                                            className="commercial-remove-line"
                                            onClick={() =>
                                                setLines((old) => old.filter((_, position) => position !== index))
                                            }
                                            disabled={busy}
                                        >
                                            Remove {spec.lineKey === 'allocations' ? 'invoice' : 'item'} {index + 1}
                                        </Button>
                                    )}
                                </fieldset>
                            ))}
                            <Button
                                intent="positive"
                                icon="pi pi-plus"
                                disabled={busy}
                                onClick={() => setLines((old) => [...old, display({ ...spec.lineInitial })])}
                            >
                                Add {spec.lineKey === 'allocations' ? 'invoice' : 'item'}
                            </Button>
                        </section>
                    )}
                    {error && (
                        <p role="alert" className="inv-notice is-error">
                            {error}
                        </p>
                    )}
                    <div className="inv-dialog-actions">
                        <Button variant="secondary" intent="neutral" disabled={busy} onClick={close}>
                            Cancel
                        </Button>
                        <Button
                            intent={intent}
                            disabled={busy}
                            loading={busy}
                            onClick={() => (intent === 'destructive' ? setConfirming(true) : void submit())}
                        >
                            {busy ? 'Saving…' : (spec.submitLabel ?? 'Save')}
                        </Button>
                    </div>
                </div>
            </Dialog>
            <ConfirmationDialog
                visible={confirming}
                title={spec.title}
                confirmLabel={spec.submitLabel ?? spec.title}
                busy={busy}
                error={error}
                onCancel={() => setConfirming(false)}
                onConfirm={() => void submit()}
            >
                Review the details before you continue. This action changes existing records.
            </ConfirmationDialog>
        </>
    );
}
