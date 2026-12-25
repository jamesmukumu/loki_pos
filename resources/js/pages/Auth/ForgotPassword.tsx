import { Form, Link } from '@inertiajs/react';
import AuthLayout from '../../layouts/AuthLayout';
import { Field, StatusMessage, SubmitButton } from '../../components/auth/Fields';

export default function ForgotPassword() {
    return (
        <AuthLayout
            pageTitle="Forgot password"
            title="Forgot your password?"
            subtitle="Enter your email address and we’ll send you a password reset link."
            footer={
                <>
                    Remember your password? <Link href="/login">Back to login</Link>
                </>
            }
        >
            <StatusMessage />
            <Form action="/forgot-password" method="post" className="auth-form">
                {({ errors, processing }) => (
                    <>
                        <Field
                            label="Email"
                            name="email"
                            type="email"
                            autoComplete="email"
                            autoFocus
                            required
                            error={errors.email}
                        />
                        <SubmitButton processing={processing} pending="Sending link…">
                            Email password reset link
                        </SubmitButton>
                    </>
                )}
            </Form>
        </AuthLayout>
    );
}
