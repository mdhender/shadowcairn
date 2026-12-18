import { Form, Head, Link, usePage } from '@inertiajs/react';

import SiteLayout, { useLocale } from '../../layouts/SiteLayout';

interface CheckMessage {
    scope: string;
    severity: 'ok' | 'warning' | 'error';
    message: string;
}

interface CharacterDraft {
    id: number;
    is_main: boolean;
    first_name: string;
    family_name: string;
    class_level: number;
    setup_cost: number;
}

interface SoldierUnitDraft {
    id: number;
    soldier_type_id: number;
    experience_level_id: number;
    amount: number;
    setup_cost: number;
}

interface GroupDraft {
    id: number;
    name: string;
    name_german: string;
    setup_cost: number;
    soldier_units: SoldierUnitDraft[];
}

interface HabitationDraft {
    id: number;
    name: string;
    inhabitants: number;
    setup_cost: number;
}

interface EstateDraft {
    id: number;
    name: string;
    inhabitants: number;
    setup_cost: number;
}

interface BuildingDraft {
    id: number;
    name: string;
    name_german: string;
    building_type_id: number;
    setup_cost: number;
}

interface PositionDraft {
    id: number;
    game_id: number;
    name: string;
    name_german: string;
    submitted: boolean;
    downloaded: boolean;
    setup_points_used: number;
    max_setup_points: number;
    characters: CharacterDraft[];
    groups: GroupDraft[];
    habitations: HabitationDraft[];
    estates: EstateDraft[];
    buildings: BuildingDraft[];
}

interface Props {
    draft: PositionDraft;
    checks: CheckMessage[];
    has_errors: boolean;
}

const copy = {
    en: {
        setup: 'Setup',
        gameNumber: (id: number) => `Game #${id}`,
        used: 'Used',
        pts: 'pts',
        remaining: 'Remaining',
        allDrafts: 'All Drafts',
        submitPosition: 'Submit Position',
        unsubmit: 'Unsubmit',
        checklist: 'Validation Checklist',
        severity: { ok: 'OK', warning: 'WARNING', error: 'ERROR' },
        characters: 'Characters',
        main: '(Main)',
        level: 'Lv',
        remove: 'Remove',
        firstName: 'First name',
        familyName: 'Family name',
        addCharacter: 'Add Character',
        groupsAndUnits: 'Groups & Soldier Units',
        removeGroup: 'Remove Group',
        unit: (id: number, amount: number) => `Unit #${id}: ${amount} soldiers`,
        type: 'type',
        experience: 'exp',
        groupName: 'Group name',
        addGroup: 'Add Group',
        habitations: 'Habitations',
        estates: 'Estates',
        buildings: 'Buildings',
        population: 'pop',
    },
    de: {
        setup: 'Aufbau',
        gameNumber: (id: number) => `Spiel #${id}`,
        used: 'Verwendet',
        pts: 'Pkt.',
        remaining: 'Verbleibend',
        allDrafts: 'Alle Entwürfe',
        submitPosition: 'Position einreichen',
        unsubmit: 'Einreichung zurückziehen',
        checklist: 'Überprüfung der Aufbauregeln',
        severity: { ok: 'OK', warning: 'WARNUNG', error: 'FEHLER' },
        characters: 'Charaktere',
        main: '(Hauptcharakter)',
        level: 'Stufe',
        remove: 'Löschen',
        firstName: 'Vorname',
        familyName: 'Familienname',
        addCharacter: 'Charakter erschaffen',
        groupsAndUnits: 'Gruppen & Soldatentrupps',
        removeGroup: 'Gruppe löschen',
        unit: (id: number, amount: number) => `Soldatentrupp #${id}: ${amount} Soldaten`,
        type: 'Typ',
        experience: 'Erf.',
        groupName: 'Gruppenname',
        addGroup: 'Gruppe erschaffen',
        habitations: 'Städte',
        estates: 'Landgüter',
        buildings: 'Gebäude',
        population: 'Einw.',
    },
};

function formatPoints(value: number, digits: number, locale: 'en' | 'de'): string {
    return value.toLocaleString(locale === 'de' ? 'de-DE' : 'en-US', {
        minimumFractionDigits: digits,
        maximumFractionDigits: digits,
        useGrouping: false,
    });
}

