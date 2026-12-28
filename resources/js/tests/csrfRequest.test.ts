// @vitest-environment jsdom
import { afterEach, expect, it, vi } from 'vitest';
import { csrfRequest } from '../components/csrfRequest';

afterEach(() => {
    vi.unstubAllGlobals();
    document.cookie = 'XSRF-TOKEN=; Max-Age=0; path=/';
    document.head.innerHTML = '';
});

it.each([
    ['text/csv', new Blob(['name,sku\nProduct,SKU-1'])],
    ['application/octet-stream', new Uint8Array([1, 2, 3]).buffer],
])('preserves %s uploads while replacing stale token headers', async (type, body) => {
    const send = vi.fn().mockResolvedValue({ ok: true, redirected: false });
    vi.stubGlobal('fetch', send);
    document.cookie = 'XSRF-TOKEN=current%2Bcookie; path=/';
    await csrfRequest('/upload', {
        method: 'PUT',
        body,
        headers: { 'Content-Type': type, 'X-CSRF-TOKEN': 'stale-raw-token', 'X-XSRF-TOKEN': 'stale-cookie' },
    });
    const init = send.mock.calls[0][1] as RequestInit;
    const headers = new Headers(init.headers);
    expect(headers.get('Content-Type')).toBe(type);
    expect(headers.get('X-XSRF-TOKEN')).toBe('current+cookie');
    expect(headers.has('X-CSRF-TOKEN')).toBe(false);
    expect(init.body).toBe(body);
    expect(init.credentials).toBe('same-origin');
});

it('never reuses a page token when the session cookie is absent', async () => {
    document.head.innerHTML = '<meta name="csrf-token" content="stale-page-token">';
    const send = vi.fn().mockResolvedValue({ ok: false, redirected: false, status: 403 });
    vi.stubGlobal('fetch', send);
    const response = await csrfRequest('/action', { method: 'POST', headers: { 'X-CSRF-TOKEN': 'old-token' } });
    const headers = new Headers(send.mock.calls[0][1].headers);
    expect(headers.has('X-CSRF-TOKEN')).toBe(false);
    expect(headers.has('X-XSRF-TOKEN')).toBe(false);
    expect(response.status).toBe(403);
    expect(send).toHaveBeenCalledOnce();
});

it('does not expose the session token to another origin', async () => {
    document.cookie = 'XSRF-TOKEN=private-cookie; path=/';
    const send = vi.fn().mockResolvedValue({ ok: true, redirected: false });
    vi.stubGlobal('fetch', send);
    await csrfRequest('https://another.example/upload', { method: 'POST' });
    expect(new Headers(send.mock.calls[0][1].headers).has('X-XSRF-TOKEN')).toBe(false);
});
