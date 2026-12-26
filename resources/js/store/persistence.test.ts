import { afterEach, describe, expect, it, vi } from 'vitest';
import { persistStore } from 'redux-persist';
import { makeStore } from './index';
import { fieldsChanged, reconcileServer } from './applicationSlice';
import { applicationValues } from '../types/application';

afterEach(() => vi.unstubAllGlobals());

describe('account-scoped application storage', () => {
    it('keeps stores isolated during server rendering', () => {
        const first = makeStore('1');
        const second = makeStore('2');
        first.dispatch(
            reconcileServer({ revision: 0, values: applicationValues(null, { email: 'one@example.com', phone: '' }) }),
        );
        expect(second.getState().draft).toBeNull();
    });

    it('restores edits for the same account and isolates another account', async () => {
        const data = new Map<string, string>();
        vi.stubGlobal('window', {
            localStorage: {
                getItem: (key: string) => data.get(key) ?? null,
                setItem: (key: string, value: string) => data.set(key, value),
                removeItem: (key: string) => data.delete(key),
            },
        });
        const first = makeStore('1');
        const firstPersistor = persistStore(first);
        await vi.waitFor(() => expect(firstPersistor.getState().bootstrapped).toBe(true));
        first.dispatch(reconcileServer({ revision: 0, values: applicationValues(null, { email: '', phone: '' }) }));
        first.dispatch(fieldsChanged({ institution_name: 'Saved on this device' }));
        await firstPersistor.flush();
        firstPersistor.pause();

        const resumed = makeStore('1');
        const resumedPersistor = persistStore(resumed);
        await vi.waitFor(() => expect(resumedPersistor.getState().bootstrapped).toBe(true));
        expect(resumed.getState().draft?.values.institution_name).toBe('Saved on this device');
        const other = makeStore('2');
        const otherPersistor = persistStore(other);
        await vi.waitFor(() => expect(otherPersistor.getState().bootstrapped).toBe(true));
        expect(other.getState().draft).toBeNull();
        resumedPersistor.pause();
        await resumedPersistor.flush();
        await resumedPersistor.purge();
        expect(data.has('persist:loki-application-v1:1')).toBe(false);
        otherPersistor.pause();
        await otherPersistor.flush();
        await otherPersistor.purge();
    });

    it('continues in memory when browser storage is unavailable', async () => {
        vi.stubGlobal('window', {
            get localStorage() {
                throw new Error('Storage blocked');
            },
        });
        const store = makeStore('1');
        const persistor = persistStore(store);
        await vi.waitFor(() => expect(persistor.getState().bootstrapped).toBe(true));
        store.dispatch(reconcileServer({ revision: 0, values: applicationValues(null, { email: '', phone: '' }) }));
        store.dispatch(fieldsChanged({ institution_name: 'Still works' }));
        expect(store.getState().draft?.values.institution_name).toBe('Still works');
        await persistor.flush();
        persistor.pause();
    });
});
