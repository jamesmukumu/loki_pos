export type Row = Record<string, string | number | boolean | null>;
export type InventoryData = Record<string, unknown>;
export type Detail = {
    document: Row;
    lines: Row[];
    assignments?: Row[];
    sessions?: Row[];
    decisions?: Row[];
    allocations?: Row[];
    reservation_lines?: Row[];
    approval?: Row;
    count_supervisor: boolean;
    cost_visible: boolean;
};
export const value = (row: Row | undefined, key: string, fallback = '') => String(row?.[key] ?? fallback);
export const rows = (data: InventoryData, key: string): Row[] => (Array.isArray(data[key]) ? data[key] : []) as Row[];
export const label = (text: string) => text.replaceAll('_', ' ').replace(/\b\w/g, (letter) => letter.toUpperCase());
export const id = (text: string | undefined) => text || '0';
export class InventoryError extends Error {
    code: string;
    constructor(message: string, code = '') {
        super(message);
        this.code = code;
    }
}
export async function request(path: string, body?: unknown, method = 'POST', key?: string) {
    const response = await fetch(path, {
        method,
        credentials: 'same-origin',
        headers: {
            Accept: 'application/json',
            'Content-Type': 'application/json',
            'X-CSRF-TOKEN': document.querySelector<HTMLMetaElement>('meta[name="csrf-token"]')?.content ?? '',
            ...(key ? { 'Idempotency-Key': key } : {}),
        },
        ...(body === undefined ? {} : { body: JSON.stringify(body) }),
    });
    const result = (await response.json().catch(() => ({}))) as Record<string, unknown>;
    if (!response.ok) {
        const errors = result.errors as Record<string, string[]> | undefined;
        throw new InventoryError(
            typeof result.message === 'string'
                ? result.message
                : errors
                  ? Object.values(errors).flat().join(' ')
                  : `Request failed (${response.status}). Reload and check your access.`,
            typeof result.code === 'string' ? result.code : '',
        );
    }
    return result;
}
export function subtract(...values: string[]) {
    const fixed = (text: string) => {
        const negative = text.startsWith('-');
        const [whole, fraction = ''] = text.replace(/^-/, '').split('.');
        return (BigInt(whole || '0') * 1000000n + BigInt(fraction.padEnd(6, '0').slice(0, 6))) * (negative ? -1n : 1n);
    };
    const amount = values.slice(1).reduce((total, next) => total - fixed(next), fixed(values[0] ?? '0'));
    const absolute = amount < 0 ? -amount : amount;
    return (
        `${amount < 0 ? '-' : ''}${absolute / 1000000n}.${String(absolute % 1000000n).padStart(6, '0')}`.replace(
            /\.?0+$/,
            '',
        ) || '0'
    );
}
export function divide(quantity: string, factor: string) {
    const fixed = (text: string) =>
        BigInt((text.split('.')[0] || '0') + (text.split('.')[1] || '').padEnd(6, '0').slice(0, 6));
    const denominator = fixed(factor || '1');
    const amount = denominator === 0n ? 0n : (fixed(quantity) * 1000000n) / denominator;
    return `${amount / 1000000n}.${String(amount % 1000000n).padStart(6, '0')}`.replace(/\.?0+$/, '') || '0';
}
export function multiply(left: string, right: string) {
    const fixed = (text: string) => {
        const negative = text.startsWith('-');
        const [whole, fraction = ''] = text.replace(/^-/, '').split('.');
        return BigInt((whole || '0') + fraction.padEnd(6, '0').slice(0, 6)) * (negative ? -1n : 1n);
    };
    const amount = (fixed(left) * fixed(right)) / 1000000n;
    const absolute = amount < 0n ? -amount : amount;
    return (
        `${amount < 0n ? '-' : ''}${absolute / 1000000n}.${String(absolute % 1000000n).padStart(6, '0')}`.replace(
            /\.?0+$/,
            '',
        ) || '0'
    );
}
