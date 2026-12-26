import { createSlice, type PayloadAction } from '@reduxjs/toolkit';
import type { ApplicationValues } from '../types/application';

interface Draft {
    revision: number;
    values: ApplicationValues;
    dirty: (keyof ApplicationValues)[];
}

export interface ApplicationState {
    draft: Draft | null;
    conflict: boolean;
}

const initialState: ApplicationState = { draft: null, conflict: false };
type ServerDraft = { revision: number; values: ApplicationValues };

export const applicationSlice = createSlice({
    name: 'application',
    initialState,
    reducers: {
        reconcileServer(state, { payload }: PayloadAction<ServerDraft>) {
            if (!state.draft || (state.draft.revision < payload.revision && state.draft.dirty.length === 0)) {
                state.draft = { ...payload, dirty: [] };
                state.conflict = false;
            } else if (state.draft.revision !== payload.revision) {
                state.conflict = true;
            }
        },
        fieldsChanged(state, { payload }: PayloadAction<Partial<ApplicationValues>>) {
            if (!state.draft) return;
            Object.assign(state.draft.values, payload);
            for (const key of Object.keys(payload) as (keyof ApplicationValues)[]) {
                if (!state.draft.dirty.includes(key)) state.draft.dirty.push(key);
            }
        },
        stepSaved(state, { payload }: PayloadAction<ServerDraft & { fields: (keyof ApplicationValues)[] }>) {
            if (!state.draft) return;
            const unsaved = Object.fromEntries(
                state.draft.dirty
                    .filter((key) => !payload.fields.includes(key))
                    .map((key) => [key, state.draft!.values[key]]),
            );
            state.draft = {
                revision: payload.revision,
                values: { ...payload.values, ...unsaved },
                dirty: state.draft.dirty.filter((key) => !payload.fields.includes(key)),
            };
            state.conflict = false;
        },
        reloadSaved(_state, { payload }: PayloadAction<ServerDraft>) {
            return { draft: { ...payload, dirty: [] }, conflict: false };
        },
        clearDraft() {
            return initialState;
        },
    },
});

export const { reconcileServer, fieldsChanged, stepSaved, reloadSaved, clearDraft } = applicationSlice.actions;
export default applicationSlice.reducer;
