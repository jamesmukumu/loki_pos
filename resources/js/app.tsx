import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';
import { PrimeReactProvider } from 'primereact/api';
import ApplicationStoreProvider from './store/Provider';
import ThemeProvider from './components/ThemeProvider';

const primeReactConfig = {
    ripple: true,
    inputStyle: 'outlined' as const,
};

void createInertiaApp({
    withApp: (app, { page }) => {
        const auth = page.props.auth as { user?: { id: number } | null } | undefined;
        return (
            <PrimeReactProvider value={primeReactConfig}>
                <ThemeProvider>
                    <ApplicationStoreProvider owner={auth?.user ? String(auth.user.id) : null}>
                        {app}
                    </ApplicationStoreProvider>
                </ThemeProvider>
            </PrimeReactProvider>
        );
    },
    serverHead: true,
    progress: {
        color: 'var(--loki-cta)',
    },
});
