import { afterEach, expect, it, vi } from 'vitest';
import { randomUUID } from '../features/inventory/uuid';

afterEach(() => vi.unstubAllGlobals());

it('uses the native UUID method when available', () => {
    const native = vi.fn(() => '12345678-1234-4234-8234-123456789abc');
    vi.stubGlobal('crypto', { randomUUID: native });

    expect(randomUUID()).toBe('12345678-1234-4234-8234-123456789abc');
    expect(native).toHaveBeenCalledOnce();
});

it('generates version 4 UUIDs when randomUUID is unavailable over HTTP', () => {
    const getRandomValues = globalThis.crypto.getRandomValues.bind(globalThis.crypto);
    vi.stubGlobal('crypto', { getRandomValues });

    const ids = Array.from({ length: 100 }, () => randomUUID());

    for (const id of ids) {
        expect(id).toMatch(/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/);
    }
    expect(new Set(ids).size).toBe(ids.length);
});
