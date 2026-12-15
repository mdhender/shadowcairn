import { Form, Head, Link } from '@inertiajs/react';

interface SetupListItem {
    id: number;
    game_id: number;
    name: string;
    name_german: string;
    submitted: boolean;
    downloaded: boolean;
    setup_points_used: number;
    max_setup_points: number;
}

interface GameOption {
    id: number;
    setup_points: number;
    accept_new_positions: boolean;
}

interface Props {
    positions: SetupListItem[];
    games: GameOption[];
    is_admin: boolean;
}

export default function Index({ positions, games }: Props) {
    return (
        <>
            <Head title="Setup System" />
            <div className="min-h-screen bg-[#FDFDFC] px-6 py-10 text-[#1b1b18] dark:bg-[#0a0a0a] dark:text-[#EDEDEC]">
                <main className="mx-auto flex max-w-5xl flex-col gap-8">
                    <header className="flex flex-wrap items-center justify-between gap-4 border-b border-zinc-200 pb-4 dark:border-zinc-800">
                        <div>
                            <h1 className="text-2xl font-semibold tracking-tight">Position Setup System</h1>
                            <p className="text-sm text-zinc-600 dark:text-zinc-400">
                                Spend setup points to design your starting characters, groups, habitations, estates,
                                buildings, and soldiers.
                            </p>
                        </div>
                        <div className="flex items-center gap-2 text-sm">
                            <Link
                                href="/account"
                                className="rounded-md border border-zinc-300 px-3 py-1.5 font-medium hover:bg-zinc-100 dark:border-zinc-700 dark:hover:bg-zinc-800"
                            >
                                Account
                            </Link>
                            <Link
                                href="/reports"
                                className="rounded-md border border-zinc-300 px-3 py-1.5 font-medium hover:bg-zinc-100 dark:border-zinc-700 dark:hover:bg-zinc-800"
                            >
                                Reports
                            </Link>
                        </div>
                    </header>

                    <section className="rounded-lg border border-zinc-200 bg-white p-6 dark:border-zinc-800 dark:bg-[#161615]">
                        <h2 className="text-lg font-semibold">Start a New Position Draft</h2>
                        <Form action="/setup" method="post" className="mt-4 flex flex-wrap items-end gap-3">
                            {({ errors, processing }) => (
                                <>
                                    <div className="flex flex-col gap-1">
                                        <label htmlFor="game_id" className="text-xs font-medium">
                                            Game
                                        </label>
                                        <select
                                            id="game_id"
                                            name="game_id"
                                            defaultValue={String(games[0]?.id ?? 10)}
                                            className="rounded-md border border-zinc-300 bg-transparent px-3 py-1.5 text-sm dark:border-zinc-700"
                                        >
                                            {games.map((g) => (
                                                <option key={g.id} value={g.id}>
                                                    Game #{g.id} ({g.setup_points} pts)
                                                </option>
                                            ))}
                                        </select>
                                    </div>
                                    <div className="flex grow flex-col gap-1">
                                        <label htmlFor="name" className="text-xs font-medium">
                                            Position Name
                                        </label>
                                        <input
                                            id="name"
                                            name="name"
                                            required
                                            placeholder="The Silver Company"
                                            className="rounded-md border border-zinc-300 bg-transparent px-3 py-1.5 text-sm dark:border-zinc-700"
                                        />
                                        {errors.name && <p className="text-xs text-red-600">{errors.name}</p>}
                                    </div>
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="rounded-md bg-[#1b1b18] px-4 py-1.5 text-sm font-medium text-white dark:bg-[#EDEDEC] dark:text-[#1b1b18]"
                                    >
                                        {processing ? 'Creating…' : 'Create Draft'}
                                    </button>
                                </>
                            )}
                        </Form>
                    </section>

                    <section className="rounded-lg border border-zinc-200 bg-white p-6 dark:border-zinc-800 dark:bg-[#161615]">
                        <h2 className="text-lg font-semibold">Your Setup Drafts</h2>
                        {positions.length === 0 ? (
                            <p className="mt-2 text-sm text-zinc-500">No setup drafts yet.</p>
                        ) : (
                            <ul className="mt-4 flex flex-col gap-3">
                                {positions.map((p) => (
                                    <li
                                        key={p.id}
                                        className="flex flex-wrap items-center justify-between gap-4 rounded-md border border-zinc-200 p-4 dark:border-zinc-800"
                                    >
                                        <div>
                                            <p className="font-medium">{p.name || p.name_german || `Draft #${p.id}`}</p>
                                            <p className="text-xs text-zinc-500">
                                                Game #{p.game_id} · {p.setup_points_used.toFixed(1)} /{' '}
                                                {p.max_setup_points.toFixed(1)} pts ·{' '}
                                                {p.downloaded ? 'Imported' : p.submitted ? 'Submitted' : 'Draft'}
                                            </p>
                                        </div>
                                        <Link
                                            href={`/setup/${p.id}`}
                                            className="rounded-md border border-zinc-300 px-3 py-1.5 text-sm font-medium hover:bg-zinc-100 dark:border-zinc-700 dark:hover:bg-zinc-800"
                                        >
                                            Open Builder
                                        </Link>
                                    </li>
                                ))}
                            </ul>
                        )}
                    </section>
                </main>
            </div>
        </>
    );
}
