import { Form, Head, Link, usePage } from '@inertiajs/react';

interface GameView {
    id: number;
    scenario_id: number;
    current_module_date: number;
    simulation_status_id: number;
    accept_new_positions: boolean;
    setup_points: number;
    locked: boolean;
}

interface GamemasterTask {
    id: number;
    game_id: number;
    creation_origin_id: number;
    ingame_report_id: number;
    special_action_execution_status_id: number;
    module_day: number;
    time_stamp: string;
    task_text: string;
    task_completed: boolean;
    minutes_spent: number;
}

interface SimLogView {
    id: number;
    game_id: number;
    module_day: number;
    time_stamp: string;
    is_error: boolean;
    error_code: number;
    entry_text: string;
    procedure: string;
}

interface MoveLogView {
    id: number;
    game_id: number;
    game_date: number;
    moves_sent_out: number;
    created_at: string;
}

interface Props {
    selected_game_id: number;
    games: GameView[];
    tasks: GamemasterTask[];
    simulation_logs: SimLogView[];
    game_move_logs: MoveLogView[];
}

export default function Dashboard({ games, tasks, simulation_logs, game_move_logs }: Props) {
    const page = usePage();
    const flash = (page.props as { flash?: { toast?: unknown } }).flash;
    const toast = typeof flash?.toast === 'string' ? flash.toast : null;

    return (
        <>
            <Head title="GM Dashboard" />
            <div className="min-h-screen bg-[#FDFDFC] px-6 py-10 text-[#1b1b18] dark:bg-[#0a0a0a] dark:text-[#EDEDEC]">
                <main className="mx-auto flex max-w-6xl flex-col gap-8">
                    <header className="flex flex-wrap items-center justify-between gap-4 border-b border-zinc-200 pb-4 dark:border-zinc-800">
                        <div className="flex flex-col gap-1">
                            <h1 className="text-2xl font-semibold tracking-tight">Game-Master Dashboard</h1>
                            <p className="text-sm text-zinc-600 dark:text-zinc-400">
                                Manage GM tasks, trigger daily simulation ticks, and inspect simulation and move logs.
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

                    {toast && (
                        <div className="rounded-lg border border-emerald-300 bg-emerald-50 px-4 py-3 text-sm text-emerald-900 dark:border-emerald-800 dark:bg-emerald-950 dark:text-emerald-200">
                            {toast}
                        </div>
                    )}

                    <section className="rounded-lg border border-zinc-200 bg-white p-6 dark:border-zinc-800 dark:bg-[#161615]">
                        <h2 className="text-lg font-semibold">Games & Simulation Control</h2>
                        {games.length === 0 ? (
                            <p className="mt-2 text-sm text-zinc-500">No games configured.</p>
                        ) : (
                            <ul className="mt-4 flex flex-col gap-3">
                                {games.map((g) => (
                                    <li
                                        key={g.id}
                                        className="flex flex-wrap items-center justify-between gap-4 rounded-md border border-zinc-200 p-4 dark:border-zinc-800"
                                    >
                                        <div>
                                            <p className="font-medium">
                                                Game #{g.id} (Scenario #{g.scenario_id}) · Day {g.current_module_date}
                                            </p>
                                            <p className="text-xs text-zinc-500">
                                                Status: {g.locked ? 'Locked / Running' : 'Idle'} · Setup points:{' '}
                                                {g.setup_points}
                                            </p>
                                        </div>
                                        <div className="flex items-center gap-2">
                                            <Form action={`/gm/games/${g.id}/simulate`} method="post">
                                                {({ processing }) => (
                                                    <button
                                                        type="submit"
                                                        disabled={processing || g.locked}
                                                        className="rounded-md bg-[#1b1b18] px-3 py-1.5 text-xs font-medium text-white hover:opacity-90 disabled:opacity-50 dark:bg-[#EDEDEC] dark:text-[#1b1b18]"
                                                    >
                                                        {processing ? 'Starting…' : 'Queue SimulateDay'}
                                                    </button>
                                                )}
                                            </Form>
                                            <Form action={`/gm/games/${g.id}/simulate`} method="post">
                                                {({ processing }) => (
                                                    <>
                                                        <input type="hidden" name="sync" value="1" />
                                                        <button
                                                            type="submit"
                                                            disabled={processing || g.locked}
                                                            className="rounded-md border border-zinc-300 px-3 py-1.5 text-xs font-medium hover:bg-zinc-100 disabled:opacity-50 dark:border-zinc-700 dark:hover:bg-zinc-800"
                                                        >
                                                            Run Sync Tick
                                                        </button>
                                                    </>
                                                )}
                                            </Form>
                                        </div>
                                    </li>
                                ))}
                            </ul>
                        )}
                    </section>

                    <section className="rounded-lg border border-zinc-200 bg-white p-6 dark:border-zinc-800 dark:bg-[#161615]">
                        <h2 className="text-lg font-semibold">Gamemaster Tasks</h2>

                        <Form action="/gm/tasks" method="post" className="mt-4 flex flex-wrap items-end gap-3">
                            {({ processing }) => (
                                <>
                                    <div className="flex flex-col gap-1">
                                        <label htmlFor="game_id" className="text-xs font-medium">
                                            Game ID
                                        </label>
                                        <input
                                            id="game_id"
                                            name="game_id"
                                            type="number"
                                            defaultValue={games[0]?.id ?? 10}
                                            required
                                            className="w-24 rounded-md border border-zinc-300 bg-transparent px-2 py-1.5 text-sm dark:border-zinc-700"
                                        />
                                    </div>
                                    <div className="flex grow flex-col gap-1">
                                        <label htmlFor="task_text" className="text-xs font-medium">
                                            Task Description
                                        </label>
                                        <input
                                            id="task_text"
                                            name="task_text"
                                            required
                                            placeholder="Resolve special player action…"
                                            className="rounded-md border border-zinc-300 bg-transparent px-3 py-1.5 text-sm dark:border-zinc-700"
                                        />
                                    </div>
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="rounded-md bg-[#1b1b18] px-3 py-1.5 text-sm font-medium text-white dark:bg-[#EDEDEC] dark:text-[#1b1b18]"
                                    >
                                        Add Task
                                    </button>
                                </>
                            )}
                        </Form>

                        <ul className="mt-4 flex flex-col gap-2">
                            {tasks.length === 0 ? (
                                <li className="text-sm text-zinc-500">No GM tasks recorded.</li>
                            ) : (
                                tasks.map((t) => (
                                    <li
                                        key={`${t.game_id}-${t.id}`}
                                        className="flex flex-wrap items-center justify-between gap-3 rounded-md border border-zinc-200 p-3 text-sm dark:border-zinc-800"
                                    >
                                        <div className="flex flex-col gap-0.5">
                                            <span className="font-medium">
                                                #{t.id} (Game {t.game_id}, Day {t.module_day}){' '}
                                                <span
                                                    className={t.task_completed ? 'text-emerald-600' : 'text-amber-600'}
                                                >
                                                    [{t.task_completed ? 'Completed' : 'Open'}]
                                                </span>
                                            </span>
                                            <span className="text-zinc-600 dark:text-zinc-400">{t.task_text}</span>
                                        </div>
                                        {!t.task_completed && (
                                            <Form
                                                action={`/gm/games/${t.game_id}/tasks/${t.id}`}
                                                method="patch"
                                                className="flex items-center gap-2"
                                            >
                                                {({ processing }) => (
                                                    <>
                                                        <input
                                                            name="minutes_spent"
                                                            type="number"
                                                            step="0.5"
                                                            defaultValue="5"
                                                            className="w-20 rounded-md border border-zinc-300 bg-transparent px-2 py-1 text-xs dark:border-zinc-700"
                                                        />
                                                        <button
                                                            type="submit"
                                                            disabled={processing}
                                                            className="rounded-md border border-emerald-600 px-2.5 py-1 text-xs font-medium text-emerald-700 hover:bg-emerald-50 dark:text-emerald-400 dark:hover:bg-emerald-950"
                                                        >
                                                            Complete
                                                        </button>
                                                    </>
                                                )}
                                            </Form>
                                        )}
                                    </li>
                                ))
                            )}
                        </ul>
                    </section>

                    <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
                        <section className="rounded-lg border border-zinc-200 bg-white p-6 dark:border-zinc-800 dark:bg-[#161615]">
                            <h2 className="text-lg font-semibold">Recent Simulation Logs</h2>
                            <ul className="mt-3 flex flex-col gap-2 text-xs">
                                {simulation_logs.length === 0 ? (
                                    <li className="text-zinc-500">No simulation logs yet.</li>
                                ) : (
                                    simulation_logs.map((l) => (
                                        <li
                                            key={`${l.game_id}-${l.id}`}
                                            className="border-b border-zinc-100 pb-2 dark:border-zinc-800"
                                        >
                                            <span className="font-mono text-zinc-500">
                                                G{l.game_id} D{l.module_day}
                                            </span>{' '}
                                            <span className={l.is_error ? 'font-semibold text-red-600' : ''}>
                                                {l.entry_text}
                                            </span>
                                            {l.procedure && <span className="ml-1 text-zinc-400">({l.procedure})</span>}
                                        </li>
                                    ))
                                )}
                            </ul>
                        </section>

                        <section className="rounded-lg border border-zinc-200 bg-white p-6 dark:border-zinc-800 dark:bg-[#161615]">
                            <h2 className="text-lg font-semibold">Game Move Logs</h2>
                            <ul className="mt-3 flex flex-col gap-2 text-xs">
                                {game_move_logs.length === 0 ? (
                                    <li className="text-zinc-500">No game move logs yet.</li>
                                ) : (
                                    game_move_logs.map((m) => (
                                        <li
                                            key={m.id}
                                            className="flex justify-between border-b border-zinc-100 pb-2 dark:border-zinc-800"
                                        >
                                            <span>
                                                Game #{m.game_id} · Day {m.game_date}
                                            </span>
                                            <span className="font-mono">{m.moves_sent_out} moves</span>
                                        </li>
                                    ))
                                )}
                            </ul>
                        </section>
                    </div>
                </main>
            </div>
        </>
    );
}
