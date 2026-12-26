import { Link, useForm } from '@inertiajs/react';
import AdminLayout from '../../layouts/AdminLayout';
import type { Business } from '../../types/workspace';

export default function Activation({
    application,
    businesses,
}: {
    application: { institution_name: string; is_application_complete: boolean } | null;
    businesses: Business[];
}) {
    const form = useForm({
        name: application?.institution_name ?? '',
        currency: 'KES',
        timezone: 'Africa/Nairobi',
        branch_name: 'Main Branch',
    });
    return (
        <AdminLayout
            title="Set up your workspace"
            subtitle="Create the business, initial branch and owner access for your team."
        >
            <section className="admin-panel workspace-settings-panel">
                <div className="admin-panel-heading">
                    <div>
                        <span className="admin-eyebrow">BUSINESS ACTIVATION</span>
                        <h2>Your business foundation</h2>
                    </div>
                </div>
                {businesses.length > 0 && (
                    <div className="workspace-form">
                        <h3>Your existing businesses</h3>
                        {businesses.map((business) => (
                            <Link
                                key={business.id}
                                className="admin-text-link"
                                href={`/businesses/${business.id}/access/staff`}
                            >
                                {business.name} →
                            </Link>
                        ))}
                    </div>
                )}
                {application?.is_application_complete ? (
                    <form
                        className="workspace-form"
                        onSubmit={(event) => {
                            event.preventDefault();
                            form.post('/business-activations');
                        }}
                    >
                        <label className="admin-field">
                            <span>Business name</span>
                            <input
                                required
                                value={form.data.name}
                                onChange={(event) => form.setData('name', event.target.value)}
                            />
                        </label>
                        <div className="admin-form-grid">
                            <label className="admin-field">
                                <span>Currency</span>
                                <select
                                    value={form.data.currency}
                                    onChange={(event) => form.setData('currency', event.target.value)}
                                >
                                    {['KES', 'USD', 'EUR', 'GBP', 'UGX', 'TZS'].map((currency) => (
                                        <option key={currency}>{currency}</option>
                                    ))}
                                </select>
                            </label>
                            <label className="admin-field">
                                <span>Timezone</span>
                                <input
                                    required
                                    value={form.data.timezone}
                                    onChange={(event) => form.setData('timezone', event.target.value)}
                                />
                            </label>
                        </div>
                        <label className="admin-field">
                            <span>Initial branch name</span>
                            <input
                                required
                                value={form.data.branch_name}
                                onChange={(event) => form.setData('branch_name', event.target.value)}
                            />
                        </label>
                        <p className="admin-help">
                            Activation creates an owner membership and a main stockroom. Your selected plan remains
                            provisional until its entitlement is verified.
                        </p>
                        {Object.entries(form.errors).map(([key, error]) => (
                            <p role="alert" className="workspace-error" key={key}>
                                {error}
                            </p>
                        ))}
                        <button className="admin-button" type="submit" disabled={form.processing}>
                            {form.processing ? 'Activating…' : 'Activate business'}
                        </button>
                    </form>
                ) : (
                    <div className="workspace-form">
                        <p>Complete your business application before creating a new business workspace.</p>
                        <Link href="/applications" className="admin-button">
                            Continue application
                        </Link>
                    </div>
                )}
            </section>
        </AdminLayout>
    );
}
