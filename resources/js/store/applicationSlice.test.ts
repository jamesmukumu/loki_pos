import { describe, expect, it } from 'vitest';
import reducer, { clearDraft, fieldsChanged, reconcileServer, reloadSaved, stepSaved } from './applicationSlice';
import { applicationValues } from '../types/application';

const values = () => applicationValues(null, { email: 'shop@example.com', phone: '+254700000000' });

describe('application draft', () => {
    it('resumes unsent edits when the server revision is unchanged', () => {
        let state = reducer(undefined, reconcileServer({ revision: 1, values: values() }));
        state = reducer(state, fieldsChanged({ institution_name: 'The Corner Shop' }));
        state = reducer(state, reconcileServer({ revision: 1, values: values() }));
        expect(state.draft?.values.institution_name).toBe('The Corner Shop');
        expect(state.draft?.dirty).toEqual(['institution_name']);
    });

    it('does not silently overwrite unsent edits with a newer server draft', () => {
        let state = reducer(undefined, reconcileServer({ revision: 1, values: values() }));
        state = reducer(state, fieldsChanged({ institution_name: 'Unsent edit' }));
        state = reducer(state, reconcileServer({ revision: 2, values: values() }));
        expect(state.conflict).toBe(true);
        expect(state.draft?.revision).toBe(1);
        state = reducer(state, reloadSaved({ revision: 2, values: values() }));
        expect(state.conflict).toBe(false);
        expect(state.draft?.dirty).toEqual([]);
        expect(state.draft?.revision).toBe(2);
    });

    it('accepts a saved step while preserving unsaved work in another step', () => {
        let state = reducer(undefined, reconcileServer({ revision: 1, values: values() }));
        state = reducer(state, fieldsChanged({ institution_name: 'New name', has_requested_demo: true }));
        state = reducer(
            state,
            stepSaved({
                revision: 2,
                values: { ...values(), institution_name: 'New name' },
                fields: ['institution_name'],
            }),
        );
        expect(state.draft?.revision).toBe(2);
        expect(state.draft?.values.has_requested_demo).toBe(true);
        expect(state.draft?.dirty).toEqual(['has_requested_demo']);
    });

    it('adopts newer saved state when there are no unsent edits', () => {
        let state = reducer(undefined, reconcileServer({ revision: 1, values: values() }));
        state = reducer(
            state,
            reconcileServer({ revision: 2, values: { ...values(), institution_name: 'Saved elsewhere' } }),
        );
        expect(state.draft?.values.institution_name).toBe('Saved elsewhere');
        expect(state.conflict).toBe(false);
    });

    it('clears all draft content after completion or logout', () => {
        const state = reducer(undefined, reconcileServer({ revision: 2, values: values() }));
        expect(reducer(state, clearDraft())).toEqual({ draft: null, conflict: false });
    });

    it('does not replace a newer draft with a stale browser history page', () => {
        let state = reducer(undefined, reconcileServer({ revision: 3, values: values() }));
        state = reducer(state, reconcileServer({ revision: 1, values: values() }));
        expect(state.draft?.revision).toBe(3);
        expect(state.conflict).toBe(true);
    });
});
