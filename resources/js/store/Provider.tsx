import { router } from '@inertiajs/react';
import { createContext, useContext, useEffect, useRef, useState, type ReactNode } from 'react';
import { Provider } from 'react-redux';
import { persistStore, type Persistor } from 'redux-persist';
import { makeStore, type ApplicationStore } from './index';

const PersistenceContext = createContext({ ready: false, owner: null as string | null });
export const useDraftReady = (owner: string) => {
    const status = useContext(PersistenceContext);
    return status.ready && status.owner === owner;
};

export default function ApplicationStoreProvider({ owner, children }: { owner: string | null; children: ReactNode }) {
    const [bundle, setBundle] = useState(() => ({ owner, store: makeStore(owner) }));
    const [ready, setReady] = useState(false);
    const persistence = useRef<{ store: ApplicationStore; persistor: Persistor } | null>(null);

    useEffect(
        () =>
            router.on('navigate', (event) => {
                const auth = event.detail.page.props.auth as { user?: { id: number } | null } | undefined;
                const nextOwner = auth?.user ? String(auth.user.id) : null;
                if (bundle.owner === nextOwner) return;
                const previous = persistence.current?.persistor;
                if (previous) {
                    previous.pause();
                    void previous.flush().then(() => previous.purge());
                }
                setReady(false);
                setBundle({ owner: nextOwner, store: makeStore(nextOwner) });
            }),
        [bundle],
    );

    useEffect(() => {
        setReady(false);
        if (!bundle.owner) {
            persistence.current = null;
            setReady(true);
            return;
        }
        if (persistence.current?.store !== bundle.store) {
            persistence.current = { store: bundle.store, persistor: persistStore(bundle.store) };
        }
        const { persistor } = persistence.current;
        const sync = () => setReady(persistor.getState().bootstrapped);
        const unsubscribe = persistor.subscribe(sync);
        persistor.persist();
        sync();
        return () => {
            unsubscribe();
            persistor.pause();
        };
    }, [bundle]);

    return (
        <Provider store={bundle.store}>
            <PersistenceContext.Provider value={{ ready, owner: bundle.owner }}>{children}</PersistenceContext.Provider>
        </Provider>
    );
}
