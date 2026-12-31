import { useRef, useState } from 'react';
import { Dialog } from 'primereact/dialog';
import { Field, type FieldSpec } from '../inventory/Fields';
import { request } from '../inventory/api';
import { decimalMoney, minorMoney } from './money';
import { randomUUID } from '../inventory/uuid';

export type EntrySpec = {
    title: string;
    exponent?: number;
    endpoint: string | ((data: Record<string, string>) => string);
    method?: string;
    fields: FieldSpec[];
    initial?: Record<string, string>;
    lineFields?: (line: Record<string, string>) => FieldSpec[];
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
        <Dialog
            visible
            header={spec.title}
            onHide={() => {
                if (!busy) close();
            }}
            style={{ width: 'min(900px, 95vw)' }}
        >
            <div className="inv-form-grid">
                {spec.fields.map((field) => (
                    <Field
                        key={field.key}
                        spec={field}
                        data={data}
                        set={(key, value) => setData((old) => ({ ...old, [key]: value }))}
                    />
                ))}
            </div>
            {spec.lineFields && (
                <section aria-label="Entry lines">
                    {lines.map((line, index) => (
                        <div className="inv-form-grid" key={index}>
                            {spec.lineFields?.(line).map((field) => (
                                <Field
                                    key={field.key}
                                    spec={field}
                                    data={line}
                                    set={(key, value) =>
                                        setLines((old) =>
                                            old.map((item, position) =>
                                                position === index ? { ...item, [key]: value } : item,
                                            ),
                                        )
                                    }
                                />
                            ))}
                            {lines.length > 1 && (
                                <button
                                    type="button"
                                    className="inv-link"
                                    onClick={() => setLines((old) => old.filter((_, position) => position !== index))}
                                >
                                    Remove line {index + 1}
                                </button>
                            )}
                        </div>
                    ))}
                    <button
                        type="button"
                        className="inv-link"
                        onClick={() => setLines((old) => [...old, display({ ...spec.lineInitial })])}
                    >
                        Add line
                    </button>
                </section>
            )}
            {error && (
                <p role="alert" className="inv-notice">
                    {error}
                </p>
            )}
            <div className="inv-toolbar">
                <button
                    type="button"
                    className="admin-btn admin-btn-primary"
                    disabled={busy}
                    onClick={() => void submit()}
                >
                    {busy ? 'Saving…' : 'Save'}
                </button>
                <button type="button" className="admin-btn" disabled={busy} onClick={close}>
                    Cancel
                </button>
            </div>
        </Dialog>
    );
}
