import { Form, Link } from '@inertiajs/react';
import AuthLayout from '../../layouts/AuthLayout';
import { Field, SubmitButton } from '../../components/auth/Fields';

interface Props {
    token: string;
    email: string;
}

export default function ResetPassword({ token, email }: Props) {
    return (
        <AuthLayout
            pageTitle="Reset password"
            title="Reset your password"
            subtitle="Choose a new password for your account."
            footer={
                <>
                    Remember your password? <Link href="/login">Back to login</Link>
                </>
            }
        >
            <Form
                action="/reset-password"
                method="post"
                className="auth-form"
                resetOnSuccess={['password', 'password_confirmation']}
                resetOnError={['password', 'password_confirmation']}
            >
                {({ errors, processing }) => (
                    <>
                        <input type="hidden" name="token" value={token} />
                        <Field
                            label="Email"
                            name="email"
                            type="email"
                            autoComplete="username"
                            value={email}
                            readOnly
                            error={errors.email}
                        />
                        {errors.token && (
                            <p className="auth-error" role="alert">
                                {errors.token}
                            </p>
                        )}
                        <Field
                            label="New password"
                            name="password"
                            type="password"
                            autoComplete="new-password"
                            autoFocus
                            required
                            minLength={8}
                            error={errors.password}
                        />
                        <Field
                            label="Confirm password"
                            name="password_confirmation"
                            type="password"
                            autoComplete="new-password"
                            required
                            minLength={8}
                            error={errors.password_confirmation}
                        />
                        <SubmitButton processing={processing} pending="Resetting password…">
                            Reset password
                        </SubmitButton>
                    </>
                )}
            </Form>
        </AuthLayout>
    );
}
