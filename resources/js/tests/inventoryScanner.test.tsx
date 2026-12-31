// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import Scanner from '../features/inventory/Scanner';
import { divide, multiply, subtract } from '../features/inventory/api';

const resolved = {
    status: 'RESOLVED',
    variant_id: '90071992547409932',
    sku: 'SKU-A',
    name: 'Milk',
    conversion_id: '90071992547409933',
    factor: '12',
    quantity: '1',
};
beforeEach(() => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue({ ok: true, json: async () => resolved }));
});
afterEach(() => {
    cleanup();
    vi.unstubAllGlobals();
});

describe('inventory capture', () => {
    it('keeps leading zeroes and Snowflake references as strings and accepts repeated physical scans', async () => {
        const onScan = vi.fn();
        render(<Scanner base="/businesses/90071992547409931/inventory" branch="90071992547409930" onScan={onScan} />);
        const input = screen.getByLabelText('Barcode / Product code');
        for (const terminator of ['Enter', 'Tab']) {
            fireEvent.change(input, { target: { value: '0012345678905' } });
            fireEvent.keyDown(input, { key: terminator });
            await waitFor(() => expect(onScan).toHaveBeenCalledTimes(terminator === 'Enter' ? 1 : 2));
        }
        const calls = vi.mocked(fetch).mock.calls;
        const payload = JSON.parse(calls[0][1]?.body as string) as Record<string, string>;
        expect(payload.raw_code).toBe('0012345678905');
        expect(payload.branch_id).toBe('90071992547409930');
        expect(onScan.mock.calls[0][0].variant_id).toBe('90071992547409932');
    });
    it('does not consume keystrokes outside its focused capture field', () => {
        render(<Scanner base="/inventory" branch="1" onScan={vi.fn()} />);
        fireEvent.keyDown(document.body, { key: 'Enter' });
        expect(fetch).not.toHaveBeenCalled();
    });
    it('keeps unknown codes available for manual correction without adding a stock line', async () => {
        vi.mocked(fetch).mockResolvedValue({
            ok: false,
            status: 422,
            json: async () => ({ code: 'UNKNOWN_CODE', message: 'Unknown barcode. Select a product manually.' }),
        } as Response);
        const onScan = vi.fn();
        render(<Scanner base="/inventory" branch="1" onScan={onScan} />);
        fireEvent.change(screen.getByLabelText('Barcode / Product code'), { target: { value: 'UNKNOWN' } });
        fireEvent.click(screen.getByRole('button', { name: 'Resolve' }));
        await waitFor(() => expect(screen.getByRole('status').textContent).toContain('Unknown barcode'));
        expect(onScan).not.toHaveBeenCalled();
        expect((screen.getByLabelText('Barcode / Product code') as HTMLInputElement).value).toBe('UNKNOWN');
    });
    it('offers a clear manual fallback when camera detection is unavailable', async () => {
        render(<Scanner base="/inventory" branch="1" onScan={vi.fn()} />);
        fireEvent.click(screen.getByRole('button', { name: 'Toggle camera scanning' }));
        await waitFor(() => expect(screen.getByRole('status').textContent).toContain('Camera scanning is unavailable'));
    });
    it('converts pack quantities without floating point rounding', () => {
        expect(multiply('0.1', '3')).toBe('0.3');
        expect(divide('36', '12')).toBe('3');
        expect(subtract('10000000000000.000003', '0.000001')).toBe('10000000000000.000002');
        expect(subtract('1', '2')).toBe('-1');
    });
});
