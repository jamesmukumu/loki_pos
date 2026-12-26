import { Link } from '@inertiajs/react';
import type { ComponentProps } from 'react';
import type { ButtonVariant } from './Button';

export default function ActionLink({
    variant = 'primary',
    className = '',
    ...props
}: ComponentProps<typeof Link> & { variant?: ButtonVariant }) {
    return <Link {...props} className={`loki-button loki-button--${variant} ${className}`} />;
}
