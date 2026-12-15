import { Head, Link } from '@inertiajs/react';

interface NewsPost {
    id: number;
    title: string;
    title_german: string;
    body: string;
    body_german: string;
    category: string;
    game_id: number | null;
    published_at: string | null;
}

interface MoveNewsItem {
    game_id: number;
    game_date: number;
    moves_sent_out: number;
    created_at: string;
}

interface Props {
    posts: NewsPost[];
    move_news: MoveNewsItem[];
}

export default function Index({ posts, move_news }: Props) {
    return (
        <>
            <Head title="Mysticora News" />
            <div className="min-h-screen bg-[#FDFDFC] px-6 py-10 text-[#1b1b18] dark:bg-[#0a0a0a] dark:text-[#EDEDEC]">
                <main className="mx-auto flex max-w-4xl flex-col gap-8">
                    <header className="flex flex-wrap items-center justify-between gap-4 border-b border-zinc-200 pb-4 dark:border-zinc-800">
                        <div>
                            <h1 className="text-2xl font-semibold tracking-tight">Mysticora News & Move Updates</h1>
                            <p className="text-sm text-zinc-600 dark:text-zinc-400">
                                Official announcements and daily game turn processing updates.
                            </p>
                        </div>
                        <div className="flex items-center gap-2 text-sm">
                            <a
                                href="/feed.xml"
                                className="rounded-md border border-zinc-300 px-3 py-1.5 font-medium dark:border-zinc-700"
                            >
                                RSS Feed
                            </a>
                            <Link
                                href="/faq"
                                className="rounded-md border border-zinc-300 px-3 py-1.5 font-medium dark:border-zinc-700"
                            >
                                FAQ
                            </Link>
                            <Link
                                href="/login"
                                className="rounded-md bg-[#1b1b18] px-3 py-1.5 font-medium text-white dark:bg-[#EDEDEC] dark:text-[#1b1b18]"
                            >
                                Sign in
                            </Link>
                        </div>
                    </header>

                    <section className="flex flex-col gap-4">
                        <h2 className="text-lg font-semibold">Announcements</h2>
                        {posts.length === 0 ? (
                            <p className="text-sm text-zinc-500">No news announcements published yet.</p>
                        ) : (
                            posts.map((p) => (
                                <article
                                    key={p.id}
                                    className="rounded-lg border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-[#161615]"
                                >
                                    <h3 className="text-base font-semibold">{p.title}</h3>
                                    {p.title_german && <p className="text-xs text-zinc-500">{p.title_german}</p>}
                                    <p className="mt-2 whitespace-pre-line text-sm text-zinc-700 dark:text-zinc-300">
                                        {p.body}
                                    </p>
                                </article>
                            ))
                        )}
                    </section>

                    <section className="rounded-lg border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-[#161615]">
                        <h2 className="text-lg font-semibold">Move News</h2>
                        {move_news.length === 0 ? (
                            <p className="mt-2 text-sm text-zinc-500">No simulated game days logged yet.</p>
                        ) : (
                            <ul className="mt-3 flex flex-col gap-2 text-sm">
                                {move_news.map((m, idx) => (
                                    <li
                                        key={idx}
                                        className="flex justify-between border-b border-zinc-100 pb-2 dark:border-zinc-800"
                                    >
                                        <span>
                                            Game #{m.game_id} · Day {m.game_date}
                                        </span>
                                        <span className="font-mono text-zinc-500">
                                            {m.moves_sent_out} moves processed
                                        </span>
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
