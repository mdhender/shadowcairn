import { Head, Link } from '@inertiajs/react';

import SiteLayout, { useLocale } from '../../layouts/SiteLayout';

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

const copy = {
    en: {
        headTitle: 'Turn Reports',
        title: 'Position Reports',
        intro: 'Select a position to inspect its latest Mysticora turn report.',
        noPositions: 'No positions are linked to your account yet.',
        positionNumber: (id: number) => `Position #${id}`,
        game: 'Game',
    },
    de: {
        headTitle: 'Auswertungen',
        title: 'Auswertungen deiner Positionen',
        intro: 'Wähle eine Position, um ihre neueste Mysticora-Auswertung anzusehen.',
        noPositions: 'Mit deinem Konto sind noch keine Positionen verknüpft.',
        positionNumber: (id: number) => `Position #${id}`,
        game: 'Spiel',
    },
};

export default function Index({ positions }: Props) {
    const locale = useLocale();
    const isGerman = locale === 'de';
    const t = copy[locale];

    return (
        <SiteLayout maxWidth="4xl">
            <Head title={t.headTitle} />
            <div className="flex flex-col gap-6">
                <header className="border-b border-zinc-200 pb-4 dark:border-zinc-800">
                    <div className="flex flex-col gap-1">
                        <h1 className="text-2xl font-semibold tracking-tight">{t.title}</h1>
                        <p className="text-sm text-zinc-600 dark:text-zinc-400">{t.intro}</p>
                    </div>
                </header>

                {positions.length === 0 ? (
                    <p className="rounded-lg border border-zinc-200 bg-white p-6 text-sm text-zinc-600 dark:border-zinc-800 dark:bg-[#161615] dark:text-zinc-400">
                        {t.noPositions}
                    </p>
                ) : (
                    <ul className="flex flex-col gap-3">
                        {positions.map((pos) => {
                            const displayName =
                                (isGerman ? pos.name_german || pos.name : pos.name || pos.name_german) ||
                                t.positionNumber(pos.id);
                            const baseUrl = `/games/${pos.game_id}/positions/${pos.id}/report`;
                            return (
                                <li
                                    key={`${pos.game_id}-${pos.id}`}
                                    className="flex flex-wrap items-center justify-between gap-4 rounded-lg border border-zinc-200 bg-white p-4 dark:border-zinc-800 dark:bg-[#161615]"
                                >
                                    <div className="flex flex-col gap-0.5">
                                        <span className="font-medium">{displayName}</span>
                                        <span className="text-xs text-zinc-500 dark:text-zinc-400">
                                            {t.game} {pos.game_id} · {t.positionNumber(pos.id)}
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
            </div>
        </SiteLayout>
    );
}
