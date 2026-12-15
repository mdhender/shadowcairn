import { Head, Link } from '@inertiajs/react';

interface PositionItem {
    id: number;
    game_id: number;
    name: string;
    name_german: string;
    alternative_language: boolean;
}

interface Props {
    positions: PositionItem[];
}

export default function Index({ positions }: Props) {
    return (
        <>
            <Head title="Submit Moves" />
            <div className="min-h-screen bg-[#FDFDFC] px-6 py-10 text-[#1b1b18] dark:bg-[#0a0a0a] dark:text-[#EDEDEC]">
                <main className="mx-auto flex max-w-4xl flex-col gap-6">
                    <header className="flex flex-wrap items-center justify-between gap-4 border-b border-zinc-200 pb-4 dark:border-zinc-800">
                        <div className="flex flex-col gap-1">
                            <h1 className="text-2xl font-semibold tracking-tight">Submit Moves</h1>
                            <p className="text-sm text-zinc-600 dark:text-zinc-400">
                                Select a position to build or paste orders and view compilation reports.
                            </p>
                        </div>
                        <div className="flex items-center gap-3 text-sm">
                            <Link
                                href="/reports"
                                className="rounded-md border border-zinc-300 px-3 py-1.5 font-medium hover:bg-zinc-100 dark:border-zinc-700 dark:hover:bg-zinc-800"
                            >
                                Reports
                            </Link>
                            <Link
                                href="/logout"
                                method="post"
                                as="button"
                                className="rounded-md border border-zinc-300 px-3 py-1.5 font-medium hover:bg-zinc-100 dark:border-zinc-700 dark:hover:bg-zinc-800"
                            >
                                Sign out
                            </Link>
                        </div>
                    </header>

                    {positions.length === 0 ? (
                        <p className="rounded-lg border border-zinc-200 bg-white p-6 text-sm text-zinc-600 dark:border-zinc-800 dark:bg-[#161615] dark:text-zinc-400">
                            No positions are linked to your account yet.
                        </p>
                    ) : (
                        <ul className="flex flex-col gap-3">
                            {positions.map((pos) => {
                                const displayName = pos.name || pos.name_german || `Position #${pos.id}`;
                                const baseUrl = `/games/${pos.game_id}/positions/${pos.id}/moves`;
                                return (
                                    <li
                                        key={`${pos.game_id}-${pos.id}`}
                                        className="flex flex-wrap items-center justify-between gap-4 rounded-lg border border-zinc-200 bg-white p-4 dark:border-zinc-800 dark:bg-[#161615]"
                                    >
                                        <div className="flex flex-col gap-0.5">
                                            <span className="font-medium">{displayName}</span>
                                            <span className="text-xs text-zinc-500 dark:text-zinc-400">
                                                Game {pos.game_id} · Position #{pos.id}
                                            </span>
                                        </div>
                                        <div className="flex items-center gap-2 text-sm">
                                            <Link
                                                href={`${baseUrl}?lang=en`}
                                                className="rounded-md border border-zinc-300 px-3 py-1.5 font-medium hover:bg-zinc-100 dark:border-zinc-700 dark:hover:bg-zinc-800"
                                            >
                                                English
                                            </Link>
                                            <Link
                                                href={`${baseUrl}?lang=de`}
                                                className="rounded-md border border-zinc-300 px-3 py-1.5 font-medium hover:bg-zinc-100 dark:border-zinc-700 dark:hover:bg-zinc-800"
                                            >
                                                Deutsch
                                            </Link>
                                        </div>
                                    </li>
                                );
                            })}
                        </ul>
                    )}
                </main>
            </div>
        </>
    );
}
