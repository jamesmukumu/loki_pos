import { useId, useState } from 'react';
import type { InputHTMLAttributes, ReactNode } from 'react';
import { usePage } from '@inertiajs/react';
import Button from '../ui/Button';

interface FieldProps extends InputHTMLAttributes<HTMLInputElement> {
    label: string;
    error?: string;
}

export function Field({ label, error, id, type = 'text', ...props }: FieldProps) {
    const generatedId = useId();
    const inputId = id ?? generatedId;
    const [visible, setVisible] = useState(false);
    const password = type === 'password';
    return (
        <div className="auth-field">
            <label htmlFor={inputId}>{label}</label>
            <div className="auth-field__control">
                <input
                    {...props}
                    id={inputId}
                    type={password && visible ? 'text' : type}
                    className={`auth-input${password ? ' auth-input--password' : ''}`}
                    aria-invalid={Boolean(error)}
                    aria-describedby={error ? `${inputId}-error` : undefined}
                />
                {password && (
                    <Button
                        variant="secondary"
                        iconOnly
                        className="auth-password-toggle"
                        type="button"
                        disabled={props.disabled}
                        onClick={() => setVisible(!visible)}
                        aria-label={visible ? 'Hide password' : 'Show password'}
                        aria-pressed={visible}
                    >
                        <svg
                            viewBox="0 0 24 24"
                            width="18"
                            height="18"
                            fill="none"
                            stroke="currentColor"
                            strokeWidth="1.75"
                            aria-hidden="true"
                        >
                            <path d="M2.5 12s3.5-6 9.5-6 9.5 6 9.5 6-3.5 6-9.5 6-9.5-6-9.5-6Z" />
                            <circle cx="12" cy="12" r="2.5" />
                            {!visible && <path d="m4 20 16-16" />}
                        </svg>
                    </Button>
                )}
            </div>
            <small className="auth-error" id={`${inputId}-error`}>
                {error || '\u00a0'}
            </small>
        </div>
    );
}

export function SubmitButton({
    processing,
    children,
    pending,
}: {
    processing: boolean;
    children: ReactNode;
    pending: string;
}) {
    return (
        <Button className="auth-submit" type="submit" disabled={processing} aria-busy={processing}>
            <span>{processing ? pending : children}</span>
            <span aria-hidden="true">{processing ? '…' : '→'}</span>
        </Button>
    );
}

export function StatusMessage() {
    const { flash, props } = usePage();
    const status: unknown = flash.status ?? props.status;
    return typeof status === 'string' && status ? (
        <p className="auth-status" role="status">
            {status}
        </p>
    ) : null;
}
