import { Form, Link } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import type { ReactNode } from 'react';
import MarketingIcon from '../components/MarketingIcon';
import type { AuthUser } from '../types/auth';
import '../styles/marketing.css';

export default function MarketingLayout({ children, user }: { children: ReactNode; user: AuthUser | null }) {
    const [dark, setDark] = useState(false);
    const [open, setOpen] = useState(false);

    useEffect(() => {
        const preference = window.matchMedia('(prefers-color-scheme: dark)');
        const sync = () => {
            let saved: string | null = null;
            try {
                saved = localStorage.getItem('loki-pos-theme');
            } catch {
                /* Browser storage may be unavailable. */
            }
            setDark(saved === 'dark' || (saved !== 'light' && preference.matches));
        };
        sync();
        preference.addEventListener('change', sync);
        return () => preference.removeEventListener('change', sync);
    }, []);

    useEffect(() => {
        const close = (event: KeyboardEvent) => {
            if (event.key === 'Escape') {
                setOpen(false);
                document.getElementById('marketing-menu-toggle')?.focus();
            }
        };
        if (open) window.addEventListener('keydown', close);
        return () => window.removeEventListener('keydown', close);
    }, [open]);

    const toggleTheme = () => {
        setDark(!dark);
        try {
            localStorage.setItem('loki-pos-theme', dark ? 'light' : 'dark');
        } catch {
            /* Keep the in-memory theme. */
        }
    };
    const account = user ? (
        <div className="marketing-account">
            <span>{user.name}</span>
            <Form action="/logout" method="post">
                {({ processing }) => (
                    <button type="submit" disabled={processing}>
                        Log out
                    </button>
                )}
            </Form>
        </div>
    ) : (
        <div className="marketing-account">
            <Link href="/login">Log in</Link>
            <Link href="/register" className="marketing-button">
                Get started <MarketingIcon name="arrow" />
            </Link>
        </div>
    );

    return (
        <div className={`marketing-shell${dark ? ' marketing-dark' : ''}`}>
            <a className="marketing-skip" href="#main-content">
                Skip to content
            </a>
            <header className="marketing-navbar">
                <div className="marketing-nav-inner">
                    <Link href="/" className="marketing-logo" aria-label="Loki POS home">
                        <img src="/loki-logo.png" alt="Loki" width="120" height="44" />
                        <span>POS</span>
                    </Link>
                    <nav className="marketing-desktop-links" aria-label="Primary navigation">
                        <a href="#pricing">Pricing</a>
                        <a href="#businesses">Businesses</a>
                    </nav>
                    <div className="marketing-desktop-account">{account}</div>
                    <button
                        className="marketing-theme"
                        type="button"
                        onClick={toggleTheme}
                        aria-label={dark ? 'Switch to light appearance' : 'Switch to dark appearance'}
                        aria-pressed={dark}
                    >
                        <MarketingIcon name={dark ? 'moon' : 'sun'} />
                    </button>
                    <button
                        id="marketing-menu-toggle"
                        className="marketing-menu-toggle"
                        type="button"
                        aria-expanded={open}
                        aria-controls="marketing-mobile-nav"
                        aria-label={open ? 'Close navigation menu' : 'Open navigation menu'}
                        onClick={() => setOpen(!open)}
                    >
                        <MarketingIcon name={open ? 'close' : 'menu'} />
                    </button>
                </div>
                {open && (
                    <nav id="marketing-mobile-nav" className="marketing-mobile-nav" aria-label="Mobile navigation">
                        <a href="#pricing" onClick={() => setOpen(false)}>
                            Pricing
                        </a>
                        <a href="#businesses" onClick={() => setOpen(false)}>
                            Businesses
                        </a>
                        {account}
                    </nav>
                )}
            </header>
            <main id="main-content" tabIndex={-1}>
                {children}
            </main>
            <footer className="marketing-footer">
                <span>Loki POS</span>
                <span>Your everyday, simplified.</span>
                <a href="#pricing">
                    Explore plans <MarketingIcon name="arrow" />
                </a>
            </footer>
        </div>
    );
}
