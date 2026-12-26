// @vitest-environment jsdom
import { afterEach, describe, expect, it, vi } from 'vitest';
import { act, cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { StrictMode } from 'react';
import ApplicationStoreProvider, { useDraftReady } from './Provider';
import { useAppDispatch, useAppSelector } from './index';
import { fieldsChanged, reconcileServer } from './applicationSlice';
import { applicationValues } from '../types/application';

type Navigation = { detail: { page: { props: { auth: { user: { id: number } | null } } } } };
const events = vi.hoisted(() => ({ listeners: new Set<(event: Navigation) => void>() }));
vi.mock('@inertiajs/react', () => ({
    router: {
        on: (_name: string, callback: (event: Navigation) => void) => {
            events.listeners.add(callback);
            return () => events.listeners.delete(callback);
        },
    },
}));

function Probe() {
    const ready = useDraftReady('1');
    const draft = useAppSelector((state) => state.draft);
    const dispatch = useAppDispatch();
    return (
        <>
            <span>{ready ? 'Ready' : 'Loading'}</span>
            <output>{draft?.values.institution_name || 'No local draft'}</output>
            <button
                onClick={() => {
                    dispatch(
                        reconcileServer({ revision: 0, values: applicationValues(null, { email: '', phone: '' }) }),
                    );
                    dispatch(fieldsChanged({ institution_name: 'Private draft' }));
                }}
            >
                Edit draft
            </button>
        </>
    );
}

afterEach(() => {
    cleanup();
    localStorage.clear();
    events.listeners.clear();
});

describe('application store provider', () => {
    it('hydrates in React Strict Mode and removes drafts when the account changes or logs out', async () => {
        render(
            <StrictMode>
                <ApplicationStoreProvider owner="1">
                    <Probe />
                </ApplicationStoreProvider>
            </StrictMode>,
        );
        await screen.findByText('Ready');
        fireEvent.click(screen.getByRole('button', { name: 'Edit draft' }));
        expect(screen.getByRole('status').textContent).toBe('Private draft');
        await waitFor(() => expect(localStorage.getItem('persist:loki-application-v1:1')).toContain('Private draft'));
        act(() => {
            for (const callback of events.listeners)
                callback({ detail: { page: { props: { auth: { user: { id: 2 } } } } } });
        });
        expect(screen.getByRole('status').textContent).toBe('No local draft');
        await waitFor(() => expect(localStorage.getItem('persist:loki-application-v1:1')).toBeNull());
        fireEvent.click(screen.getByRole('button', { name: 'Edit draft' }));
        await waitFor(() => expect(localStorage.getItem('persist:loki-application-v1:2')).toContain('Private draft'));
        act(() => {
            for (const callback of events.listeners)
                callback({ detail: { page: { props: { auth: { user: null } } } } });
        });
        expect(screen.getByRole('status').textContent).toBe('No local draft');
        await waitFor(() => expect(localStorage.getItem('persist:loki-application-v1:2')).toBeNull());
    });
});