export default function Show({ draft, checks, has_errors }: Props) {
    const locale = useLocale();
    const isGerman = locale === 'de';
    const t = copy[locale];
    const page = usePage();
    const flash = (page.props as { flash?: { toast?: unknown } }).flash;
    const toast = typeof flash?.toast === 'string' ? flash.toast : null;
    const remaining = Math.max(0, draft.max_setup_points - draft.setup_points_used);
    const localName = (item: { name: string; name_german: string }) =>
        isGerman ? item.name_german || item.name : item.name;
    const draftName = localName(draft);

    return (
        <SiteLayout maxWidth="5xl">
            <Head title={`${t.setup} · ${draftName}`} />
            <div className="flex flex-col gap-8">
                <header className="flex flex-wrap items-center justify-between gap-4 border-b border-zinc-200 pb-4 dark:border-zinc-800">
                    <div>
                        <h1 className="text-2xl font-semibold tracking-tight">{draftName}</h1>
                        <p className="text-sm text-zinc-600 dark:text-zinc-400">
                            {t.gameNumber(draft.game_id)} · {t.used} {formatPoints(draft.setup_points_used, 2, locale)}{' '}
                            / {formatPoints(draft.max_setup_points, 2, locale)} {t.pts} ({t.remaining}:{' '}
                            {formatPoints(remaining, 2, locale)})
                        </p>
                    </div>
                    <div className="flex items-center gap-2 text-sm">
                        <Link
                            href="/setup"
                            className="rounded-md border border-zinc-300 px-3 py-1.5 font-medium dark:border-zinc-700"
                        >
                            {t.allDrafts}
                        </Link>
                        {!draft.submitted ? (
                            <Form action={`/setup/${draft.id}/submission`} method="post">
                                {({ processing }) => (
                                    <button
                                        type="submit"
                                        disabled={processing || has_errors}
                                        className="rounded-md bg-emerald-700 px-3 py-1.5 font-medium text-white disabled:opacity-40"
                                    >
                                        {t.submitPosition}
                                    </button>
                                )}
                            </Form>
                        ) : (
                            <Form action={`/setup/${draft.id}/submission`} method="delete">
                                {({ processing }) => (
                                    <button
                                        type="submit"
                                        disabled={processing || draft.downloaded}
                                        className="rounded-md border border-amber-500 px-3 py-1.5 font-medium text-amber-700 disabled:opacity-40 dark:text-amber-300"
                                    >
                                        {t.unsubmit}
                                    </button>
                                )}
                            </Form>
                        )}
                    </div>
                </header>

                {toast && (
                    <div className="rounded-lg border border-emerald-300 bg-emerald-50 px-4 py-3 text-sm text-emerald-900 dark:border-emerald-800 dark:bg-emerald-950 dark:text-emerald-200">
                        {toast}
                    </div>
                )}

                <section className="rounded-lg border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-[#161615]">
                    <h2 className="text-base font-semibold">{t.checklist}</h2>
                    <ul className="mt-3 flex flex-col gap-1.5 text-sm">
                        {checks.map((c, idx) => (
                            <li
                                key={idx}
                                className={
                                    c.severity === 'error'
                                        ? 'text-red-600'
                                        : c.severity === 'warning'
                                          ? 'text-amber-600'
                                          : 'text-emerald-700 dark:text-emerald-400'
                                }
                            >
                                [{t.severity[c.severity] ?? c.severity.toUpperCase()}] {c.message}
                            </li>
                        ))}
                    </ul>
                </section>

                <section className="rounded-lg border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-[#161615]">
                    <h2 className="text-base font-semibold">
                        {t.characters} ({draft.characters.length})
                    </h2>
                    <ul className="mt-3 flex flex-col gap-2 text-sm">
                        {draft.characters.map((c) => (
                            <li
                                key={c.id}
                                className="flex items-center justify-between border-b border-zinc-100 pb-2 dark:border-zinc-800"
                            >
                                <span>
                                    {c.first_name} {c.family_name} {c.is_main ? t.main : ''} · {t.level} {c.class_level}{' '}
                                    · {formatPoints(c.setup_cost, 1, locale)} {t.pts}
                                </span>
                                {!draft.submitted && (
                                    <Link
                                        href={`/setup/${draft.id}/entities/character/${c.id}`}
                                        method="delete"
                                        as="button"
                                        className="text-xs text-red-600"
                                    >
                                        {t.remove}
                                    </Link>
                                )}
                            </li>
                        ))}
                    </ul>
                    {!draft.submitted && (
                        <Form
                            action={`/setup/${draft.id}/entities`}
                            method="post"
                            className="mt-3 flex flex-wrap gap-2"
                        >
                            {({ processing }) => (
                                <>
                                    <input type="hidden" name="kind" value="character" />
                                    <input
                                        name="first_name"
                                        required
                                        placeholder={t.firstName}
                                        className="rounded-md border border-zinc-300 bg-transparent px-2 py-1 text-sm dark:border-zinc-700"
                                    />
                                    <input
                                        name="family_name"
                                        placeholder={t.familyName}
                                        className="rounded-md border border-zinc-300 bg-transparent px-2 py-1 text-sm dark:border-zinc-700"
                                    />
                                    <input
                                        name="class_level"
                                        type="number"
                                        defaultValue="1"
                                        min={1}
                                        className="w-20 rounded-md border border-zinc-300 bg-transparent px-2 py-1 text-sm dark:border-zinc-700"
                                    />
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="rounded-md bg-[#1b1b18] px-3 py-1 text-xs font-medium text-white dark:bg-[#EDEDEC] dark:text-[#1b1b18]"
                                    >
                                        {t.addCharacter}
                                    </button>
                                </>
                            )}
                        </Form>
                    )}
                </section>

                <section className="rounded-lg border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-[#161615]">
                    <h2 className="text-base font-semibold">
                        {t.groupsAndUnits} ({draft.groups.length})
                    </h2>
                    <ul className="mt-3 flex flex-col gap-3 text-sm">
                        {draft.groups.map((g) => (
                            <li key={g.id} className="rounded-md border border-zinc-200 p-3 dark:border-zinc-800">
                                <div className="flex items-center justify-between">
                                    <span className="font-medium">
                                        {localName(g)} · {formatPoints(g.setup_cost, 1, locale)} {t.pts}
                                    </span>
                                    {!draft.submitted && (
                                        <Link
                                            href={`/setup/${draft.id}/entities/group/${g.id}`}
                                            method="delete"
                                            as="button"
                                            className="text-xs text-red-600"
                                        >
                                            {t.removeGroup}
                                        </Link>
                                    )}
                                </div>
                                <ul className="mt-2 ml-4 flex flex-col gap-1 text-xs text-zinc-600 dark:text-zinc-400">
                                    {g.soldier_units.map((u) => (
                                        <li key={u.id}>
                                            {t.unit(u.id, u.amount)} ({t.type} {u.soldier_type_id}, {t.experience}{' '}
                                            {u.experience_level_id}) · {formatPoints(u.setup_cost, 1, locale)} {t.pts}
                                        </li>
                                    ))}
                                </ul>
                            </li>
                        ))}
                    </ul>
                    {!draft.submitted && (
                        <Form
                            action={`/setup/${draft.id}/entities`}
                            method="post"
                            className="mt-3 flex flex-wrap gap-2"
                        >
                            {({ processing }) => (
                                <>
                                    <input type="hidden" name="kind" value="group" />
                                    <input
                                        name="name"
                                        required
                                        placeholder={t.groupName}
                                        className="rounded-md border border-zinc-300 bg-transparent px-2 py-1 text-sm dark:border-zinc-700"
                                    />
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="rounded-md bg-[#1b1b18] px-3 py-1 text-xs font-medium text-white dark:bg-[#EDEDEC] dark:text-[#1b1b18]"
                                    >
                                        {t.addGroup}
                                    </button>
                                </>
                            )}
                        </Form>
                    )}
                </section>

                <div className="grid grid-cols-1 gap-4 md:grid-cols-3">
                    <section className="rounded-lg border border-zinc-200 bg-white p-4 dark:border-zinc-800 dark:bg-[#161615]">
                        <h2 className="text-sm font-semibold">
                            {t.habitations} ({draft.habitations.length})
                        </h2>
                        <ul className="mt-2 flex flex-col gap-1 text-xs">
                            {draft.habitations.map((h) => (
                                <li key={h.id}>
                                    {h.name} ({h.inhabitants} {t.population}) · {formatPoints(h.setup_cost, 1, locale)}{' '}
                                    {t.pts}
                                </li>
                            ))}
                        </ul>
                    </section>
                    <section className="rounded-lg border border-zinc-200 bg-white p-4 dark:border-zinc-800 dark:bg-[#161615]">
                        <h2 className="text-sm font-semibold">
                            {t.estates} ({draft.estates.length})
                        </h2>
                        <ul className="mt-2 flex flex-col gap-1 text-xs">
                            {draft.estates.map((e) => (
                                <li key={e.id}>
                                    {e.name} ({e.inhabitants} {t.population}) · {formatPoints(e.setup_cost, 1, locale)}{' '}
                                    {t.pts}
                                </li>
                            ))}
                        </ul>
                    </section>
                    <section className="rounded-lg border border-zinc-200 bg-white p-4 dark:border-zinc-800 dark:bg-[#161615]">
                        <h2 className="text-sm font-semibold">
                            {t.buildings} ({draft.buildings.length})
                        </h2>
                        <ul className="mt-2 flex flex-col gap-1 text-xs">
                            {draft.buildings.map((b) => (
                                <li key={b.id}>
                                    {localName(b)} · {formatPoints(b.setup_cost, 1, locale)} {t.pts}
                                </li>
                            ))}
                        </ul>
                    </section>
                </div>
            </div>
        </SiteLayout>
    );
}
