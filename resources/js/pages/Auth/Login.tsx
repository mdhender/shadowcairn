import { Form, Head, Link } from '@inertiajs/react';

import SiteLayout, { useLocale } from '../../layouts/SiteLayout';

const copy = {
    en: {
        title: 'Sign in',
        heading: 'Mysticora Sign In',
        intro: 'Sign in to view position reports and submit moves.',
        email: 'Email',
        password: 'Password',
        remember: 'Remember me',
        submitting: 'Signing in...',
        submit: 'Sign in',
        newHere: 'New to Mysticora?',
        register: 'Create an account',
    },
    de: {
        title: 'Anmelden',
        heading: 'Bei Mysticora anmelden',
        intro: 'Melde dich an, um die Auswertungen deiner Positionen zu lesen und Züge zu senden.',
        email: 'E-Mail',
        password: 'Passwort',
        remember: 'Angemeldet bleiben',
        submitting: 'Anmeldung läuft...',
        submit: 'Anmelden',
        newHere: 'Neu bei Mysticora?',
        register: 'Konto erstellen',
    },
};

export default function Login() {
    const t = copy[useLocale()];

    return (
        <SiteLayout maxWidth="md" centered>
            <Head title={t.title} />
            <div className="flex w-full flex-col gap-6 rounded-xl border border-zinc-200 bg-white p-6 shadow-xs dark:border-zinc-800 dark:bg-[#161615]">
                <header className="flex flex-col gap-1">
                    <h1 className="text-xl font-semibold tracking-tight">{t.heading}</h1>
                    <p className="text-sm text-zinc-600 dark:text-zinc-400">{t.intro}</p>
                </header>

                <Form action="/login" method="post" className="flex flex-col gap-4">
                    {({ errors, processing }) => (
                        <>
                            <div className="flex flex-col gap-1">
                                <label htmlFor="email" className="text-sm font-medium">
                                    {t.email}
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
                                    {t.password}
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
                                <span>{t.remember}</span>
                            </label>

                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-md bg-[#1b1b18] px-4 py-2 text-sm font-medium text-white hover:opacity-90 disabled:opacity-50 dark:bg-[#EDEDEC] dark:text-[#1b1b18]"
                            >
                                {processing ? t.submitting : t.submit}
                            </button>
                        </>
                    )}
                </Form>

                <p className="text-center text-sm text-zinc-600 dark:text-zinc-400">
                    {t.newHere}{' '}
                    <Link href="/register" className="font-medium underline">
                        {t.register}
                    </Link>
                </p>
            </div>
        </SiteLayout>
    );
}
