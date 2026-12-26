import { Form, Head, router } from '@inertiajs/react';
import type { Page } from '@inertiajs/core';
import { useEffect, useRef, useState } from 'react';
import Button from '../../components/ui/Button';
import { InputText } from 'primereact/inputtext';
import OnboardingLayout from '../../layouts/OnboardingLayout';
import { useAppDispatch, useAppSelector } from '../../store';
import { useDraftReady } from '../../store/Provider';
import { fieldsChanged, reconcileServer, reloadSaved, stepSaved } from '../../store/applicationSlice';
import {
    applicationValues,
    type ApplicationPageProps,
    type ApplicationRecord,
    type ApplicationValues,
} from '../../types/application';

const steps = [
    { title: 'Business details', description: 'Add your business contact details.' },
    { title: 'Business setup', description: 'Tell us how your business operates.' },
    { title: 'Choose a plan', description: 'Select a plan and review your details.' },
];
const businessFields: (keyof ApplicationValues)[] = [
    'institution_name',
    'institution_email',
    'institution_primary_phone',
    'institution_secondary_phone',
];
const operationsFields: (keyof ApplicationValues)[] = [
    'business_type',
    'institution_number_of_employees',
    'common_payment_option_used',
    'has_requested_demo',
];
const businessTypes = [
    { name: 'Hotel Industry', label: 'Hotel & hospitality', icon: 'pi-building' },
    { name: 'Wines and Spirits', label: 'Wines & spirits', icon: 'pi-box' },
    { name: 'Carwash', label: 'Car wash', icon: 'pi-car' },
    { name: 'Other', label: 'Retail & other', icon: 'pi-shopping-bag' },
];

