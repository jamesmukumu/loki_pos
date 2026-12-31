// @vitest-environment jsdom
import { afterEach, describe, expect, it } from 'vitest';
import { cleanup, fireEvent, render, screen } from '@testing-library/react';
import { createRef } from 'react';
import type { Button as PrimeButton } from 'primereact/button';
import Button from '../components/ui/Button';

afterEach(cleanup);

describe('shared Loki action buttons', () => {
    it.each(['positive', 'destructive', 'neutral'] as const)('supports an explicit %s action intent', (intent) => {
        render(<Button intent={intent} label="Action" />);
        expect(screen.getByRole('button', { name: 'Action' }).classList.contains(`admin-action-${intent}`)).toBe(true);
    });
    it('uses the same primary pill style for actions and preserves native form semantics', () => {
        const ref = createRef<PrimeButton>();
        render(<Button ref={ref} label="Save" type="submit" className="custom-action" />);
        const button = screen.getByRole('button', { name: 'Save' }) as HTMLButtonElement;
        expect(button.type).toBe('submit');
        expect(button.classList.contains('loki-button--primary')).toBe(true);
        expect(button.classList.contains('custom-action')).toBe(true);
        expect(ref.current).toBe(button);
    });

    it('offers an outlined pill variant for secondary actions', () => {
        render(<Button variant="secondary" label="Back" />);
        const button = screen.getByRole('button', { name: 'Back' }) as HTMLButtonElement;
        expect(button.classList.contains('loki-button--secondary')).toBe(true);
        expect(button.type).toBe('button');
    });

    it('keeps icon controls accessible and circular', () => {
        render(<Button variant="secondary" iconOnly icon="pi pi-copy" aria-label="Copy reference" />);
        expect(screen.getByRole('button', { name: 'Copy reference' }).classList.contains('loki-button--icon')).toBe(
            true,
        );
    });

    it('prevents repeated clicks while disabled or loading', () => {
        let clicks = 0;
        const { rerender } = render(<Button label="Continue" disabled onClick={() => clicks++} />);
        fireEvent.click(screen.getByRole('button', { name: 'Continue' }));
        rerender(<Button label="Continue" loading onClick={() => clicks++} />);
        const button = screen.getByRole('button', { name: 'Continue' }) as HTMLButtonElement;
        expect(button.disabled).toBe(true);
        expect(button.getAttribute('aria-busy')).toBe('true');
        fireEvent.click(button);
        expect(clicks).toBe(0);
    });
});
