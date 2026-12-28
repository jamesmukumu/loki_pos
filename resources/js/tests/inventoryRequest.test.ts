// @vitest-environment jsdom
import { afterEach, expect, it, vi } from 'vitest';
import { InventoryError, request } from '../features/inventory/api';

afterEach(() => {
    vi.unstubAllGlobals();
    document.cookie = 'XSRF-TOKEN=; Max-Age=0; path=/';
    document.head.innerHTML = '';
});

it.each(['POST', 'PUT', 'PATCH', 'DELETE'])(
    'uses the current session cookie for inventory %s after signing in again',
    async (method) => {
        document.head.innerHTML = '<meta name="csrf-token" content="stale-page-token">';
        const send = vi.fn().mockResolvedValue({ ok: true, redirected: false, json: async () => ({ saved: true }) });
        vi.stubGlobal('fetch', send);
        document.cookie = 'XSRF-TOKEN=first%2Btoken; path=/';
        await request('/inventory/action', { revision: 1 }, method, 'stable-retry-key');
        document.cookie = 'XSRF-TOKEN=new-session%2Btoken; path=/';
        await request('/inventory/action', { revision: 2 }, method, 'next-retry-key');

        const first = new Headers(send.mock.calls[0][1].headers);
        const latest = new Headers(send.mock.calls[1][1].headers);
        expect(first.get('X-XSRF-TOKEN')).toBe('first+token');
        expect(latest.get('X-XSRF-TOKEN')).toBe('new-session+token');
        expect(latest.has('X-CSRF-TOKEN')).toBe(false);
        expect(latest.get('Idempotency-Key')).toBe('next-retry-key');
        expect(send.mock.calls[1][1].credentials).toBe('same-origin');
        expect(JSON.parse(send.mock.calls[1][1].body)).toEqual({ revision: 2 });
    },
);

it('rejects a login redirect instead of reporting a successful inventory action', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue({ ok: true, redirected: true, json: async () => ({}) }));
    await expect(request('/inventory/action', {})).rejects.toThrow(/session has expired/i);
    expect(fetch).toHaveBeenCalledOnce();
});

it('surfaces a rejected CSRF request without replaying the action', async () => {
    vi.stubGlobal(
        'fetch',
        vi.fn().mockResolvedValue({
            ok: false,
            redirected: false,
            status: 403,
            json: async () => ({ message: 'CSRF token mismatch.' }),
        }),
    );
    await expect(request('/inventory/action', {})).rejects.toEqual(new InventoryError('CSRF token mismatch.'));
    expect(fetch).toHaveBeenCalledOnce();
});
