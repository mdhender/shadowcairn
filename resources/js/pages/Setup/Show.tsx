import { Form, Head, Link, usePage } from '@inertiajs/react';

import SetupCharacter, { type Catalog, type CharacterDraft } from '../../components/SetupCharacter';
import SiteLayout, { useLocale } from '../../layouts/SiteLayout';

interface CheckMessage {
    scope: string;
    severity: 'ok' | 'warning' | 'error';
    message: string;
    message_german: string;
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
    catalog: Catalog;
    checks: CheckMessage[];
    has_errors: boolean;
    is_admin: boolean;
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
        submitted: 'Submitted',
        imported: 'Imported',
        unsubmit: 'Unsubmit',
        checklist: 'Validation Checklist',
        severity: { ok: 'OK', warning: 'WARNING', error: 'ERROR' },
        characters: 'Characters',
        remove: 'Remove',
        firstName: 'First name',
        familyName: 'Family name',
        addCharacter: 'Add Character',
        groupsAndUnits: 'Groups & Soldier Units',
        removeGroup: 'Remove Group',
        unit: (id: number, amount: number) => `Unit #${id}: ${amount} ${amount === 1 ? 'soldier' : 'soldiers'}`,
        type: 'Soldier type',
        experience: 'Experience',
        amount: 'Soldiers',
        minimum: 'Each group needs at least 5 soldiers. Prices are per soldier.',
        addUnit: 'Add Unit',
        noUnits: 'No units available. Check your main character’s race and people.',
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
        submitted: 'Eingereicht',
        imported: 'Importiert',
        unsubmit: 'Einreichung zurückziehen',
        checklist: 'Überprüfung der Aufbauregeln',
        severity: { ok: 'OK', warning: 'WARNUNG', error: 'FEHLER' },
        characters: 'Charaktere',
        remove: 'Löschen',
        firstName: 'Vorname',
        familyName: 'Familienname',
        addCharacter: 'Charakter erschaffen',
        groupsAndUnits: 'Gruppen & Soldatentrupps',
        removeGroup: 'Gruppe löschen',
        unit: (id: number, amount: number) => `Trupp #${id}: ${amount} ${amount === 1 ? 'Soldat' : 'Soldaten'}`,
        type: 'Soldatentyp',
        experience: 'Erfahrung',
        amount: 'Soldaten',
        minimum: 'Jede Gruppe braucht mindestens 5 Soldaten. Die Preise gelten pro Soldat.',
        addUnit: 'Trupp hinzufügen',
        noUnits: 'Keine Trupps verfügbar. Prüfe Rasse und Volk deines Hauptcharakters.',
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

export default function Show({ draft, catalog, checks, has_errors, is_admin }: Props) {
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
    const main = draft.characters.find((c) => c.is_main);
    const types = catalog.soldier_types.filter(
        (s) => s.race_id === main?.race_id && (!s.people_restriction_id || s.people_restriction_id === main.people_id),
    );
    const unitLabel = (options: Catalog['experience_levels'], id: number) => {
        const choice = options.find((option) => option.id === id);
        return choice ? localName(choice) : `#${id}`;
    };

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
                        ) : is_admin && !draft.downloaded ? (
                            <Form action={`/setup/${draft.id}/submission`} method="delete">
                                {({ processing }) => (
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="rounded-md border border-amber-500 px-3 py-1.5 font-medium text-amber-700 disabled:opacity-40 dark:text-amber-300"
                                    >
                                        {t.unsubmit}
                                    </button>
                                )}
                            </Form>
                        ) : (
                            <span className="font-medium text-emerald-700 dark:text-emerald-400">
                                {draft.downloaded ? t.imported : t.submitted}
                            </span>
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
                                [{t.severity[c.severity] ?? c.severity.toUpperCase()}]{' '}
                                {isGerman ? c.message_german || c.message : c.message}
                            </li>
                        ))}
                    </ul>
                </section>

                <section className="rounded-lg border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-[#161615]">
                    <h2 className="text-base font-semibold">
                        {t.characters} ({draft.characters.length})
                    </h2>
                    <ul className="mt-3 flex flex-col gap-2">
                        {draft.characters.map((c) => (
                            <li key={c.id} className="flex flex-col gap-1">
                                <SetupCharacter
                                    setupID={draft.id}
                                    character={c}
                                    catalog={catalog}
                                    editable={!draft.submitted}
                                    locale={locale}
                                />
                                {!draft.submitted && (!c.is_main || draft.characters.length === 1) && (
                                    <Link
                                        href={`/setup/${draft.id}/entities/character/${c.id}`}
                                        method="delete"
                                        as="button"
                                        preserveScroll
                                        className="self-end text-xs text-red-600"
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
                            resetOnSuccess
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
                                        {localName(g)} · {formatPoints(g.setup_cost, 2, locale)} {t.pts}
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
                                        <li key={u.id} className="flex items-center justify-between gap-2">
                                            <span>
                                                {t.unit(u.id, u.amount)} ·{' '}
                                                {unitLabel(catalog.soldier_types, u.soldier_type_id)} ·{' '}
                                                {unitLabel(catalog.experience_levels, u.experience_level_id)} ·{' '}
                                                {formatPoints(u.setup_cost, 2, locale)} {t.pts}
                                            </span>
                                            {!draft.submitted && (
                                                <Link
                                                    href={`/setup/${draft.id}/entities/soldier_unit/${u.id}`}
                                                    method="delete"
                                                    as="button"
                                                    preserveScroll
                                                    className="text-red-600"
                                                >
                                                    {t.remove}
                                                </Link>
                                            )}
                                        </li>
                                    ))}
                                </ul>
                                {!draft.submitted &&
                                    (types.length && catalog.experience_levels.length ? (
                                        <Form
                                            action={`/setup/${draft.id}/entities`}
                                            method="post"
                                            options={{ preserveScroll: true }}
                                            className="mt-3 flex flex-wrap items-end gap-3 border-t border-zinc-200 pt-3 text-xs dark:border-zinc-800"
                                        >
                                            {({ processing }) => (
                                                <>
                                                    <input type="hidden" name="kind" value="soldier_unit" />
                                                    <input type="hidden" name="setup_group_id" value={g.id} />
                                                    <p className="w-full text-zinc-600 dark:text-zinc-400">
                                                        {t.minimum}
                                                    </p>
                                                    {(
                                                        [
                                                            ['soldier_type_id', t.type, types],
                                                            [
                                                                'experience_level_id',
                                                                t.experience,
                                                                catalog.experience_levels,
                                                            ],
                                                        ] as const
                                                    ).map(([name, label, options]) => (
                                                        <label
                                                            key={name}
                                                            className="flex min-w-0 flex-auto flex-col gap-1"
                                                        >
                                                            {label}
                                                            <select
                                                                name={name}
                                                                required
                                                                className="rounded-md border border-zinc-300 bg-transparent px-2 py-1.5 text-sm dark:border-zinc-700"
                                                            >
                                                                {options.map((option) => (
                                                                    <option key={option.id} value={option.id}>
                                                                        {localName(option)} (+
                                                                        {formatPoints(option.cost, 2, locale)} {t.pts})
                                                                    </option>
                                                                ))}
                                                            </select>
                                                        </label>
                                                    ))}
                                                    <label className="flex flex-col gap-1">
                                                        {t.amount}
                                                        <input
                                                            name="amount"
                                                            type="number"
                                                            required
                                                            min="1"
                                                            defaultValue="5"
                                                            className="w-20 rounded-md border border-zinc-300 bg-transparent px-2 py-1.5 text-sm dark:border-zinc-700"
                                                        />
                                                    </label>
                                                    <button
                                                        type="submit"
                                                        disabled={processing}
                                                        className="rounded-md bg-[#1b1b18] px-3 py-2 font-medium text-white disabled:opacity-40 dark:bg-[#EDEDEC] dark:text-[#1b1b18]"
                                                    >
                                                        {t.addUnit}
                                                    </button>
                                                </>
                                            )}
                                        </Form>
                                    ) : (
                                        <p className="mt-2 text-xs">{t.noUnits}</p>
                                    ))}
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
