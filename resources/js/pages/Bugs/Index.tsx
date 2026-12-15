import { Form, Head, Link, usePage } from '@inertiajs/react';

interface BugReport {
    id: number;
    user_id: number;
    game_id: number | null;
    title: string;
    description: string;
    category: string;
    severity: string;
    status: string;
    resolution_notes: string;
}

interface Props {
    bugs: BugReport[];
    current_user_id: number;
    is_admin: boolean;
}

export default function Index({ bugs, current_user_id, is_admin }: Props) {
    const page = usePage();
    const flash = (page.props as { flash?: { toast?: unknown } }).flash;
    const toast = typeof flash?.toast === 'string' ? flash.toast : null;

    return (
        <>
            <Head title="Bug Tracker" />
            <div className="min-h-screen bg-[#FDFDFC] px-6 py-10 text-[#1b1b18] dark:bg-[#0a0a0a] dark:text-[#EDEDEC]">
                <main className="mx-auto flex max-w-5xl flex-col gap-8">
                    <header className="flex flex-wrap items-center justify-between gap-4 border-b border-zinc-200 pb-4 dark:border-zinc-800">
                        <div>
                            <h1 className="text-2xl font-semibold tracking-tight">Mysticora Bug Tracker</h1>
                            <p className="text-sm text-zinc-600 dark:text-zinc-400">
                                Report issues in order compilation, simulation mechanics, or reports.
                            </p>
                        </div>
                        <div className="flex items-center gap-2 text-sm">
                            <Link
                                href="/news"
                                className="rounded-md border border-zinc-300 px-3 py-1.5 font-medium dark:border-zinc-700"
                            >
                                News
                            </Link>
                            <Link
                                href="/account"
                                className="rounded-md border border-zinc-300 px-3 py-1.5 font-medium dark:border-zinc-700"
                            >
                                Account
                            </Link>
                        </div>
                    </header>

                    {toast && (
                        <div className="rounded-lg border border-emerald-300 bg-emerald-50 px-4 py-3 text-sm text-emerald-900 dark:border-emerald-800 dark:bg-emerald-950 dark:text-emerald-200">
                            {toast}
                        </div>
                    )}

                    <section className="rounded-lg border border-zinc-200 bg-white p-6 dark:border-zinc-800 dark:bg-[#161615]">
                        <h2 className="text-lg font-semibold">Report a Bug</h2>
                        <Form action="/bugs" method="post" className="mt-4 flex flex-col gap-3">
                            {({ errors, processing }) => (
                                <>
                                    <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
                                        <input
                                            name="title"
                                            required
                                            placeholder="Short summary"
                                            className="sm:col-span-2 rounded-md border border-zinc-300 bg-transparent px-3 py-2 text-sm dark:border-zinc-700"
                                        />
                                        <select
                                            name="severity"
                                            defaultValue="medium"
                                            className="rounded-md border border-zinc-300 bg-transparent px-3 py-2 text-sm dark:border-zinc-700"
                                        >
                                            <option value="low">Low severity</option>
                                            <option value="medium">Medium severity</option>
                                            <option value="high">High severity</option>
                                        </select>
                                    </div>
                                    {errors.title && <p className="text-xs text-red-600">{errors.title}</p>}
                                    <textarea
                                        name="description"
                                        required
                                        rows={3}
                                        placeholder="Describe steps to reproduce, game/position ID, and expected behavior…"
                                        className="rounded-md border border-zinc-300 bg-transparent px-3 py-2 text-sm dark:border-zinc-700"
                                    />
                                    {errors.description && <p className="text-xs text-red-600">{errors.description}</p>}
                                    <div>
                                        <button
                                            type="submit"
                                            disabled={processing}
                                            className="rounded-md bg-[#1b1b18] px-4 py-2 text-sm font-medium text-white dark:bg-[#EDEDEC] dark:text-[#1b1b18]"
                                        >
                                            Submit Bug Report
                                        </button>
                                    </div>
                                </>
                            )}
                        </Form>
                    </section>

                    <section className="flex flex-col gap-3">
                        <h2 className="text-lg font-semibold">Reported Issues ({bugs.length})</h2>
                        {bugs.length === 0 ? (
                            <p className="text-sm text-zinc-500">No bugs reported yet.</p>
                        ) : (
                            bugs.map((b) => (
                                <article
                                    key={b.id}
                                    className="rounded-lg border border-zinc-200 bg-white p-4 dark:border-zinc-800 dark:bg-[#161615]"
                                >
                                    <div className="flex flex-wrap items-center justify-between gap-2">
                                        <h3 className="font-medium">
                                            #{b.id} · {b.title}
                                        </h3>
                                        <span className="rounded-full border border-zinc-300 px-2 py-0.5 text-xs uppercase dark:border-zinc-700">
                                            {b.severity} · {b.status}
                                        </span>
                                    </div>
                                    <p className="mt-2 text-sm text-zinc-600 dark:text-zinc-400">{b.description}</p>
                                    {b.resolution_notes && (
                                        <p className="mt-2 text-xs text-emerald-700 dark:text-emerald-400">
                                            Resolution: {b.resolution_notes}
                                        </p>
                                    )}
                                    {(is_admin || b.user_id === current_user_id) && b.status !== 'closed' && (
                                        <Form
                                            action={`/bugs/${b.id}`}
                                            method="patch"
                                            className="mt-3 flex flex-wrap items-center gap-2"
                                        >
                                            {({ processing }) => (
                                                <>
                                                    <select
                                                        name="status"
                                                        defaultValue={b.status}
                                                        className="rounded-md border border-zinc-300 bg-transparent px-2 py-1 text-xs dark:border-zinc-700"
                                                    >
                                                        <option value="open">Open</option>
                                                        <option value="in_progress">In Progress</option>
                                                        <option value="resolved">Resolved</option>
                                                        <option value="closed">Closed</option>
                                                    </select>
                                                    <input
                                                        name="resolution_notes"
                                                        defaultValue={b.resolution_notes}
                                                        placeholder="Resolution notes"
                                                        className="grow rounded-md border border-zinc-300 bg-transparent px-2 py-1 text-xs dark:border-zinc-700"
                                                    />
                                                    <button
                                                        type="submit"
                                                        disabled={processing}
                                                        className="rounded-md border border-zinc-300 px-2.5 py-1 text-xs font-medium dark:border-zinc-700"
                                                    >
                                                        Update
                                                    </button>
                                                </>
                                            )}
                                        </Form>
                                    )}
                                </article>
                            ))
                        )}
                    </section>
                </main>
            </div>
        </>
    );
}
