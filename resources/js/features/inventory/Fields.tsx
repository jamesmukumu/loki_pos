import { Children, useId, type ReactNode } from 'react';
import { label } from './api';
export type Option = { value: string; label: string };
export type FieldSpec = {
    key: string;
    label: string;
    type?: string;
    options?: Option[];
    help?: string;
    required?: boolean;
    readOnly?: boolean;
    placeholder?: string;
    optional?: boolean;
};
export function Field({
    spec,
    data,
    set,
}: {
    spec: FieldSpec;
    data: Record<string, string>;
    set: (key: string, value: string) => void;
}) {
    const name = `inv-${spec.key}-${useId()}`;
    return (
        <label className="inv-field" htmlFor={name}>
            <span>
                {spec.label}
                {spec.required && ' *'}
            </span>
            {spec.options ? (
                <select
                    id={name}
                    value={data[spec.key] ?? ''}
                    required={spec.required}
                    disabled={spec.readOnly}
                    onChange={(event) => set(spec.key, event.target.value)}
                >
                    <option value="">Choose…</option>
                    {spec.options.map((option) => (
                        <option key={option.value} value={option.value}>
                            {option.label}
                        </option>
                    ))}
                </select>
            ) : spec.type === 'textarea' ? (
                <textarea
                    id={name}
                    rows={3}
                    value={data[spec.key] ?? ''}
                    required={spec.required}
                    maxLength={10000}
                    onChange={(event) => set(spec.key, event.target.value)}
                />
            ) : (
                <input
                    id={name}
                    type={spec.type === 'decimal' ? 'text' : (spec.type ?? 'text')}
                    inputMode={spec.type === 'decimal' ? 'decimal' : undefined}
                    value={data[spec.key] ?? ''}
                    required={spec.required}
                    readOnly={spec.readOnly}
                    placeholder={spec.placeholder}
                    maxLength={spec.type === 'date' ? undefined : 1000}
                    onChange={(event) => set(spec.key, event.target.value)}
                />
            )}
            {spec.help && <small>{spec.help}</small>}
        </label>
    );
}
export function Empty({ children }: { children: ReactNode }) {
    return (
        <div className="inv-empty">
            <i className="pi pi-inbox" aria-hidden="true" />
            <p>{children}</p>
        </div>
    );
}
export function Status({ children }: { children: string }) {
    return (
        <span
            className={`admin-badge${['active', 'ready', 'posted', 'received', 'approved', 'complete', 'completed'].includes(children) ? ' is-good' : ['failed', 'rejected', 'expired', 'recalled'].includes(children) ? ' is-danger' : ''}`}
        >
            <span />
            {label(children)}
        </span>
    );
}
export function Table({ headers, children, title }: { headers: string[]; children: ReactNode; title: string }) {
    return (
        <div className="admin-table-scroll" role="region" aria-label={title} tabIndex={0}>
            <table className="admin-table">
                <caption className="admin-sr-only">{title}</caption>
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
                    {Children.toArray(children).length ? (
                        children
                    ) : (
                        <tr>
                            <td colSpan={headers.length}>
                                <Empty>No records in this view.</Empty>
                            </td>
                        </tr>
                    )}
                </tbody>
            </table>
        </div>
    );
}
