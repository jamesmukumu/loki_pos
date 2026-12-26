import { Head, Link } from '@inertiajs/react';
import type { ReactNode } from 'react';
import { ThemeToggle } from '../components/ThemeProvider';
import '../styles/auth.css';

interface Props {
    title: string;
    subtitle: string;
    pageTitle: string;
    children: ReactNode;
    footer?: ReactNode;
}

export default function AuthLayout({ title, subtitle, pageTitle, children, footer }: Props) {
    return (
        <main className="auth-page">
            <Head title={`${pageTitle} — Loki POS`} />
            <aside className="auth-page__visual" aria-label="Loki POS">
                <img
                    className="auth-page__image"
                    src="/auth-retail.jpg"
                    alt="Fresh produce displayed in a grocery store"
                />
                <Link href="/" className="auth-page__brand" aria-label="Loki POS home">
                    <span className="auth-page__brand-name">
                        LOKI<span>POS</span>
                    </span>
                    <span className="auth-page__brand-tagline">Your everyday, simplified.</span>
                </Link>
            </aside>
            <section className="auth-page__content" aria-label="Account access">
                <div className="auth-theme">
                    <ThemeToggle />
                </div>
                <div className="auth-page__card">
                    <Link href="/" className="auth-page__mobile-brand">
                        LOKI POS
                    </Link>
                    <header className="auth-card__header">
                        <h1>{title}</h1>
                        <p>{subtitle}</p>
                    </header>
                    {children}
                    {footer && <div className="auth-card__footer">{footer}</div>}
                </div>
            </section>
        </main>
    );
}
