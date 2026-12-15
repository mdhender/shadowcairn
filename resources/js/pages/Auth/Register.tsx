import { Form, Head, Link } from '@inertiajs/react';

export default function Register() {
    return (
        <>
            <Head title="Register" />
            <div className="flex min-h-screen items-center justify-center bg-[#FDFDFC] px-6 py-10 text-[#1b1b18] dark:bg-[#0a0a0a] dark:text-[#EDEDEC]">
                <main className="flex w-full max-w-md flex-col gap-6 rounded-xl border border-zinc-200 bg-white p-6 shadow-xs dark:border-zinc-800 dark:bg-[#161615]">
                    <header className="flex flex-col gap-1">
                        <h1 className="text-xl font-semibold tracking-tight">Create an Account</h1>
                        <p className="text-sm text-zinc-600 dark:text-zinc-400">
                            Register a player account to build positions, submit moves, and read reports.
                        </p>
                    </header>

                    <Form action="/register" method="post" className="flex flex-col gap-4">
                        {({ errors, processing }) => (
                            <>
                                <div className="flex flex-col gap-1">
                                    <label htmlFor="name" className="text-sm font-medium">
                                        Display Name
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
                                        Login Handle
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
                                        Email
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
                                            First Name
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
                                            Last Name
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
                                        Preferred Language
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
                                        Password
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
                                    {processing ? 'Creating account…' : 'Create Account'}
                                </button>
                            </>
                        )}
                    </Form>

                    <p className="text-center text-sm text-zinc-600 dark:text-zinc-400">
                        Already have an account?{' '}
                        <Link href="/login" className="font-medium underline">
                            Sign in
                        </Link>
                    </p>
                </main>
            </div>
        </>
    );
}
