import { Head, Link, usePage } from '@inertiajs/react';

import SiteLayout, { useLocale } from '../layouts/SiteLayout';
import type { SharedProps } from '../types';

interface GameDate {
    en: string;
    de: string;
}

interface ActiveGame {
    id: number;
    name: string;
    name_german: string;
    trial: boolean;
    accept_new_positions: boolean;
    date: GameDate;
}

interface NewsPost {
    id: number;
    title: string;
    title_german: string;
    body: string;
    body_german: string;
    published_at: string | null;
    created_at: string | null;
}

interface MoveNewsItem {
    game_id: number;
    date: GameDate;
    moves_sent_out: number;
    created_at: string;
}

interface Props {
    active_games: ActiveGame[];
    news: NewsPost[];
    move_news: MoveNewsItem[];
}

const copy = {
    en: {
        title: 'the fantasy PBEM game',
        ballad: [
            'And lo, she beheld the mighty dragon,',
            'descending down from mountain,',
            'intent on her destruction,',
            'yet all she would lose was her life.',
        ],
        overview:
            'Mysticora is a fantasy e-mail game of epic scale with both role-playing and strategic elements. It has a variety of scenarios, involving cultures in Europe from the ancient world to the late middle ages.',
        register: 'Join the game',
        login: 'Log in',
        setup: 'Set up a position',
        moves: 'Send moves',
        faq: 'FAQ',
        rss: 'RSS feed',
        activeGames: 'Active games',
        noGames: 'No game is running yet.',
        game: 'Game',
        trial: 'trial game',
        open: 'open for new positions',
        today: 'Today in the realm',
        latestNews: 'Latest news',
        noNews: 'No news has been published yet.',
        newsArchive: 'News archive',
        latestMoves: 'Latest moves',
        noMoves: 'No moves have been sent out yet.',
        movesSent: 'moves sent',
        allMoves: 'All move news',
    },
    de: {
        title: 'das Fantasy-Emailspiel',
        ballad: [
            'Und so erblickte sie den mächtigen Drachen,',
            'von den Bergen herabsteigend,',
            'bestrebt sie zu vernichten!',
            'Doch alles was sie verlieren konnte',
            'war ihr Leben!',
        ],
        overview:
            'Mysticora ist ein Fantasy-Emailspiel epischen Ausmaßes mit Rollenspiel- und Strategieelementen. Es bietet eine Vielzahl von Szenarien mit Kulturen Europas von der Antike bis zum späten Mittelalter.',
        register: 'Mitspielen',
        login: 'Anmelden',
        setup: 'Position aufstellen',
        moves: 'Züge senden',
        faq: 'FAQ',
        rss: 'RSS-Feed',
        activeGames: 'Laufende Spiele',
        noGames: 'Noch läuft kein Spiel.',
        game: 'Spiel',
        trial: 'Probespiel',
        open: 'offen für neue Positionen',
        today: 'Heute im Reich',
        latestNews: 'Neuigkeiten',
        noNews: 'Noch keine Neuigkeiten veröffentlicht.',
        newsArchive: 'Archiv',
        latestMoves: 'Letzte Züge',
        noMoves: 'Noch keine Züge versandt.',
        movesSent: 'Züge versandt',
        allMoves: 'Alle Zugmeldungen',
    },
};

function realDate(value: string | null, locale: string): string {
    if (!value) return '';
    const d = new Date(value.replace(' ', 'T'));
    if (Number.isNaN(d.getTime())) return '';
    return d.toLocaleDateString(locale === 'de' ? 'de-DE' : 'en-US', {
        year: 'numeric',
        month: 'short',
        day: 'numeric',
    });
}

const card = 'rounded-lg border border-stone-200 bg-white p-5 dark:border-zinc-800 dark:bg-[#161615]';
const sectionLink = 'text-sm font-medium text-amber-800 underline-offset-4 hover:underline dark:text-amber-400';

