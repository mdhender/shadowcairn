import { Form, Head, Link } from '@inertiajs/react';

import SiteLayout, { useLocale } from '../../layouts/SiteLayout';

const copy = {
    en: {
        title: 'Register',
        heading: 'Create an Account',
        intro: 'Register a player account to build positions, submit moves, and read reports.',
        name: 'Display Name',
        loginName: 'Login Handle',
        email: 'Email',
        firstName: 'First Name',
        lastName: 'Last Name',
        language: 'Preferred Language',
        password: 'Password',
        submitting: 'Creating account…',
        submit: 'Create Account',
        haveAccount: 'Already have an account?',
        login: 'Sign in',
    },
    de: {
        title: 'Registrieren',
        heading: 'Konto erstellen',
        intro: 'Registriere ein Spielerkonto, um Positionen aufzubauen, Züge zu senden und Auswertungen zu lesen.',
        name: 'Anzeigename',
        loginName: 'Benutzername',
        email: 'E-Mail',
        firstName: 'Vorname',
        lastName: 'Nachname',
        language: 'Bevorzugte Sprache',
        password: 'Passwort',
        submitting: 'Konto wird erstellt…',
        submit: 'Konto erstellen',
        haveAccount: 'Du hast schon ein Konto?',
        login: 'Anmelden',
    },
};

export default function Register() {
    const t = copy[useLocale()];

    return (
        <SiteLayout maxWidth="md" centered>
            <Head title={t.title} />
            <div className="flex w-full flex-col gap-6 rounded-xl border border-zinc-200 bg-white p-6 shadow-xs dark:border-zinc-800 dark:bg-[#161615]">
                <header className="flex flex-col gap-1">
                    <h1 className="text-xl font-semibold tracking-tight">{t.heading}</h1>
                    <p className="text-sm text-zinc-600 dark:text-zinc-400">{t.intro}</p>
                </header>

                <Form action="/register" method="post" className="flex flex-col gap-4">
                    {({ errors, processing }) => (
                        <>
                            <div className="flex flex-col gap-1">
                                <label htmlFor="name" className="text-sm font-medium">
                                    {t.name}
                                </label>
                                <input
                                    id="name"
                                    name="name"
                                    type="text"
                                    required
                                    className="rounded-md border border-zinc-300 bg-transparent px-3 py-2 text-sm dark:border-zinc-700"
                                />
                                {errors.name && <p className="text-xs text-red-600">{errors.name}</p>}
                            </div>

                            <div className="flex flex-col gap-1">
                                <label htmlFor="login_name" className="text-sm font-medium">
                                    {t.loginName}
                                </label>
                                <input
                                    id="login_name"
                                    name="login_name"
                                    type="text"
                                    required
                                    className="rounded-md border border-zinc-300 bg-transparent px-3 py-2 text-sm dark:border-zinc-700"
                                />
                                {errors.login_name && <p className="text-xs text-red-600">{errors.login_name}</p>}
                            </div>

                            <div className="flex flex-col gap-1">
                                <label htmlFor="email" className="text-sm font-medium">
                                    {t.email}
                                </label>
                                <input
                                    id="email"
                                    name="email"
                                    type="email"
                                    required
                                    className="rounded-md border border-zinc-300 bg-transparent px-3 py-2 text-sm dark:border-zinc-700"
                                />
                                {errors.email && <p className="text-xs text-red-600">{errors.email}</p>}
                            </div>

                            <div className="grid grid-cols-2 gap-3">
                                <div className="flex flex-col gap-1">
                                    <label htmlFor="first_name" className="text-sm font-medium">
                                        {t.firstName}
                                    </label>
                                    <input
                                        id="first_name"
                                        name="first_name"
                                        type="text"
                                        className="rounded-md border border-zinc-300 bg-transparent px-3 py-2 text-sm dark:border-zinc-700"
                                    />
                                </div>
                                <div className="flex flex-col gap-1">
                                    <label htmlFor="last_name" className="text-sm font-medium">
                                        {t.lastName}
                                    </label>
                                    <input
                                        id="last_name"
                                        name="last_name"
                                        type="text"
                                        className="rounded-md border border-zinc-300 bg-transparent px-3 py-2 text-sm dark:border-zinc-700"
                                    />
                                </div>
                            </div>

                            <div className="flex flex-col gap-1">
                                <label htmlFor="setup_language_id" className="text-sm font-medium">
                                    {t.language}
                                </label>
                                <select
                                    id="setup_language_id"
                                    name="setup_language_id"
                                    defaultValue="1"
                                    className="rounded-md border border-zinc-300 bg-transparent px-3 py-2 text-sm dark:border-zinc-700"
                                >
                                    <option value="1">English</option>
                                    <option value="2">Deutsch</option>
                                </select>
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
                                    minLength={8}
                                    className="rounded-md border border-zinc-300 bg-transparent px-3 py-2 text-sm dark:border-zinc-700"
                                />
                                {errors.password && <p className="text-xs text-red-600">{errors.password}</p>}
                            </div>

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
                    {t.haveAccount}{' '}
                    <Link href="/login" className="font-medium underline">
                        {t.login}
                    </Link>
                </p>
            </div>
        </SiteLayout>
    );
}
