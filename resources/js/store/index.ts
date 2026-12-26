import { configureStore } from '@reduxjs/toolkit';
import { useDispatch, useSelector } from 'react-redux';
import { FLUSH, PAUSE, PERSIST, PURGE, REGISTER, REHYDRATE, persistReducer } from 'redux-persist';
import applicationReducer, { type ApplicationState } from './applicationSlice';

// Access storage only after hydration; unavailable browser storage is non-fatal.
const storage = {
    getItem(key: string): Promise<string | null> {
        try {
            return Promise.resolve(window.localStorage.getItem(key));
        } catch {
            return Promise.resolve(null);
        }
    },
    setItem(key: string, value: string): Promise<void> {
        try {
            window.localStorage.setItem(key, value);
        } catch {
            /* Continue with the in-memory draft. */
        }
        return Promise.resolve();
    },
    removeItem(key: string): Promise<void> {
        try {
            window.localStorage.removeItem(key);
        } catch {
            /* Storage may be disabled. */
        }
        return Promise.resolve();
    },
};

export function makeStore(owner: string | null) {
    return configureStore({
        reducer: persistReducer<ApplicationState>(
            {
                key: `loki-application-v1:${owner ?? 'guest'}`,
                version: 1,
                storage,
                whitelist: ['draft'],
                timeout: 2000,
            },
            applicationReducer,
        ),
        middleware: (getDefaultMiddleware) =>
            getDefaultMiddleware({
                serializableCheck: { ignoredActions: [FLUSH, REHYDRATE, PAUSE, PERSIST, PURGE, REGISTER] },
            }),
    });
}

export type ApplicationStore = ReturnType<typeof makeStore>;
export type RootState = ReturnType<ApplicationStore['getState']>;
export const useAppDispatch = useDispatch.withTypes<ApplicationStore['dispatch']>();
export const useAppSelector = useSelector.withTypes<RootState>();
