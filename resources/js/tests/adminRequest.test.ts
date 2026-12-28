// @vitest-environment jsdom
import { afterEach, expect, it, vi } from 'vitest';
import { adminJSON } from '../components/adminRequest';

afterEach(() => {
    vi.unstubAllGlobals();
    document.cookie = 'XSRF-TOKEN=; Max-Age=0; path=/';
});

it('reads the current CSRF cookie on each request, including after session rotation', async () => {
    const request = vi.fn().mockResolvedValue({ ok: true, redirected: false, json: async () => ({ saved: true }) });
    vi.stubGlobal('fetch', request);
    document.cookie = 'XSRF-TOKEN=first%2Btoken; path=/';
    await adminJSON('/businesses/1/guide-progress/workspace-welcome', { method: 'PUT' });
    expect((request.mock.calls[0][1].headers as Headers).get('X-XSRF-TOKEN')).toBe('first+token');
    document.cookie = 'XSRF-TOKEN=rotated-token; path=/';
    await adminJSON('/businesses/1/guide-progress/workspace-welcome', { method: 'PUT' });
    expect((request.mock.calls[1][1].headers as Headers).get('X-XSRF-TOKEN')).toBe('rotated-token');
    expect((request.mock.calls[1][1].headers as Headers).has('X-CSRF-TOKEN')).toBe(false);
});

it('rejects an expired session instead of treating a login redirect as a successful save', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue({ ok: true, redirected: true }));
    await expect(adminJSON('/businesses/1/action-summary')).rejects.toThrow(/session has expired/i);
});
