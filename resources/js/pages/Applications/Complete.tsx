import { Head } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import Button from '../../components/ui/Button';
import ActionLink from '../../components/ui/ActionLink';
import { PURGE } from 'redux-persist';
import OnboardingLayout from '../../layouts/OnboardingLayout';
import { useAppDispatch } from '../../store';
import { clearDraft } from '../../store/applicationSlice';
import { useDraftReady } from '../../store/Provider';
import type { ApplicationRecord } from '../../types/application';
import type { AuthUser } from '../../types/auth';

export default function Complete({ application, auth }: { application: ApplicationRecord; auth: { user: AuthUser } }) {
    const dispatch = useAppDispatch();
    const ready = useDraftReady(String(auth.user.id));
    const [copyStatus, setCopyStatus] = useState('');
    useEffect(() => {
        if (!ready) return;
        dispatch(clearDraft());
        dispatch({ type: PURGE, result: () => undefined });
    }, [dispatch, ready]);
    const copy = async () => {
        try {
            await navigator.clipboard.writeText(application.application_ref);
            setCopyStatus('Copied!');
        } catch {
            setCopyStatus('Select and copy the reference below.');
        }
    };
    return (
        <OnboardingLayout name={auth.user.name}>
            <Head title="Application submitted — Loki POS" />
            <section className="onboard-complete" aria-labelledby="complete-title">
                <div className="onboard-success-icon" aria-hidden="true">
                    <svg viewBox="0 0 32 32" fill="none">
                        <path d="m8 16 5 5L24 10" />
                    </svg>
                </div>
                <h1 id="complete-title">Application submitted</h1>
                <p>{application.institution_name} has been saved successfully.</p>
                <div className="onboard-complete-summary">
                    <span>Your application reference</span>
                    <div>
                        <code>{application.application_ref}</code>
                        <Button
                            type="button"
                            variant="secondary"
                            iconOnly
                            icon="pi pi-copy"
                            aria-label="Copy application reference"
                            onClick={() => {
                                void copy();
                            }}
                        />
                    </div>
                    <small role="status">{copyStatus}</small>
                    <hr />
                    <dl>
                        <div>
                            <dt>Selected plan</dt>
                            <dd>{application.plan?.name ?? 'Your selected plan'}</dd>
                        </div>
                        <div>
                            <dt>Demo</dt>
                            <dd>{application.has_requested_demo ? 'Requested' : 'Not requested'}</dd>
                        </div>
                    </dl>
                </div>
                <ActionLink href="/">
                    Back to Loki POS <i className="pi pi-arrow-right" aria-hidden="true" />
                </ActionLink>
                <p className="onboard-payment-note">No payment has been taken.</p>
            </section>
        </OnboardingLayout>
    );
}
