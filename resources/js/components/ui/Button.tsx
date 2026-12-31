import { forwardRef } from 'react';
import { Button as PrimeButton, type ButtonProps as PrimeButtonProps } from 'primereact/button';

export type ButtonVariant = 'primary' | 'secondary';
export type ButtonIntent = 'positive' | 'destructive' | 'neutral';
export interface ButtonProps extends Omit<PrimeButtonProps, 'severity' | 'text' | 'outlined' | 'rounded' | 'unstyled'> {
    variant?: ButtonVariant;
    iconOnly?: boolean;
    intent?: ButtonIntent;
}

const Button = forwardRef<PrimeButton, ButtonProps>(function Button(
    { variant = 'primary', intent, iconOnly = false, className = '', type = 'button', loading, ...props },
    ref,
) {
    return (
        <PrimeButton
            {...props}
            ref={ref}
            type={type}
            loading={loading}
            aria-busy={loading || props['aria-busy']}
            className={`loki-button loki-button--${variant}${intent ? ` admin-action-${intent}` : ''}${iconOnly ? ' loki-button--icon' : ''} ${className}`}
        />
    );
});

export default Button;
