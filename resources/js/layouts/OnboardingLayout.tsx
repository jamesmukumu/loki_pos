import { Form, Link } from '@inertiajs/react';
import type { ReactNode } from 'react';
import Button from '../components/ui/Button';
import { ThemeToggle } from '../components/ThemeProvider';
import '../styles/onboarding.css';

export default function OnboardingLayout({ children, name }: { children: ReactNode; name: string }) {
    return (
        <div className="onboard-shell">
            <a className="onboard-skip" href="#onboard-main">
                Skip to application
            </a>
            <header className="onboard-header">
                <Link href="/applications" className="onboard-logo" aria-label="Loki POS application">
                    <img src="/loki-logo.png" alt="Loki" width="103" height="38" />
                    <span>POS</span>
                </Link>
                <div className="onboard-account">
                    <span className="onboard-user">{name}</span>
                    <ThemeToggle />
                    <Form action="/logout" method="post">
                        {({ processing }) => (
                            <Button variant="secondary" type="submit" disabled={processing}>
                                Log out <i className="pi pi-sign-out" aria-hidden="true" />
                            </Button>
                        )}
                    </Form>
                </div>
            </header>
            <main id="onboard-main" className="onboard-main">
                {children}
            </main>
        </div>
    );
}
