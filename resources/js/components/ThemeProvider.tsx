import { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState, type ReactNode } from 'react';
import Button from './ui/Button';

const ThemeContext = createContext({ dark: false, toggleTheme: () => {} });
export const useTheme = () => useContext(ThemeContext);

export default function ThemeProvider({ children }: { children: ReactNode }) {
    const [dark, setDark] = useState(false);
    const localPreference = useRef<string | null>(null);

    useEffect(() => {
        const preference = window.matchMedia('(prefers-color-scheme: dark)');
        const sync = () => {
            let saved = localPreference.current;
            try {
                saved = window.localStorage.getItem('loki-pos-theme') ?? saved;
            } catch {
                /* Use the system preference. */
            }
            setDark(saved === 'dark' || (saved !== 'light' && preference.matches));
        };
        const syncStorage = (event: StorageEvent) => {
            if (event.key !== null && event.key !== 'loki-pos-theme') return;
            localPreference.current = null;
            sync();
        };
        sync();
        preference.addEventListener('change', sync);
        window.addEventListener('storage', syncStorage);
        return () => {
            preference.removeEventListener('change', sync);
            window.removeEventListener('storage', syncStorage);
        };
    }, []);

    useEffect(() => {
        const root = document.documentElement;
        const previous = root.getAttribute('data-loki-theme');
        root.setAttribute('data-loki-theme', dark ? 'dark' : 'light');
        return () => {
            if (previous === null) root.removeAttribute('data-loki-theme');
            else root.setAttribute('data-loki-theme', previous);
        };
    }, [dark]);

    const toggleTheme = useCallback(() => {
        const next = !dark;
        localPreference.current = next ? 'dark' : 'light';
        setDark(next);
        try {
            window.localStorage.setItem('loki-pos-theme', next ? 'dark' : 'light');
        } catch {
            /* Keep the current in-memory theme. */
        }
    }, [dark]);
    const value = useMemo(() => ({ dark, toggleTheme }), [dark, toggleTheme]);

    return <ThemeContext.Provider value={value}>{children}</ThemeContext.Provider>;
}

export function ThemeToggle({ className = '' }: { className?: string }) {
    const { dark, toggleTheme } = useTheme();
    return (
        <Button
            variant="secondary"
            iconOnly
            className={className}
            onClick={toggleTheme}
            icon={dark ? 'pi pi-moon' : 'pi pi-sun'}
            aria-label={dark ? 'Switch to light appearance' : 'Switch to dark appearance'}
            aria-pressed={dark}
        />
    );
}
