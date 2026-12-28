export async function csrfRequest(url: string, init: RequestInit = {}): Promise<Response> {
    const headers = new Headers(init.headers);
    headers.delete('X-CSRF-TOKEN');
    headers.delete('X-XSRF-TOKEN');
    if (new URL(url, window.location.href).origin === window.location.origin) {
        const cookie = document.cookie
            .split(';')
            .map((item) => item.trim())
            .find((item) => item.startsWith('XSRF-TOKEN='));
        if (cookie) headers.set('X-XSRF-TOKEN', decodeURIComponent(cookie.slice('XSRF-TOKEN='.length)));
    }
    const response = await fetch(url, { ...init, credentials: 'same-origin', headers });
    if (response.redirected) throw new Error('Your session has expired. Reload the page and sign in again.');
    return response;
}