export default function Show({ auth, application, plans, contact }: ApplicationPageProps) {
    const dispatch = useAppDispatch();
    const ready = useDraftReady(String(auth.user.id));
    const draft = useAppSelector((state) => state.draft);
    const conflict = useAppSelector((state) => state.conflict);
    const [step, setStep] = useState(() => Math.min(3, (application?.completed_step ?? 0) + 1));
    const [message, setMessage] = useState('');
    const [saving, setSaving] = useState(false);
    const [saved, setSaved] = useState(false);
    const [direction, setDirection] = useState<'initial' | 'forward' | 'backward'>('initial');
    const [justCompleted, setJustCompleted] = useState<number | null>(null);
    const heading = useRef<HTMLHeadingElement>(null);
    const previousStep = useRef(step);
    const unlocked = Math.min(3, (application?.completed_step ?? 0) + 1);
    const values = draft?.values;
    const moveTo = (target: number) => {
        if (target === step) return;
        setDirection(target > step ? 'forward' : 'backward');
        setStep(target);
    };

    useEffect(() => {
        if (ready)
            dispatch(
                reconcileServer({
                    revision: application?.revision ?? 0,
                    values: applicationValues(application, contact),
                }),
            );
    }, [ready, application, contact, dispatch]);

    useEffect(() => {
        if (previousStep.current !== step) {
            previousStep.current = step;
            heading.current?.focus();
        }
    }, [step]);

    const change = (patch: Partial<ApplicationValues>) => {
        dispatch(fieldsChanged(patch));
        setSaved(false);
        setMessage('');
    };
    const dirtyBefore = (target: number) =>
        draft?.dirty.some(
            (field) =>
                (target > 1 && businessFields.includes(field)) || (target > 2 && operationsFields.includes(field)),
        );
    const navigate = (target: number) => {
        if (saving || target > unlocked) return;
        if (target > step && dirtyBefore(target)) {
            setMessage('Save your changes with Continue before moving ahead.');
            return;
        }
        moveTo(target);
        setMessage('');
    };
    const reload = () =>
        router.reload({
            onSuccess: (page) => {
                const record = page.props.application as ApplicationRecord | null;
                dispatch(reloadSaved({ revision: record?.revision ?? 0, values: applicationValues(record, contact) }));
                moveTo(Math.min(3, (record?.completed_step ?? 0) + 1));
                setMessage('Your latest saved application is ready.');
            },
        });
    const success = (page: Page) => {
        if (step === 3) return;
        const record = page.props.application as ApplicationRecord;
        dispatch(
            stepSaved({
                revision: record.revision,
                values: applicationValues(record, contact),
                fields: step === 1 ? businessFields : operationsFields,
            }),
        );
        setSaved(true);
        setJustCompleted(step);
        moveTo(Math.min(3, step + 1));
        setMessage('');
    };
    const selected = plans.find((plan) => String(plan.id) === values?.plans_id);
    const price = (value: number, currency = 'KES') =>
        new Intl.NumberFormat('en-KE', { style: 'currency', currency, maximumFractionDigits: 0 }).format(value);

    return (
        <OnboardingLayout name={auth.user.name}>
            <Head title="Business application — Loki POS" />
            <div className="onboard-workspace">
                <nav aria-label="Application steps">
                    <ol className="onboard-steps" aria-label="Application progress">
                        {steps.map((item, index) => (
                            <li key={item.title}>
                                <button
                                    type="button"
                                    aria-current={step === index + 1 ? 'step' : undefined}
                                    disabled={index + 1 > unlocked || saving || !ready}
                                    onClick={() => navigate(index + 1)}
                                    className={
                                        step === index + 1 ? 'is-current' : index + 1 < unlocked ? 'is-done' : ''
                                    }
                                    aria-label={`Step ${index + 1}: ${item.title}`}
                                    data-completed-now={justCompleted === index + 1 ? 'true' : undefined}
                                >
                                    <span className="onboard-step-number">
                                        {index + 1 < unlocked ? (
                                            <i className="pi pi-check onboard-step-check" aria-hidden="true" />
                                        ) : (
                                            index + 1
                                        )}
                                    </span>
                                    <span>{item.title}</span>
                                    {index + 1 > unlocked && (
                                        <i className="pi pi-lock onboard-step-lock" aria-label="Locked" />
                                    )}
                                </button>
                            </li>
                        ))}
                    </ol>
                </nav>
                <section className="onboard-panel" aria-labelledby="step-title" aria-busy={saving}>
                    <div className="onboard-panel-top">
                        <span className="onboard-save-state" role="status">
                            {(saving || saved || Boolean(draft?.dirty.length)) && (
                                <i
                                    className={`pi ${saving ? 'pi-spin pi-spinner' : saved ? 'pi-check-circle' : 'pi-cloud'}`}
                                    aria-hidden="true"
                                />
                            )}
                            {saving ? 'Saving…' : saved ? 'Saved' : draft?.dirty.length ? 'Unsaved changes' : ''}
                        </span>
                    </div>
                    <div
                        className="onboard-progress"
                        role="progressbar"
                        aria-label="Completed application steps"
                        aria-valuemin={0}
                        aria-valuemax={3}
                        aria-valuenow={application?.completed_step ?? 0}
                    >
                        <span style={{ width: `${((application?.completed_step ?? 0) / 3) * 100}%` }} />
                    </div>
                    <div className="onboard-step-content" key={step} data-direction={direction}>
                        <h1 id="step-title" tabIndex={-1} ref={heading}>
                            {steps[step - 1].title}
                        </h1>
                        <p className="onboard-intro">{steps[step - 1].description}</p>
                        {!ready || !values ? (
                            <div className="onboard-loading" role="status">
                                <i className="pi pi-spin pi-spinner" aria-hidden="true" /> Getting your workspace ready…
                            </div>
                        ) : (
                            <>
                                {conflict && (
                                    <div className="onboard-notice" role="alert">
                                        There’s a newer saved version of this application.{' '}
                                        <Button variant="secondary" onClick={reload}>
                                            Reload saved version
                                        </Button>
                                        <small>Reloading replaces the unsaved edits on this device.</small>
                                    </div>
                                )}
                                <Form
                                    key={step}
                                    action={step === 3 ? '/applications/submissions' : `/applications/steps/${step}`}
                                    method={step === 3 ? 'post' : 'put'}
                                    transform={() =>
                                        step === 1
                                            ? {
                                                  revision: draft.revision,
                                                  ...Object.fromEntries(
                                                      businessFields.map((key) => [key, values[key]]),
                                                  ),
                                              }
                                            : step === 2
                                              ? {
                                                    revision: draft.revision,
                                                    ...Object.fromEntries(
                                                        operationsFields.map((key) => [key, values[key]]),
                                                    ),
                                                }
                                              : { revision: draft.revision, plans_id: values.plans_id }
                                    }
                                    onStart={() => {
                                        setSaving(true);
                                        setMessage('');
                                    }}
                                    onFinish={() => setSaving(false)}
                                    onSuccess={success}
                                    onError={() =>
                                        requestAnimationFrame(() =>
                                            document.querySelector<HTMLElement>('[aria-invalid="true"]')?.focus(),
                                        )
                                    }
                                    onNetworkError={() => {
                                        setMessage(
                                            'We couldn’t connect. Your edits are still here — please try again.',
                                        );
                                        return false;
                                    }}
                                    onHttpException={() => {
                                        setMessage(
                                            'We couldn’t save that just now. Your edits are safe here. Please try again.',
                                        );
                                        return false;
                                    }}
                                >
                                    {({ errors, processing }) => (
                                        <>
                                            {['revision', 'step', 'application'].map(
                                                (key) =>
                                                    errors[key] && (
                                                        <div key={key} className="onboard-notice" role="alert">
                                                            {errors[key]}
                                                            {key === 'revision' && (
                                                                <Button variant="secondary" onClick={reload}>
                                                                    Reload saved version
                                                                </Button>
                                                            )}
                                                        </div>
                                                    ),
                                            )}
                                            {step === 1 && (
                                                <div className="onboard-fields">
                                                    {(
                                                        [
                                                            [
                                                                'institution_name',
                                                                'Business name',
                                                                'e.g. The Corner Shop',
                                                                'text',
                                                                'organization',
                                                            ],
                                                            [
                                                                'institution_email',
                                                                'Business email',
                                                                'hello@yourbusiness.com',
                                                                'email',
                                                                'email',
                                                            ],
                                                            [
                                                                'institution_primary_phone',
                                                                'Primary phone',
                                                                '+254 712 345 678',
                                                                'tel',
                                                                'tel',
                                                            ],
                                                            [
                                                                'institution_secondary_phone',
                                                                'Another phone',
                                                                'A backup number, if you have one',
                                                                'tel',
                                                                'off',
                                                            ],
                                                        ] as const
                                                    ).map(([key, label, placeholder, type, autoComplete]) => (
                                                        <div className="onboard-field" key={key}>
                                                            <label htmlFor={key}>
                                                                {label}
                                                                {key === 'institution_secondary_phone' && (
                                                                    <span>Optional</span>
                                                                )}
                                                            </label>
                                                            <InputText
                                                                id={key}
                                                                name={key}
                                                                value={values[key]}
                                                                onChange={(event) =>
                                                                    change({ [key]: event.target.value })
                                                                }
                                                                placeholder={placeholder}
                                                                type={type}
                                                                autoComplete={autoComplete}
                                                                maxLength={255}
                                                                required={key !== 'institution_secondary_phone'}
                                                                invalid={Boolean(errors[key])}
                                                                aria-invalid={Boolean(errors[key])}
                                                                aria-describedby={
                                                                    errors[key] ? `${key}-error` : undefined
                                                                }
                                                                disabled={processing}
                                                            />
                                                            {errors[key] && (
                                                                <small
                                                                    className="onboard-field-error"
                                                                    id={`${key}-error`}
                                                                >
                                                                    {errors[key]}
                                                                </small>
                                                            )}
                                                        </div>
                                                    ))}
                                                </div>
                                            )}
                                            {step === 2 && (
                                                <div className="onboard-fields">
                                                    <fieldset className="onboard-choice-group">
                                                        <legend>What kind of business is it?</legend>
                                                        <div className="onboard-business-types">
                                                            {businessTypes.map((type) => (
                                                                <label
                                                                    key={type.name}
                                                                    className={`onboard-choice ${values.business_type === type.name ? 'is-selected' : ''}`}
                                                                >
                                                                    <input
                                                                        type="radio"
                                                                        name="business_type"
                                                                        value={type.name}
                                                                        required
                                                                        checked={values.business_type === type.name}
                                                                        onChange={() =>
                                                                            change({ business_type: type.name })
                                                                        }
                                                                        disabled={processing}
                                                                    />
                                                                    <i
                                                                        className={`pi ${type.icon}`}
                                                                        aria-hidden="true"
                                                                    />
                                                                    <span>{type.label}</span>
                                                                    <i
                                                                        className="pi pi-check-circle choice-check"
                                                                        aria-hidden="true"
                                                                    />
                                                                </label>
                                                            ))}
                                                        </div>
                                                        {errors.business_type && (
                                                            <small className="onboard-field-error" role="alert">
                                                                {errors.business_type}
                                                            </small>
                                                        )}
                                                    </fieldset>
                                                    <div className="onboard-field-row">
                                                        <div className="onboard-field">
                                                            <label htmlFor="employees">How many employees?</label>
                                                            <InputText
                                                                id="employees"
                                                                name="institution_number_of_employees"
                                                                type="number"
                                                                inputMode="numeric"
                                                                min={0}
                                                                max={32767}
                                                                step={1}
                                                                required
                                                                value={values.institution_number_of_employees}
                                                                onChange={(event) =>
                                                                    change({
                                                                        institution_number_of_employees:
                                                                            event.target.value,
                                                                    })
                                                                }
                                                                invalid={Boolean(
                                                                    errors.institution_number_of_employees,
                                                                )}
                                                                aria-invalid={Boolean(
                                                                    errors.institution_number_of_employees,
                                                                )}
                                                                disabled={processing}
                                                            />
                                                            <small>Just you? Enter 0.</small>
                                                            {errors.institution_number_of_employees && (
                                                                <small className="onboard-field-error">
                                                                    {errors.institution_number_of_employees}
                                                                </small>
                                                            )}
                                                        </div>
                                                        <div className="onboard-field">
                                                            <label htmlFor="payment">Usual payment method</label>
                                                            <select
                                                                id="payment"
                                                                name="common_payment_option_used"
                                                                value={values.common_payment_option_used}
                                                                onChange={(event) =>
                                                                    change({
                                                                        common_payment_option_used: event.target.value,
                                                                    })
                                                                }
                                                                disabled={processing}
                                                                aria-invalid={Boolean(
                                                                    errors.common_payment_option_used,
                                                                )}
                                                            >
                                                                {['Mpesa', 'Cash', 'Card', 'Bank Transfer'].map(
                                                                    (method) => (
                                                                        <option key={method} value={method}>
                                                                            {method === 'Mpesa' ? 'M-Pesa' : method}
                                                                        </option>
                                                                    ),
                                                                )}
                                                            </select>
                                                            {errors.common_payment_option_used && (
                                                                <small className="onboard-field-error">
                                                                    {errors.common_payment_option_used}
                                                                </small>
                                                            )}
                                                        </div>
                                                    </div>
                                                    <label className="onboard-demo">
                                                        <span className="onboard-demo-icon">
                                                            <i className="pi pi-play-circle" aria-hidden="true" />
                                                        </span>
                                                        <span>
                                                            <span>Request a demo</span>
                                                        </span>
                                                        <input
                                                            type="checkbox"
                                                            name="has_requested_demo"
                                                            checked={values.has_requested_demo}
                                                            onChange={(event) =>
                                                                change({ has_requested_demo: event.target.checked })
                                                            }
                                                            disabled={processing}
                                                        />
                                                    </label>
                                                </div>
                                            )}
                                            {step === 3 && (
                                                <>
                                                    {plans.length === 0 ? (
                                                        <div className="onboard-empty" role="status">
                                                            <i className="pi pi-box" aria-hidden="true" />
                                                            <h3>Our plans are getting ready.</h3>
                                                            <p>Your progress is saved. Check back in a little while.</p>
                                                            <Button
                                                                type="button"
                                                                label="Check again"
                                                                variant="secondary"
                                                                onClick={() => router.reload({ only: ['plans'] })}
                                                            />
                                                        </div>
                                                    ) : (
                                                        <fieldset className="onboard-plan-group">
                                                            <legend className="onboard-sr-only">
                                                                Choose your plan
                                                            </legend>
                                                            <div className="onboard-plans">
                                                                {plans.map((plan) => (
                                                                    <label
                                                                        key={plan.id}
                                                                        className={`onboard-plan ${values.plans_id === String(plan.id) ? 'is-selected' : ''}`}
                                                                    >
                                                                        <input
                                                                            type="radio"
                                                                            name="plans_id"
                                                                            value={String(plan.id)}
                                                                            checked={
                                                                                values.plans_id === String(plan.id)
                                                                            }
                                                                            onChange={() =>
                                                                                change({ plans_id: String(plan.id) })
                                                                            }
                                                                            required
                                                                            disabled={processing}
                                                                        />
                                                                        <div className="onboard-plan-top">
                                                                            <strong>{plan.name}</strong>
                                                                            <i
                                                                                className={`pi ${values.plans_id === String(plan.id) ? 'pi-check-circle' : 'pi-circle'}`}
                                                                                aria-hidden="true"
                                                                            />
                                                                        </div>
                                                                        <div className="onboard-plan-price">
                                                                            {plan.annualListPrice === null ||
                                                                            plan.annualListPrice === 0
                                                                                ? 'Free'
                                                                                : plan.annualPayable === null
                                                                                  ? 'Contact us'
                                                                                  : price(
                                                                                        plan.annualPayable,
                                                                                        plan.currency,
                                                                                    )}
                                                                        </div>
                                                                        <p>
                                                                            {plan.annualListPrice === null ||
                                                                            plan.annualListPrice === 0
                                                                                ? 'For your first two months'
                                                                                : 'Per year, paid upfront'}
                                                                        </p>
                                                                        {plan.discountPercentage > 0 &&
                                                                            plan.annualListPrice !== null && (
                                                                                <span className="onboard-discount">
                                                                                    <s>
                                                                                        {price(
                                                                                            plan.annualListPrice,
                                                                                            plan.currency,
                                                                                        )}
                                                                                    </s>{' '}
                                                                                    Save {plan.discountPercentage}%
                                                                                </span>
                                                                            )}
                                                                        <ul>
                                                                            {plan.inclusions
                                                                                .slice(0, 3)
                                                                                .map((feature) => (
                                                                                    <li key={feature}>
                                                                                        <i
                                                                                            className="pi pi-check"
                                                                                            aria-hidden="true"
                                                                                        />
                                                                                        {feature}
                                                                                    </li>
                                                                                ))}
                                                                        </ul>
                                                                    </label>
                                                                ))}
                                                            </div>
                                                        </fieldset>
                                                    )}
                                                    {errors.plans_id && (
                                                        <p className="onboard-field-error" role="alert">
                                                            {errors.plans_id}
                                                        </p>
                                                    )}
                                                    {selected && (
                                                        <details className="onboard-plan-details">
                                                            <summary>Everything in {selected.name}</summary>
                                                            <p>{selected.description}</p>
                                                            <ul>
                                                                {selected.inclusions.map((item) => (
                                                                    <li key={item}>{item}</li>
                                                                ))}
                                                            </ul>
                                                            {selected.exclusions.length > 0 && (
                                                                <>
                                                                    <strong>Not included</strong>
                                                                    <ul>
                                                                        {selected.exclusions.map((item) => (
                                                                            <li key={item}>{item}</li>
                                                                        ))}
                                                                    </ul>
                                                                </>
                                                            )}
                                                        </details>
                                                    )}
                                                    <section className="onboard-review" aria-labelledby="review-title">
                                                        <div>
                                                            <h2 id="review-title">Review</h2>
                                                            <span>No payment is taken here.</span>
                                                        </div>
                                                        <dl>
                                                            <div>
                                                                <dt>Business</dt>
                                                                <dd>
                                                                    {application?.institution_name}
                                                                    <Button
                                                                        variant="secondary"
                                                                        onClick={() => navigate(1)}
                                                                    >
                                                                        Edit
                                                                        <span className="onboard-sr-only">
                                                                            {' '}
                                                                            business details
                                                                        </span>
                                                                    </Button>
                                                                </dd>
                                                            </div>
                                                            <div>
                                                                <dt>Contact</dt>
                                                                <dd>
                                                                    {application?.institution_email}
                                                                    <br />
                                                                    {application?.institution_primary_phone}
                                                                </dd>
                                                            </div>
                                                            <div>
                                                                <dt>Your setup</dt>
                                                                <dd>
                                                                    {application?.business_type} ·{' '}
                                                                    {application?.institution_number_of_employees}{' '}
                                                                    employees
                                                                    <Button
                                                                        variant="secondary"
                                                                        onClick={() => navigate(2)}
                                                                    >
                                                                        Edit
                                                                        <span className="onboard-sr-only">
                                                                            {' '}
                                                                            business preferences
                                                                        </span>
                                                                    </Button>
                                                                </dd>
                                                            </div>
                                                            <div>
                                                                <dt>Payments / demo</dt>
                                                                <dd>
                                                                    {application?.common_payment_option_used} ·{' '}
                                                                    {application?.has_requested_demo
                                                                        ? 'Demo requested'
                                                                        : 'No demo requested'}
                                                                </dd>
                                                            </div>
                                                            <div>
                                                                <dt>Selected plan</dt>
                                                                <dd>{selected?.name ?? 'Choose a plan above'}</dd>
                                                            </div>
                                                        </dl>
                                                    </section>
                                                    {dirtyBefore(3) && (
                                                        <div className="onboard-notice" role="alert">
                                                            You have unsaved changes in an earlier step. Go back and
                                                            save them before submitting.
                                                        </div>
                                                    )}
                                                </>
                                            )}
                                            {message && (
                                                <p className="onboard-notice" role="status">
                                                    {message}
                                                </p>
                                            )}
                                            <div className="onboard-actions">
                                                {step > 1 ? (
                                                    <Button
                                                        type="button"
                                                        label="Back"
                                                        icon="pi pi-arrow-left"
                                                        variant="secondary"
                                                        onClick={() => navigate(step - 1)}
                                                        disabled={processing}
                                                    />
                                                ) : null}
                                                <Button
                                                    type="submit"
                                                    label={step === 3 ? 'Submit application' : 'Save & continue'}
                                                    icon={step === 3 ? 'pi pi-check' : 'pi pi-arrow-right'}
                                                    iconPos="right"
                                                    loading={processing}
                                                    disabled={
                                                        conflict ||
                                                        (step === 3 && (!selected || Boolean(dirtyBefore(3))))
                                                    }
                                                />
                                            </div>
                                        </>
                                    )}
                                </Form>
                            </>
                        )}
                    </div>
                </section>
            </div>
        </OnboardingLayout>
    );
}
