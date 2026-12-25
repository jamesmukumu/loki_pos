import { Form, Link } from '@inertiajs/react';
import AuthLayout from '../../layouts/AuthLayout';
import { Field, SubmitButton } from '../../components/auth/Fields';

export default function Register() {
    return (
        <AuthLayout
            pageTitle="Register"
            title="Create your account"
            subtitle="Register to get started with Loki POS."
            footer={
                <>
                    Already have an account? <Link href="/login">Log in</Link>
                </>
            }
        >
            <Form
                action="/register"
                method="post"
                className="auth-form"
                resetOnSuccess={['password', 'password_confirmation']}
                resetOnError={['password', 'password_confirmation']}
            >
                {({ errors, processing }) => (
                    <>
                        <Field
                            label="Name"
                            name="name"
                            autoComplete="name"
                            autoFocus
                            required
                            maxLength={255}
                            error={errors.name}
                        />
                        <Field
                            label="Email"
                            name="email"
                            type="email"
                            autoComplete="email"
                            required
                            maxLength={255}
                            error={errors.email}
                        />
                        <Field
                            label="Phone number"
                            name="phone_number"
                            type="tel"
                            autoComplete="tel"
                            required
                            maxLength={255}
                            error={errors.phone_number}
                        />
                        <Field
                            label="Password"
                            name="password"
                            type="password"
                            autoComplete="new-password"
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
                        <SubmitButton processing={processing} pending="Creating account…">
                            Register
                        </SubmitButton>
                    </>
                )}
            </Form>
        </AuthLayout>
    );
}
