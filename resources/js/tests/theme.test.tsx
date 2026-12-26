// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { act, cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { renderToString } from 'react-dom/server';
import ThemeProvider, { ThemeToggle } from '../components/ThemeProvider';

let systemDark = false;
const listeners = new Set<() => void>();

beforeEach(() => {
    systemDark = false;
    vi.stubGlobal('matchMedia', () => ({
        get matches() {
            return systemDark;
        },
        addEventListener: (_event: string, callback: () => void) => listeners.add(callback),
        removeEventListener: (_event: string, callback: () => void) => listeners.delete(callback),
    }));
});
afterEach(() => {
    cleanup();
    localStorage.clear();
    listeners.clear();
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
});

describe('shared app theme', () => {
    it('preserves the chosen theme when switching between layouts and on refresh', async () => {
        const { rerender, unmount } = render(
            <ThemeProvider>
                <div>Home</div>
                <ThemeToggle />
            </ThemeProvider>,
        );
        fireEvent.click(screen.getByRole('button', { name: 'Switch to dark appearance' }));
        expect(document.documentElement.getAttribute('data-loki-theme')).toBe('dark');
        expect(localStorage.getItem('loki-pos-theme')).toBe('dark');
        rerender(
            <ThemeProvider>
                <div>Applications</div>
                <ThemeToggle />
            </ThemeProvider>,
        );
        expect(screen.getByRole('button', { name: 'Switch to light appearance' })).toBeDefined();
        expect(document.documentElement.getAttribute('data-loki-theme')).toBe('dark');
        unmount();
        render(
            <ThemeProvider>
                <div>Login</div>
                <ThemeToggle />
            </ThemeProvider>,
        );
        await screen.findByRole('button', { name: 'Switch to light appearance' });
        expect(document.documentElement.getAttribute('data-loki-theme')).toBe('dark');
    });

    it('follows the system until the user explicitly chooses a theme', () => {
        render(
            <ThemeProvider>
                <ThemeToggle />
            </ThemeProvider>,
        );
        act(() => {
            systemDark = true;
            for (const listener of listeners) listener();
        });
        expect(document.documentElement.getAttribute('data-loki-theme')).toBe('dark');
        fireEvent.click(screen.getByRole('button', { name: 'Switch to light appearance' }));
        act(() => {
            for (const listener of listeners) listener();
        });
        expect(document.documentElement.getAttribute('data-loki-theme')).toBe('light');
    });

    it('syncs a saved preference changed in another tab', async () => {
        render(
            <ThemeProvider>
                <ThemeToggle />
            </ThemeProvider>,
        );
        localStorage.setItem('loki-pos-theme', 'dark');
        fireEvent(window, new StorageEvent('storage', { key: 'loki-pos-theme', newValue: 'dark' }));
        await waitFor(() => expect(document.documentElement.getAttribute('data-loki-theme')).toBe('dark'));
    });

    it('allows an in-memory theme choice when storage is unavailable', () => {
        vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => {
            throw new Error('Storage blocked');
        });
        vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
            throw new Error('Storage blocked');
        });
        render(
            <ThemeProvider>
                <ThemeToggle />
            </ThemeProvider>,
        );
        fireEvent.click(screen.getByRole('button', { name: 'Switch to dark appearance' }));
        expect(document.documentElement.getAttribute('data-loki-theme')).toBe('dark');
    });

    it('renders the same initial light theme on the server', () => {
        const html = renderToString(
            <ThemeProvider>
                <ThemeToggle />
            </ThemeProvider>,
        );
        expect(html).toContain('Switch to dark appearance');
        expect(document.documentElement.hasAttribute('data-loki-theme')).toBe(false);
    });
});
