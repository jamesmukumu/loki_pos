import { Form, Link } from '@inertiajs/react';
import AuthLayout from '../../layouts/AuthLayout';
import { Field, StatusMessage, SubmitButton } from '../../components/auth/Fields';

export default function Login() {
    return (
        <AuthLayout
            pageTitle="Log in"
            title="Welcome back"
            subtitle="Log in to continue to your workspace."
            footer={
                <>
                    New to Loki POS? <Link href="/register">Create an account</Link>
                </>
            }
        >
            <StatusMessage />
            <Form
                action="/login"
                method="post"
                className="auth-form"
                resetOnSuccess={['password']}
                resetOnError={['password']}
            >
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
                        <div>
                            <Field
                                label="Password"
                                name="password"
                                type="password"
                                autoComplete="current-password"
                                required
                                error={errors.password}
                            />
                            <Link className="auth-link" href="/forgot-password">
                                Forgot your password?
                            </Link>
                        </div>
                        <label className="auth-remember">
                            <input type="checkbox" name="remember" value="1" />
                            Remember me
                        </label>
                        <SubmitButton processing={processing} pending="Logging in…">
                            Log in
                        </SubmitButton>
                    </>
                )}
            </Form>
        </AuthLayout>
    );
}
