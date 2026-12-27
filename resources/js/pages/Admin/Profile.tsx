import { useForm } from '@inertiajs/react';
import { useState, type FormEvent } from 'react';
import AdminLayout from '../../layouts/AdminLayout';
import type { Workspace } from '../../types/workspace';

type ProfileDetails = { id: string; name: string; email: string; phone_number: string; created_at: string };
type Props = { profile: ProfileDetails; can_edit_profile: boolean; workspace?: Workspace; status?: string };

export default function Profile(props: Props) {
    return (
        <ProfileDetailsPage
            key={`${props.profile.id}:${props.profile.name}:${props.profile.phone_number}:${props.workspace?.business.id ?? 'none'}:${props.can_edit_profile}`}
            {...props}
        />
    );
}

function ProfileDetailsPage({ profile, can_edit_profile: canEdit, workspace, status }: Props) {
    const [editing, setEditing] = useState(false);
    const form = useForm({ name: profile.name, phone_number: profile.phone_number });
    const initials = profile.name
        .trim()
        .split(/\s+/)
        .slice(0, 2)
        .map((part) => part[0])
        .join('');
    function submit(event: FormEvent) {
        event.preventDefault();
        if (!canEdit || !workspace || form.processing) return;
        form.put(`/businesses/${workspace.business.id}/profile`, {
            preserveScroll: true,
            onSuccess: () => setEditing(false),
        });
    }
    return (
        <AdminLayout title="My profile" subtitle="Your personal account details, in one place.">
            {status && (
                <p className="admin-notice" role="status">
                    {status}
                </p>
            )}
            <div className="profile-layout">
                <section className="admin-panel profile-identity" aria-label="Account summary">
                    <span className="profile-avatar" aria-hidden="true">
                        {initials}
                    </span>
                    <h2>{profile.name}</h2>
                    <p>{profile.email}</p>
                    <span className="profile-context">
                        <i className="pi pi-user" aria-hidden="true" />
                        Personal account
                    </span>
                    <div className="profile-joined">
                        <span className="admin-eyebrow">MEMBER SINCE</span>
                        <time dateTime={profile.created_at}>{profile.created_at.slice(0, 10)}</time>
                    </div>
                </section>
                <section className="admin-panel profile-details" aria-labelledby="profile-details-title">
                    <div className="admin-panel-heading">
                        <div>
                            <span className="admin-eyebrow">A LITTLE ABOUT YOU</span>
                            <h2 id="profile-details-title">Personal details</h2>
                        </div>
                        {canEdit && !editing && (
                            <button
                                type="button"
                                className="admin-button admin-button-secondary"
                                onClick={() => {
                                    form.clearErrors();
                                    setEditing(true);
                                }}
                            >
                                <i className="pi pi-pencil" aria-hidden="true" />
                                Edit profile
                            </button>
                        )}
                    </div>
                    <div className={`profile-access-note${canEdit ? ' is-editable' : ''}`}>
                        <i className={`pi pi-${canEdit ? 'shield' : 'lock'}`} aria-hidden="true" />
                        <p>
                            {canEdit
                                ? `You can edit your name and phone number as an authorized owner of ${workspace?.business.name}. These personal details are shared across your workspaces.`
                                : 'Your profile is read-only. Editing requires ownership of the selected business and the special profile-edit permission.'}
                        </p>
                    </div>
                    {editing && canEdit ? (
                        <form className="workspace-form profile-form" onSubmit={submit}>
                            <label className="admin-field">
                                <span>Name</span>
                                <input
                                    name="name"
                                    autoComplete="name"
                                    required
                                    maxLength={255}
                                    value={form.data.name}
                                    aria-invalid={Boolean(form.errors.name)}
                                    aria-describedby={form.errors.name ? 'profile-name-error' : undefined}
                                    onChange={(event) => form.setData('name', event.target.value)}
                                />
                            </label>
                            {form.errors.name && (
                                <p id="profile-name-error" className="workspace-error" role="alert">
                                    {form.errors.name}
                                </p>
                            )}
                            <label className="admin-field">
                                <span>Phone number</span>
                                <input
                                    name="phone_number"
                                    type="tel"
                                    autoComplete="tel"
                                    required
                                    maxLength={255}
                                    value={form.data.phone_number}
                                    aria-invalid={Boolean(form.errors.phone_number)}
                                    aria-describedby={form.errors.phone_number ? 'profile-phone-error' : undefined}
                                    onChange={(event) => form.setData('phone_number', event.target.value)}
                                />
                            </label>
                            {form.errors.phone_number && (
                                <p id="profile-phone-error" className="workspace-error" role="alert">
                                    {form.errors.phone_number}
                                </p>
                            )}
                            <div className="profile-email-readonly">
                                <span>Login email</span>
                                <strong>{profile.email}</strong>
                                <small>Your login email is read-only.</small>
                            </div>
                            {Object.entries(form.errors)
                                .filter(([field]) => field !== 'name' && field !== 'phone_number')
                                .map(([field, message]) => (
                                    <p key={field} className="workspace-error" role="alert">
                                        {message}
                                    </p>
                                ))}
                            <div className="profile-form-actions">
                                <button
                                    type="button"
                                    className="admin-button admin-button-secondary"
                                    disabled={form.processing}
                                    onClick={() => {
                                        form.reset();
                                        form.clearErrors();
                                        setEditing(false);
                                    }}
                                >
                                    Cancel
                                </button>
                                <button type="submit" className="admin-button" disabled={form.processing}>
                                    {form.processing ? 'Saving…' : 'Save changes'}
                                    <i className="pi pi-check" aria-hidden="true" />
                                </button>
                            </div>
                        </form>
                    ) : (
                        <dl className="profile-detail-list">
                            <div>
                                <dt>Name</dt>
                                <dd>{profile.name}</dd>
                            </div>
                            <div>
                                <dt>
                                    Login email <i className="pi pi-lock" aria-label="Read-only" />
                                </dt>
                                <dd>
                                    {profile.email}
                                    <small>Used to sign in to your account.</small>
                                </dd>
                            </div>
                            <div>
                                <dt>Phone number</dt>
                                <dd>{profile.phone_number || 'Not provided'}</dd>
                            </div>
                        </dl>
                    )}
                </section>
            </div>
        </AdminLayout>
    );
}
