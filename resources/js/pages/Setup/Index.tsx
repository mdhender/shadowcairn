import { Form, Head, Link } from '@inertiajs/react';

import SiteLayout, { useLocale } from '../../layouts/SiteLayout';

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

const copy = {
    en: {
        headTitle: 'Setup System',
        title: 'Position Setup System',
        intro: 'Spend setup points to design your starting characters, groups, habitations, estates, buildings, and soldiers.',
        newDraft: 'Start a New Position Draft',
        limit: 'You can have one position per game. Starting a draft reserves your place.',
        noGames: 'No games are available for a new draft.',
        game: 'Game',
        gameOption: (id: number, points: string) => `Game #${id} (${points} pts)`,
        positionName: 'Position Name',
        namePlaceholder: 'The Silver Company',
        creating: 'Creating…',
        createDraft: 'Create Draft',
        yourDrafts: 'Your Setup Drafts',
        noDrafts: 'No setup drafts yet.',
        draftNumber: (id: number) => `Draft #${id}`,
        gameNumber: (id: number) => `Game #${id}`,
        pts: 'pts',
        imported: 'Imported',
        submitted: 'Submitted',
        draft: 'Draft',
        openBuilder: 'Open Builder',
    },
    de: {
        headTitle: 'Aufbausystem',
        title: 'Aufbausystem für Positionen',
        intro: 'Setze deine Aufstellungspunkte ein, um deine Startcharaktere, Gruppen, Städte, Landgüter, Gebäude und Soldaten zu gestalten.',
        newDraft: 'Neuen Positionsentwurf anlegen',
        limit: 'Du kannst pro Spiel eine Position haben. Schon der Entwurf reserviert deinen Platz.',
        noGames: 'Für einen neuen Entwurf steht kein Spiel zur Verfügung.',
        game: 'Spiel',
        gameOption: (id: number, points: string) => `Spiel #${id} (${points} Pkt.)`,
        positionName: 'Positionsname',
        namePlaceholder: 'Die Silberne Kompanie',
        creating: 'Wird angelegt…',
        createDraft: 'Entwurf anlegen',
        yourDrafts: 'Deine Aufbauentwürfe',
        noDrafts: 'Noch keine Aufbauentwürfe.',
        draftNumber: (id: number) => `Entwurf #${id}`,
        gameNumber: (id: number) => `Spiel #${id}`,
        pts: 'Pkt.',
        imported: 'Importiert',
        submitted: 'Eingereicht',
        draft: 'Entwurf',
        openBuilder: 'Aufbau öffnen',
    },
};

function formatPoints(value: number, digits: number, locale: 'en' | 'de'): string {
    return value.toLocaleString(locale === 'de' ? 'de-DE' : 'en-US', {
        minimumFractionDigits: digits,
        maximumFractionDigits: digits,
        useGrouping: false,
    });
}

export default function Index({ positions, games, is_admin }: Props) {
    const locale = useLocale();
    const isGerman = locale === 'de';
    const t = copy[locale];

    return (
        <SiteLayout maxWidth="5xl">
            <Head title={t.headTitle} />
            <div className="flex flex-col gap-8">
                <header className="border-b border-zinc-200 pb-4 dark:border-zinc-800">
                    <h1 className="text-2xl font-semibold tracking-tight">{t.title}</h1>
                    <p className="text-sm text-zinc-600 dark:text-zinc-400">{t.intro}</p>
                </header>

                <section className="rounded-lg border border-zinc-200 bg-white p-6 dark:border-zinc-800 dark:bg-[#161615]">
                    <h2 className="text-lg font-semibold">{t.newDraft}</h2>
                    {!is_admin && <p className="mt-2 text-sm text-zinc-600 dark:text-zinc-400">{t.limit}</p>}
                    {games.length === 0 ? (
                        <p className="mt-2 text-sm">{t.noGames}</p>
                    ) : (
                        <Form action="/setup" method="post" className="mt-4 flex flex-wrap items-end gap-3">
                            {({ errors, processing }) => (
                                <>
                                    <div className="flex flex-col gap-1">
                                        <label htmlFor="game_id" className="text-xs font-medium">
                                            {t.game}
                                        </label>
                                        <select
                                            id="game_id"
                                            name="game_id"
                                            defaultValue={String(
                                                (games.find((g) => g.accept_new_positions) ?? games[0])?.id ?? '',
                                            )}
                                            className="rounded-md border border-zinc-300 bg-transparent px-3 py-1.5 text-sm dark:border-zinc-700"
                                        >
                                            {games.map((g) => (
                                                <option key={g.id} value={g.id}>
                                                    {t.gameOption(
                                                        g.id,
                                                        g.setup_points.toLocaleString(isGerman ? 'de-DE' : 'en-US', {
                                                            useGrouping: false,
                                                        }),
                                                    )}
                                                </option>
                                            ))}
                                        </select>
                                        {errors.game_id && <p className="text-xs text-red-600">{errors.game_id}</p>}
                                    </div>
                                    <div className="flex grow flex-col gap-1">
                                        <label htmlFor="name" className="text-xs font-medium">
                                            {t.positionName}
                                        </label>
                                        <input
                                            id="name"
                                            name="name"
                                            required
                                            placeholder={t.namePlaceholder}
                                            className="rounded-md border border-zinc-300 bg-transparent px-3 py-1.5 text-sm dark:border-zinc-700"
                                        />
                                        {errors.name && <p className="text-xs text-red-600">{errors.name}</p>}
                                    </div>
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="rounded-md bg-[#1b1b18] px-4 py-1.5 text-sm font-medium text-white dark:bg-[#EDEDEC] dark:text-[#1b1b18]"
                                    >
                                        {processing ? t.creating : t.createDraft}
                                    </button>
                                </>
                            )}
                        </Form>
                    )}
                </section>

                <section className="rounded-lg border border-zinc-200 bg-white p-6 dark:border-zinc-800 dark:bg-[#161615]">
                    <h2 className="text-lg font-semibold">{t.yourDrafts}</h2>
                    {positions.length === 0 ? (
                        <p className="mt-2 text-sm text-zinc-500">{t.noDrafts}</p>
                    ) : (
                        <ul className="mt-4 flex flex-col gap-3">
                            {positions.map((p) => (
                                <li
                                    key={p.id}
                                    className="flex flex-wrap items-center justify-between gap-4 rounded-md border border-zinc-200 p-4 dark:border-zinc-800"
                                >
                                    <div>
                                        <p className="font-medium">
                                            {(isGerman ? p.name_german || p.name : p.name || p.name_german) ||
                                                t.draftNumber(p.id)}
                                        </p>
                                        <p className="text-xs text-zinc-500">
                                            {t.gameNumber(p.game_id)} · {formatPoints(p.setup_points_used, 1, locale)} /{' '}
                                            {formatPoints(p.max_setup_points, 1, locale)} {t.pts} ·{' '}
                                            {p.downloaded ? t.imported : p.submitted ? t.submitted : t.draft}
                                        </p>
                                    </div>
                                    <Link
                                        href={`/setup/${p.id}`}
                                        className="rounded-md border border-zinc-300 px-3 py-1.5 text-sm font-medium hover:bg-zinc-100 dark:border-zinc-700 dark:hover:bg-zinc-800"
                                    >
                                        {t.openBuilder}
                                    </Link>
                                </li>
                            ))}
                        </ul>
                    )}
                </section>
            </div>
        </SiteLayout>
    );
}
