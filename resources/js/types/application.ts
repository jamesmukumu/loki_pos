import type { AuthUser } from './auth';

export interface ApplicationValues {
    institution_name: string;
    institution_email: string;
    institution_primary_phone: string;
    institution_secondary_phone: string;
    business_type: string;
    institution_number_of_employees: string;
    common_payment_option_used: string;
    has_requested_demo: boolean;
    plans_id: string;
}

export interface ApplicationRecord {
    id: number;
    institution_name: string;
    institution_email: string;
    institution_primary_phone: string;
    institution_secondary_phone: string | null;
    business_type: string;
    institution_number_of_employees: number;
    common_payment_option_used: string;
    has_requested_demo: boolean;
    plans_id: number | null;
    is_application_complete: boolean;
    completed_step: number;
    revision: number;
    application_ref: string;
    plan?: { name: string } | null;
}

export interface ApplicationPlan {
    id: number;
    name: string;
    description: string;
    inclusions: string[];
    exclusions: string[];
    currency: string;
    annualListPrice: number | null;
    annualPayable: number | null;
    discountPercentage: number;
}

export interface ApplicationPageProps {
    auth: { user: AuthUser };
    application: ApplicationRecord | null;
    plans: ApplicationPlan[];
    contact: { email: string; phone: string };
    [key: string]: unknown;
}

export function applicationValues(
    application: ApplicationRecord | null,
    contact: { email: string; phone: string },
): ApplicationValues {
    return {
        institution_name: application?.institution_name ?? '',
        institution_email: application?.institution_email ?? contact.email,
        institution_primary_phone: application?.institution_primary_phone ?? contact.phone,
        institution_secondary_phone: application?.institution_secondary_phone ?? '',
        business_type: application?.business_type ?? '',
        institution_number_of_employees: String(application?.institution_number_of_employees ?? 0),
        common_payment_option_used: application?.common_payment_option_used ?? 'Mpesa',
        has_requested_demo: application?.has_requested_demo ?? false,
        plans_id: application?.plans_id ? String(application.plans_id) : '',
    };
}
