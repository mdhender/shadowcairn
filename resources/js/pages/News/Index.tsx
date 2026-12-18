import { Head } from '@inertiajs/react';

import SiteLayout, { realDate, useLocale } from '../../layouts/SiteLayout';

interface NewsPost {
    id: number;
    title: string;
    title_german: string;
    body: string;
    body_german: string;
    category: string;
    game_id: number | null;
    published_at: string | null;
    created_at: string | null;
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
    const locale = useLocale();
    const isGerman = locale === 'de';

    return (
        <SiteLayout maxWidth="4xl">
            <Head title={isGerman ? 'Mysticora Neuigkeiten' : 'Mysticora News'} />
            <div className="flex flex-col gap-8">
                <header className="flex flex-wrap items-center justify-between gap-4 border-b border-zinc-200 pb-4 dark:border-zinc-800">
                    <div>
                        <h1 className="text-2xl font-semibold tracking-tight">
                            {isGerman ? 'Mysticora Neuigkeiten & Zugmeldungen' : 'Mysticora News & Move Updates'}
                        </h1>
                        <p className="text-sm text-zinc-600 dark:text-zinc-400">
                            {isGerman
                                ? 'Offizielle Ankündigungen und tägliche Zugauswertungen.'
                                : 'Official announcements and daily game turn processing updates.'}
                        </p>
                    </div>
                    <a
                        href="/feed.xml"
                        className="rounded-md border border-zinc-300 px-3 py-1.5 text-sm font-medium hover:bg-zinc-100 dark:border-zinc-700 dark:hover:bg-zinc-800"
                    >
                        {isGerman ? 'RSS-Feed' : 'RSS Feed'}
                    </a>
                </header>

                <section className="flex flex-col gap-4">
                    <h2 className="text-lg font-semibold">{isGerman ? 'Ankündigungen' : 'Announcements'}</h2>
                    {posts.length === 0 ? (
                        <p className="text-sm text-zinc-500">
                            {isGerman
                                ? 'Noch keine Ankündigungen veröffentlicht.'
                                : 'No news announcements published yet.'}
                        </p>
                    ) : (
                        posts.map((p) => {
                            const title = isGerman ? p.title_german || p.title : p.title || p.title_german;
                            const body = isGerman ? p.body_german || p.body : p.body || p.body_german;
                            return (
                                <article
                                    key={p.id}
                                    className="rounded-lg border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-[#161615]"
                                >
                                    <p className="text-xs font-semibold text-zinc-500">
                                        {realDate(p.published_at ?? p.created_at, locale)}
                                    </p>
                                    {title && <h3 className="text-base font-semibold">{title}</h3>}
                                    <p className="mt-1 whitespace-pre-line text-sm text-zinc-700 dark:text-zinc-300">
                                        {body}
                                    </p>
                                </article>
                            );
                        })
                    )}
                </section>

                <section className="rounded-lg border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-[#161615]">
                    <h2 className="text-lg font-semibold">{isGerman ? 'Zugmeldungen' : 'Move News'}</h2>
                    {move_news.length === 0 ? (
                        <p className="mt-2 text-sm text-zinc-500">
                            {isGerman ? 'Noch keine Spieltage simuliert.' : 'No simulated game days logged yet.'}
                        </p>
                    ) : (
                        <ul className="mt-3 flex flex-col gap-2 text-sm">
                            {move_news.map((m, idx) => (
                                <li
                                    key={idx}
                                    className="flex justify-between border-b border-zinc-100 pb-2 dark:border-zinc-800"
                                >
                                    <span>
                                        {isGerman ? 'Spiel' : 'Game'} #{m.game_id} · {isGerman ? 'Spieltag' : 'Day'}{' '}
                                        {m.game_date}
                                    </span>
                                    <span className="font-mono text-zinc-500">
                                        {m.moves_sent_out} {isGerman ? 'Züge verarbeitet' : 'moves processed'}
                                    </span>
                                </li>
                            ))}
                        </ul>
                    )}
                </section>
            </div>
        </SiteLayout>
    );
}
