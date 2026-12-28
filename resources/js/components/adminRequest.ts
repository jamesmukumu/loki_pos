import { csrfRequest } from './csrfRequest';

export async function adminJSON<T>(url: string, init?: RequestInit): Promise<T> {
    const headers = new Headers(init?.headers);
    headers.set('Accept', 'application/json');
    headers.set('Content-Type', 'application/json');
    headers.set('X-Requested-With', 'XMLHttpRequest');
    const response = await csrfRequest(url, { ...init, cache: 'no-store', headers });
    if (!response.ok) throw new Error('Request failed');
    return response.json() as Promise<T>;
}
