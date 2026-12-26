import { Form, Head, Link, useForm } from '@inertiajs/react';
import { ThemeToggle } from '../../components/ThemeProvider';
import '../../styles/admin.css';

export default function Invitation({
    business_name,
    invitation,
    token,
    auth,
}: {
    business_name: string;
    invitation: { email: string };
    token: string;
    auth: { user?: { name: string; email: string } | null };
}) {
    const form = useForm({ name: '', phone: '', password: '', password_confirmation: '' });
    const matches = !auth.user || auth.user.email.toLowerCase() === invitation.email.toLowerCase();
    return (
        <div className="pos-admin workspace-invitation-page">
            <Head title="Join your team · LokiPOS">
                <meta name="robots" content="noindex, nofollow" />
                <meta name="referrer" content="no-referrer" />
            </Head>
            <div className="workspace-invitation-card">
                <div className="workspace-invitation-brand">
                    <img src="/loki-logo.png" alt="Loki" width="110" />
                    <ThemeToggle />
                </div>
                <span className="admin-eyebrow">YOU'RE INVITED</span>
                <h1>Join {business_name}</h1>
                <p className="admin-help">
                    This invitation is for <strong>{invitation.email}</strong>. Joining gives you the roles and branch
                    access assigned by this business.
                </p>
                {!matches ? (
                    <>
                        <p role="alert">Sign out and open this invitation using the invited account.</p>
                        <Form action="/logout" method="post">
                            <button type="submit" className="admin-button">
                                Sign out
                            </button>
                        </Form>
                    </>
                ) : (
                    <form
                        className="workspace-form"
                        onSubmit={(event) => {
                            event.preventDefault();
                            form.post(`/invitations/${token}/acceptance`);
                        }}
                    >
                        {!auth.user && (
                            <>
                                <p className="admin-help">
                                    Already have an account?{' '}
                                    <Link href="/login" className="admin-text-link">
                                        Sign in first
                                    </Link>
                                </p>
                                {[
                                    ['name', 'Your name', 'text'],
                                    ['phone', 'Phone number', 'tel'],
                                    ['password', 'Password', 'password'],
                                    ['password_confirmation', 'Confirm password', 'password'],
                                ].map(([key, label, type]) => (
                                    <label className="admin-field" key={key}>
                                        <span>{label}</span>
                                        <input
                                            required
                                            type={type}
                                            autoComplete={
                                                type === 'password' ? 'new-password' : key === 'name' ? 'name' : 'tel'
                                            }
                                            value={form.data[key as keyof typeof form.data]}
                                            onChange={(event) =>
                                                form.setData(key as keyof typeof form.data, event.target.value)
                                            }
                                        />
                                    </label>
                                ))}
                            </>
                        )}
                        {Object.entries(form.errors).map(([key, error]) => (
                            <p role="alert" className="workspace-error" key={key}>
                                {error}
                            </p>
                        ))}
                        <button className="admin-button" type="submit" disabled={form.processing}>
                            {form.processing ? 'Joining…' : 'Accept invitation'}
                        </button>
                    </form>
                )}
            </div>
        </div>
    );
}
