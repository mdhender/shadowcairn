import { Form, Head, Link } from '@inertiajs/react';

import SiteLayout from '../../layouts/SiteLayout';

export default function Login() {
    return (
        <SiteLayout maxWidth="md" centered>
            <Head title="Sign in" />
            <div className="flex w-full flex-col gap-6 rounded-xl border border-zinc-200 bg-white p-6 shadow-xs dark:border-zinc-800 dark:bg-[#161615]">
                <header className="flex flex-col gap-1">
                    <h1 className="text-xl font-semibold tracking-tight">Mysticora Sign In</h1>
                    <p className="text-sm text-zinc-600 dark:text-zinc-400">
                        Sign in to view position reports and submit moves.
                    </p>
                </header>

                <Form action="/login" method="post" className="flex flex-col gap-4">
                    {({ errors, processing }) => (
                        <>
                            <div className="flex flex-col gap-1">
                                <label htmlFor="email" className="text-sm font-medium">
                                    Email
                                </label>
                                <input
                                    id="email"
                                    name="email"
                                    type="email"
                                    required
                                    autoFocus
                                    className="rounded-md border border-zinc-300 bg-transparent px-3 py-2 text-sm dark:border-zinc-700"
                                />
                                {errors.email && (
                                    <p className="text-xs text-red-600 dark:text-red-400">{errors.email}</p>
                                )}
                            </div>

                            <div className="flex flex-col gap-1">
                                <label htmlFor="password" className="text-sm font-medium">
                                    Password
                                </label>
                                <input
                                    id="password"
                                    name="password"
                                    type="password"
                                    required
                                    className="rounded-md border border-zinc-300 bg-transparent px-3 py-2 text-sm dark:border-zinc-700"
                                />
                                {errors.password && (
                                    <p className="text-xs text-red-600 dark:text-red-400">{errors.password}</p>
                                )}
                            </div>

                            <label className="flex items-center gap-2 text-sm">
                                <input type="checkbox" name="remember" value="1" className="rounded" />
                                <span>Remember me</span>
                            </label>

                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-md bg-[#1b1b18] px-4 py-2 text-sm font-medium text-white hover:opacity-90 disabled:opacity-50 dark:bg-[#EDEDEC] dark:text-[#1b1b18]"
                            >
                                {processing ? 'Signing in...' : 'Sign in'}
                            </button>
                        </>
                    )}
                </Form>

                <p className="text-center text-sm text-zinc-600 dark:text-zinc-400">
                    New to Mysticora?{' '}
                    <Link href="/register" className="font-medium underline">
                        Create an account
                    </Link>
                </p>
            </div>
        </SiteLayout>
    );
}