export default function Home({ active_games, news, move_news }: Props) {
    const locale = useLocale();
    const isGerman = locale === 'de';
    const t = copy[locale];
    const user = usePage<SharedProps>().props.auth?.user ?? null;
    const gameNames = new Map(active_games.map((g) => [g.id, isGerman ? g.name_german || g.name : g.name]));

    const primary =
        'inline-flex items-center rounded-md bg-amber-700 px-4 py-2 text-sm font-medium text-white hover:bg-amber-800 dark:bg-amber-500 dark:text-zinc-950 dark:hover:bg-amber-400';
    const secondary =
        'inline-flex items-center rounded-md border border-stone-300 px-4 py-2 text-sm font-medium hover:bg-stone-100 dark:border-zinc-700 dark:hover:bg-zinc-800';

    return (
        <SiteLayout maxWidth="5xl">
            <Head title={`Mysticora - ${t.title}`} />

            <div className="flex flex-col gap-8">
                <section className="overflow-hidden rounded-xl border border-stone-200 bg-gradient-to-br from-[#1e1e33] via-[#212131] to-[#3a2a17] px-6 py-10 text-[#FFFFCC] sm:px-10 dark:border-zinc-800">
                    <h1 className="font-serif text-4xl tracking-tight sm:text-5xl">Mysticora</h1>
                    <p className="mt-1 text-sm tracking-wide text-amber-200/80 uppercase">{t.title}</p>

                    <blockquote className="mt-6 border-l-2 border-amber-400/60 pl-4 font-serif text-sm text-white/90 italic">
                        {t.ballad.map((line) => (
                            <span key={line} className="block">
                                {line}
                            </span>
                        ))}
                    </blockquote>

                    <p className="mt-6 max-w-2xl text-base leading-relaxed text-[#FFFFCC]/90">{t.overview}</p>

                    <div className="mt-8 flex flex-wrap gap-3">
                        {user ? (
                            <>
                                <Link href="/setup" className={primary}>
                                    {t.setup}
                                </Link>
                                <Link href="/moves" className={secondary + ' border-white/30 hover:bg-white/10'}>
                                    {t.moves}
                                </Link>
                            </>
                        ) : (
                            <>
                                <Link href="/register" className={primary}>
                                    {t.register}
                                </Link>
                                <Link href="/login" className={secondary + ' border-white/30 hover:bg-white/10'}>
                                    {t.login}
                                </Link>
                            </>
                        )}
                        <a href="/faq" className={secondary + ' border-white/30 hover:bg-white/10'}>
                            {t.faq}
                        </a>
                        <a href="/feed.xml" className={secondary + ' border-white/30 hover:bg-white/10'}>
                            {t.rss}
                        </a>
                    </div>
                </section>

                <section className={card}>
                    <h2 className="text-lg font-semibold">{t.activeGames}</h2>
                    {active_games.length === 0 ? (
                        <p className="mt-2 text-sm text-zinc-500">{t.noGames}</p>
                    ) : (
                        <ul className="mt-3 grid gap-3 sm:grid-cols-2">
                            {active_games.map((g) => (
                                <li
                                    key={g.id}
                                    className="rounded-md border border-stone-200 bg-stone-50 p-4 dark:border-zinc-800 dark:bg-zinc-900/60"
                                >
                                    <div className="flex flex-wrap items-baseline justify-between gap-2">
                                        <span className="font-serif text-lg">{gameNames.get(g.id)}</span>
                                        <span className="font-mono text-xs text-zinc-500">
                                            {t.game} #{g.id}
                                        </span>
                                    </div>
                                    {(g.date.en || g.date.de) && (
                                        <p className="mt-1 text-sm text-zinc-700 dark:text-zinc-300">
                                            {t.today}:{' '}
                                            <span className="font-medium">{isGerman ? g.date.de : g.date.en}</span>
                                        </p>
                                    )}
                                    <div className="mt-2 flex flex-wrap gap-2 text-xs">
                                        {g.trial && (
                                            <span className="rounded bg-stone-200 px-2 py-0.5 text-stone-700 dark:bg-zinc-800 dark:text-zinc-300">
                                                {t.trial}
                                            </span>
                                        )}
                                        {g.accept_new_positions && (
                                            <span className="rounded bg-amber-100 px-2 py-0.5 text-amber-900 dark:bg-amber-950/60 dark:text-amber-300">
                                                {t.open}
                                            </span>
                                        )}
                                    </div>
                                </li>
                            ))}
                        </ul>
                    )}
                </section>

                <div className="grid gap-8 lg:grid-cols-2">
                    <section className={card}>
                        <div className="flex items-baseline justify-between gap-4">
                            <h2 className="text-lg font-semibold">{t.latestNews}</h2>
                            <Link href="/news" className={sectionLink}>
                                {t.newsArchive}
                            </Link>
                        </div>
                        {news.length === 0 ? (
                            <p className="mt-2 text-sm text-zinc-500">{t.noNews}</p>
                        ) : (
                            <div className="mt-3 flex flex-col gap-4">
                                {news.map((p) => (
                                    <article key={p.id}>
                                        <p className="text-xs font-semibold text-zinc-500">
                                            {realDate(p.published_at ?? p.created_at, locale)}
                                        </p>
                                        <h3 className="font-semibold">
                                            {isGerman ? p.title_german || p.title : p.title || p.title_german}
                                        </h3>
                                        <p className="mt-1 line-clamp-4 text-sm whitespace-pre-line text-zinc-700 dark:text-zinc-300">
                                            {isGerman ? p.body_german || p.body : p.body || p.body_german}
                                        </p>
                                    </article>
                                ))}
                            </div>
                        )}
                    </section>

                    <section className={card}>
                        <div className="flex items-baseline justify-between gap-4">
                            <h2 className="text-lg font-semibold">{t.latestMoves}</h2>
                            <Link href="/news" className={sectionLink}>
                                {t.allMoves}
                            </Link>
                        </div>
                        {move_news.length === 0 ? (
                            <p className="mt-2 text-sm text-zinc-500">{t.noMoves}</p>
                        ) : (
                            <ul className="mt-3 flex flex-col gap-2 text-sm">
                                {move_news.map((m, idx) => (
                                    <li
                                        key={idx}
                                        className="flex flex-wrap justify-between gap-2 border-b border-stone-100 pb-2 last:border-0 dark:border-zinc-800"
                                    >
                                        <span>
                                            <span className="font-medium">
                                                {gameNames.get(m.game_id) ?? `${t.game} #${m.game_id}`}
                                            </span>
                                            {(m.date.en || m.date.de) && (
                                                <span className="text-zinc-500">
                                                    {' '}
                                                    · {isGerman ? m.date.de : m.date.en}
                                                </span>
                                            )}
                                        </span>
                                        <span className="font-mono text-zinc-500">
                                            {m.moves_sent_out} {t.movesSent}
                                        </span>
                                    </li>
                                ))}
                            </ul>
                        )}
                    </section>
                </div>
            </div>
        </SiteLayout>
    );
}
