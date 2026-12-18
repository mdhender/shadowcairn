import { Form, Head, Link, usePage } from '@inertiajs/react';

import SiteLayout from '../../layouts/SiteLayout';

interface ObjectSummary {
    object_type: number;
    object_type_name: string;
    object_id: number;
    name: string;
    location: string;
}

interface CharacterSkill {
    skill_id: number;
    name: string;
    effective_level: number;
}

interface InventoryItem {
    item_id: number;
    name: string;
    amount: number;
    condition: number;
    total_weight: number;
}

interface CharacterLang {
    language_id: number;
    name: string;
    fluent: boolean;
    literate: boolean;
}

interface CharacterRumor {
    rumor_id: number;
    text: string;
    secrecy_level: number;
}

interface SpellSymbolEntry {
    spell_symbol_id: number;
    memory_cost: number;
}

interface Attributes {
    charisma: number;
    intelligence: number;
    supernaturalism: number;
    willpower: number;
    morality: number;
    consistency: number;
    loyalty: number;
    agility: number;
    beauty: number;
    constitution: number;
    life: number;
    quickness: number;
    strength: number;
    perception: number;
}

interface CharacterReport {
    id: number;
    name_presented: string;
    first_name: string;
    family_name: string;
    appellation: string;
    body_location: string;
    soul_location: string;
    character_class: string;
    class_level: number;
    race: string;
    people: string;
    faith: string;
    sex: string;
    social_class: string;
    title_of_choice: string;
    controlling_character: string;
    age: number;
    health: number;
    freshness: number;
    attributes: Attributes;
    divine_grace: number;
    prestige: number;
    power: number;
    authority: number;
    wealth: number;
    imprisoned: boolean;
    appearance_text: string;
    background_text: string;
    greeting_text: string;
    summary_description: string;
    skills: CharacterSkill[] | null;
    items: InventoryItem[] | null;
    languages: CharacterLang[] | null;
    rumors: CharacterRumor[] | null;
    traits: string[] | null;
    spell_symbols: SpellSymbolEntry[] | null;
    titles: string[] | null;
}

interface GroupMember {
    character_id: number;
    name_presented: string;
    imprisoned: boolean;
    current_health: number;
}

interface GroupReport {
    id: number;
    name: string;
    location: string;
    leading_character: string;
    strategy: string;
    default_strategy: string;
    morale: number;
    summary_description: string;
    members: GroupMember[] | null;
    items: InventoryItem[] | null;
}

interface OrderReport {
    id: number;
    order_name: string;
    execution_status: string;
    module_day: number;
    module_day_fancy: string;
    presentation_line: string;
}

interface EventReport {
    id: number;
    report_type_id: number;
    module_day: number;
    module_day_fancy: string;
    text: string;
    non_proportional_font: boolean;
}

interface PositionReport {
    game_id: number;
    position_id: number;
    position_name: string;
    lang: string;
    report_date: number;
    report_date_fancy: string;
    main_character: string;
    summary: ObjectSummary[] | null;
    characters: CharacterReport[] | null;
    groups: GroupReport[] | null;
    orders: OrderReport[] | null;
    events: EventReport[] | null;
}

interface Props {
    report: PositionReport;
}

export default function Show({ report }: Props) {
    const page = usePage();
    const flash = (page.flash ?? {}) as Record<string, unknown>;
    const toast = typeof flash.toast === 'string' ? flash.toast : null;
    const isGerman = report.lang.toUpperCase() === 'GERMAN';
    const baseUrl = `/games/${report.game_id}/positions/${report.position_id}/report`;

    const summary = report.summary ?? [];
    const characters = report.characters ?? [];
    const groups = report.groups ?? [];
    const orders = report.orders ?? [];
    const events = report.events ?? [];

    return (
        <SiteLayout maxWidth="5xl">
            <Head
                title={`${report.position_name || (isGerman ? `Position Nr. ${report.position_id}` : `Position #${report.position_id}`)} — ${report.report_date_fancy}`}
            />
            <div className="flex flex-col gap-8">
                <header className="flex flex-wrap items-start justify-between gap-4 border-b border-zinc-200 pb-5 dark:border-zinc-800">
                    <div className="flex flex-col gap-1">
                        <Link
                            href="/reports"
                            className="text-xs font-medium text-zinc-500 hover:underline dark:text-zinc-400"
                        >
                            ← {isGerman ? 'Alle Positionen' : 'All positions'}
                        </Link>
                        <h1 className="text-2xl font-semibold tracking-tight">
                            {report.position_name ||
                                (isGerman ? `Position Nr. ${report.position_id}` : `Position #${report.position_id}`)}
                        </h1>
                        <p className="text-sm text-zinc-600 dark:text-zinc-400">
                            {isGerman ? 'Spiel' : 'Game'} {report.game_id} · Position {isGerman ? 'Nr. ' : '#'}
                            {report.position_id} · {report.report_date_fancy}
                        </p>
                    </div>

                    <div className="flex flex-wrap items-center gap-2 text-sm">
                        <Link
                            href={`${baseUrl}?lang=en`}
                            className={`rounded-md border px-3 py-1.5 font-medium ${
                                !isGerman
                                    ? 'border-zinc-900 bg-zinc-900 text-white dark:border-zinc-100 dark:bg-zinc-100 dark:text-zinc-900'
                                    : 'border-zinc-300 hover:bg-zinc-100 dark:border-zinc-700 dark:hover:bg-zinc-800'
                            }`}
                        >
                            English
                        </Link>
                        <Link
                            href={`${baseUrl}?lang=de`}
                            className={`rounded-md border px-3 py-1.5 font-medium ${
                                isGerman
                                    ? 'border-zinc-900 bg-zinc-900 text-white dark:border-zinc-100 dark:bg-zinc-100 dark:text-zinc-900'
                                    : 'border-zinc-300 hover:bg-zinc-100 dark:border-zinc-700 dark:hover:bg-zinc-800'
                            }`}
                        >
                            Deutsch
                        </Link>
                        <Form action={`${baseUrl}/deliveries?lang=${isGerman ? 'de' : 'en'}`} method="post">
                            {({ processing }) => (
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="rounded-md bg-amber-700 px-3 py-1.5 font-medium text-white hover:bg-amber-800 disabled:opacity-60"
                                >
                                    {processing
                                        ? isGerman
                                            ? 'Wird gesendet…'
                                            : 'Sending…'
                                        : isGerman
                                          ? 'Per E-Mail senden'
                                          : 'Email Report'}
                                </button>
                            )}
                        </Form>
                    </div>
                </header>

                {toast && (
                    <div className="rounded-lg border border-emerald-300 bg-emerald-50 px-4 py-3 text-sm text-emerald-900 dark:border-emerald-800 dark:bg-emerald-950/40 dark:text-emerald-200">
                        {toast}
                    </div>
                )}

                <section className="flex flex-col gap-3">
                    <h2 className="text-lg font-semibold">
                        {isGerman ? 'Übersicht' : 'Position Summary'} ({summary.length})
                    </h2>
                    <div className="overflow-x-auto rounded-lg border border-zinc-200 bg-white dark:border-zinc-800 dark:bg-[#161615]">
                        <table className="w-full text-left text-sm">
                            <thead className="border-b border-zinc-200 bg-zinc-50 text-xs uppercase text-zinc-500 dark:border-zinc-800 dark:bg-zinc-900/50 dark:text-zinc-400">
                                <tr>
                                    <th className="px-4 py-2.5">{isGerman ? 'Typ' : 'Type'}</th>
                                    <th className="px-4 py-2.5">ID</th>
                                    <th className="px-4 py-2.5">Name</th>
                                    <th className="px-4 py-2.5">{isGerman ? 'Ort' : 'Location'}</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-zinc-200 dark:divide-zinc-800">
                                {summary.map((row) => (
                                    <tr key={`${row.object_type}-${row.object_id}`}>
                                        <td className="px-4 py-2 text-zinc-600 dark:text-zinc-400">
                                            {row.object_type_name}
                                        </td>
                                        <td className="px-4 py-2 font-mono text-xs">{row.object_id}</td>
                                        <td className="px-4 py-2 font-medium">{row.name || '—'}</td>
                                        <td className="px-4 py-2 text-zinc-600 dark:text-zinc-400">
                                            {row.location || '—'}
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                </section>

                {events.length > 0 && (
                    <section className="flex flex-col gap-3">
                        <h2 className="text-lg font-semibold">
                            {isGerman ? 'Ereignisse' : 'Events'} ({events.length})
                        </h2>
                        <div className="flex flex-col gap-3">
                            {events.map((ev) => (
                                <article
                                    key={ev.id}
                                    className="rounded-lg border border-zinc-200 bg-white p-4 dark:border-zinc-800 dark:bg-[#161615]"
                                >
                                    <div className="mb-1 text-xs font-medium text-zinc-500 dark:text-zinc-400">
                                        {ev.module_day_fancy}
                                    </div>
                                    <p
                                        className={`whitespace-pre-line text-sm ${ev.non_proportional_font ? 'font-mono' : ''}`}
                                    >
                                        {ev.text}
                                    </p>
                                </article>
                            ))}
                        </div>
                    </section>
                )}

                {characters.length > 0 && (
                    <section className="flex flex-col gap-3">
                        <h2 className="text-lg font-semibold">
                            {isGerman ? 'Charaktere' : 'Characters'} ({characters.length})
                        </h2>
                        <div className="flex flex-col gap-4">
                            {characters.map((c) => (
                                <CharacterCard key={c.id} character={c} isGerman={isGerman} />
                            ))}
                        </div>
                    </section>
                )}

                {groups.length > 0 && (
                    <section className="flex flex-col gap-3">
                        <h2 className="text-lg font-semibold">
                            {isGerman ? 'Gruppen' : 'Groups'} ({groups.length})
                        </h2>
                        <div className="flex flex-col gap-4">
                            {groups.map((g) => (
                                <article
                                    key={g.id}
                                    className="flex flex-col gap-2 rounded-lg border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-[#161615]"
                                >
                                    <div className="flex flex-wrap items-baseline justify-between gap-2">
                                        <h3 className="text-base font-semibold">
                                            {g.name || (isGerman ? `Gruppe Nr. ${g.id}` : `Group #${g.id}`)}{' '}
                                            <span className="font-mono text-xs font-normal text-zinc-500">
                                                ({isGerman ? `Nr. ${g.id}` : `#${g.id}`})
                                            </span>
                                        </h3>
                                        <span className="text-xs text-zinc-500 dark:text-zinc-400">{g.location}</span>
                                    </div>
                                    <p className="text-sm text-zinc-700 dark:text-zinc-300">{g.summary_description}</p>
                                    {g.members && g.members.length > 0 && (
                                        <div className="flex flex-wrap gap-1.5 pt-1">
                                            {g.members.map((m) => (
                                                <span
                                                    key={m.character_id}
                                                    className="rounded bg-zinc-100 px-2 py-0.5 text-xs dark:bg-zinc-800"
                                                >
                                                    {m.name_presented}
                                                </span>
                                            ))}
                                        </div>
                                    )}
                                </article>
                            ))}
                        </div>
                    </section>
                )}

                {orders.length > 0 && (
                    <section className="flex flex-col gap-3">
                        <h2 className="text-lg font-semibold">
                            {isGerman ? 'Geplante Befehle' : 'Scheduled Orders'} ({orders.length})
                        </h2>
                        <ul className="flex flex-col gap-2">
                            {orders.map((o) => (
                                <li
                                    key={o.id}
                                    className="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-zinc-200 bg-white px-4 py-2.5 text-sm dark:border-zinc-800 dark:bg-[#161615]"
                                >
                                    <span className="font-mono text-xs">{o.presentation_line || o.order_name}</span>
                                    <span className="text-xs text-zinc-500 dark:text-zinc-400">
                                        {o.module_day_fancy} · {o.execution_status}
                                    </span>
                                </li>
                            ))}
                        </ul>
                    </section>
                )}
            </div>
        </SiteLayout>
    );
}

const characterLabels = {
    en: {
        characterClass: 'Class',
        classLevel: 'Class Level',
        sex: 'Sex',
        age: 'Age',
        firstName: 'First Name',
        familyName: 'Family Name',
        appellation: 'Appellation',
        race: 'Race',
        faith: 'Faith',
        people: 'People',
        socialClass: 'Social Class',
        appearanceText: 'Appearance Text',
        backgroundText: 'Background Text',
        greetingText: 'Greeting Text',
        location: 'Location',
        soulLocation: 'Location of Soul',
        health: 'Current Health',
        freshness: 'Current Freshness',
        titleOfChoice: 'Title Of Choice',
        controllingCharacter: 'Controlling Character',
        charisma: 'Charisma',
        intelligence: 'Intelligence',
        supernaturalism: 'Supernaturalism',
        willpower: 'Willpower',
        morality: 'Morality',
        consistency: 'Consistency',
        loyalty: 'Loyalty',
        agility: 'Agility',
        beauty: 'Beauty',
        constitution: 'Constitution',
        life: 'Life',
        quickness: 'Quickness',
        strength: 'Strength',
        perception: 'Perception',
        divineGrace: 'Divine Grace',
        prestige: 'Prestige',
        // INTENT: examrpts/character.pdf labels power a second "Willpower" ("Willenskraft"); see #24.
        power: 'Power',
        authority: 'Authority',
        wealth: 'Wealth',
        imprisoned: 'Imprisoned?',
        yes: 'yes',
        no: 'no',
        skills: 'Skills',
        effectiveLevel: 'Effective Level',
        possession: 'Possession',
        amount: 'Amount',
        condition: 'Condition',
        weight: 'Weight',
        languages: 'Languages',
        literate: 'Read/Write?',
        fluent: 'Fluent?',
        traits: 'Character Traits',
        spellSymbols: 'Spell Symbols',
        spellSymbol: (id: number) => `spell symbol #${id}`,
        memoryCost: 'memory cost',
        titles: 'Titles',
    },
    de: {
        characterClass: 'Klasse',
        classLevel: 'Klassenstufe',
        sex: 'Geschlecht',
        age: 'Alter',
        firstName: 'Vorname',
        familyName: 'Familienname',
        appellation: 'Beiname',
        race: 'Rasse',
        faith: 'Glaube',
        people: 'Volk',
        socialClass: 'Stand',
        appearanceText: 'Erscheinungstext',
        backgroundText: 'Hintergrundbeschreibung',
        greetingText: 'Begrüßung',
        location: 'Aufenthaltsort',
        soulLocation: 'Aufenthaltsort der Seele',
        health: 'momentane Gesundheit',
        freshness: 'momentane Frische',
        titleOfChoice: 'Titel der Wahl',
        controllingCharacter: 'Dienstherr',
        charisma: 'Charisma',
        intelligence: 'Intelligenz',
        supernaturalism: 'Übernatürlichkeit',
        willpower: 'Willenskraft',
        morality: 'Moralität',
        consistency: 'Beständigkeit',
        loyalty: 'Loyalität',
        agility: 'Geschicklichkeit',
        beauty: 'Schönheit',
        constitution: 'Konstitution',
        life: 'Lebenskraft',
        quickness: 'Schnelligkeit',
        strength: 'Stärke',
        perception: 'Sinnesschärfe',
        divineGrace: 'göttliche Gnade',
        prestige: 'Prestige',
        power: 'Macht',
        authority: 'Autorität',
        wealth: 'Reichtum',
        imprisoned: 'gefangen?',
        yes: 'ja',
        no: 'nein',
        skills: 'Fertigkeiten',
        effectiveLevel: 'effektive Stufe',
        possession: 'Besitz',
        amount: 'Menge',
        condition: 'Zustand',
        weight: 'Gewicht',
        languages: 'Sprachen',
        literate: 'lesen/schreiben',
        fluent: 'fließend',
        traits: 'Charakterzüge',
        spellSymbols: 'Zaubersymbole',
        spellSymbol: (id: number) => `Zaubersymbol Nr. ${id}`,
        memoryCost: 'Gedächtniskosten',
        titles: 'Titel',
    },
};

const attributeOrder: (keyof Attributes)[] = [
    'charisma',
    'intelligence',
    'supernaturalism',
    'willpower',
    'morality',
    'consistency',
    'loyalty',
    'agility',
    'beauty',
    'constitution',
    'life',
    'quickness',
    'strength',
    'perception',
];

function formatReportNumber(value: number, isGerman: boolean, digits?: number, maxDigits?: number): string {
    return value.toLocaleString(isGerman ? 'de-DE' : 'en-US', {
        minimumFractionDigits: digits ?? 0,
        maximumFractionDigits: digits ?? maxDigits ?? 6,
    });
}

function Field({ label, value, wide }: { label: string; value: React.ReactNode; wide?: boolean }) {
    return (
        <div className={`flex flex-col gap-0.5 ${wide ? 'col-span-2' : ''}`}>
            <dt className="text-xs text-zinc-500 dark:text-zinc-400">{label}</dt>
            <dd className="text-sm font-medium">{value === '' || value === null ? '—' : value}</dd>
        </div>
    );
}

function TextBlock({ label, text }: { label: string; text: string }) {
    if (!text) {
        return null;
    }
    return (
        <div className="flex flex-col gap-0.5">
            <h4 className="text-xs text-zinc-500 dark:text-zinc-400">{label}</h4>
            <p className="whitespace-pre-line text-sm text-zinc-700 dark:text-zinc-300">{text}</p>
        </div>
    );
}

const fieldGrid = 'grid grid-cols-2 gap-x-6 gap-y-3 sm:grid-cols-4';
const subTable = 'w-full self-start text-left text-sm';
const subHead = 'text-xs font-normal text-zinc-500 dark:text-zinc-400';

function CharacterCard({ character: c, isGerman }: { character: CharacterReport; isGerman: boolean }) {
    const l = isGerman ? characterLabels.de : characterLabels.en;
    const num = (v: number, digits?: number, maxDigits?: number) => formatReportNumber(v, isGerman, digits, maxDigits);
    const percent = (fraction: number) => `${num(fraction * 100, 2)}%`;
    const skills = c.skills ?? [];
    const items = c.items ?? [];
    const languages = c.languages ?? [];
    const traits = c.traits ?? [];
    const spellSymbols = c.spell_symbols ?? [];
    const titles = c.titles ?? [];

    return (
        <article className="flex flex-col gap-5 rounded-lg border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-[#161615]">
            <div className="flex flex-wrap items-baseline justify-between gap-2">
                <h3 className="text-base font-semibold">
                    {c.name_presented}{' '}
                    <span className="font-mono text-xs font-normal text-zinc-500">
                        ({isGerman ? `Nr. ${c.id}` : `#${c.id}`})
                    </span>
                </h3>
                <span className="text-xs text-zinc-500 dark:text-zinc-400">{c.body_location}</span>
            </div>

            <dl className={fieldGrid}>
                <Field label={l.characterClass} value={c.character_class} />
                <Field label={l.classLevel} value={num(c.class_level, 2)} />
                <Field label={l.sex} value={c.sex} />
                <Field label={l.age} value={num(c.age, 2)} />
                <Field label={l.firstName} value={c.first_name} />
                <Field label={l.familyName} value={c.family_name} />
                <Field label={l.appellation} value={c.appellation} />
                <Field label={l.race} value={c.race} />
                <Field label={l.faith} value={c.faith} />
                <Field label={l.people} value={c.people} />
                <Field label={l.socialClass} value={c.social_class} />
            </dl>

            <TextBlock label={l.appearanceText} text={c.appearance_text} />
            <TextBlock label={l.backgroundText} text={c.background_text} />
            <TextBlock label={l.greetingText} text={c.greeting_text} />

            <dl className={fieldGrid}>
                <Field label={l.location} value={c.body_location} wide />
                {c.soul_location !== c.body_location && <Field label={l.soulLocation} value={c.soul_location} wide />}
                <Field label={l.health} value={percent(c.health)} />
                <Field label={l.freshness} value={percent(c.freshness)} />
                <Field label={l.titleOfChoice} value={c.title_of_choice} />
                <Field label={l.controllingCharacter} value={c.controlling_character} />
            </dl>

            <dl className="grid grid-cols-2 gap-x-6 gap-y-3 sm:grid-cols-5">
                {attributeOrder.map((key) => (
                    <Field key={key} label={l[key]} value={num(c.attributes[key], 2)} />
                ))}
                <Field label={l.divineGrace} value={num(c.divine_grace, 2)} />
                <Field label={l.prestige} value={num(c.prestige)} />
                <Field label={l.power} value={num(c.power)} />
                <Field label={l.authority} value={num(c.authority)} />
                <Field label={l.wealth} value={num(c.wealth, 2)} />
                <Field label={l.imprisoned} value={c.imprisoned ? l.yes : l.no} />
            </dl>

            <div className="grid gap-5 md:grid-cols-[minmax(0,2fr)_minmax(0,3fr)]">
                <table className={subTable}>
                    <thead>
                        <tr>
                            <th className={subHead}>{l.skills}</th>
                            <th className={`${subHead} text-right`}>{l.effectiveLevel}</th>
                        </tr>
                    </thead>
                    <tbody>
                        {skills.map((s) => (
                            <tr key={s.skill_id}>
                                <td className="py-0.5">{s.name}</td>
                                <td className="py-0.5 text-right tabular-nums">{num(s.effective_level, 2)}</td>
                            </tr>
                        ))}
                    </tbody>
                </table>
                <table className={subTable}>
                    <thead>
                        <tr>
                            <th className={subHead}>{l.possession}</th>
                            <th className={`${subHead} text-right`}>{l.amount}</th>
                            <th className={`${subHead} text-right`}>{l.condition}</th>
                            <th className={`${subHead} text-right`}>{l.weight}</th>
                        </tr>
                    </thead>
                    <tbody>
                        {items.map((it) => (
                            <tr key={it.item_id}>
                                <td className="py-0.5">
                                    {it.name} <span className="text-xs text-zinc-500">(#{it.item_id})</span>
                                </td>
                                <td className="py-0.5 text-right tabular-nums">{num(it.amount, undefined, 2)}</td>
                                <td className="py-0.5 text-right tabular-nums">{percent(it.condition)}</td>
                                <td className="py-0.5 text-right tabular-nums">{num(it.total_weight, undefined, 3)}</td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>

            <div className="grid gap-5 md:grid-cols-[minmax(0,2fr)_minmax(0,3fr)]">
                <table className={subTable}>
                    <thead>
                        <tr>
                            <th className={subHead}>{l.languages}</th>
                            <th className={`${subHead} text-center`}>{l.literate}</th>
                            <th className={`${subHead} text-center`}>{l.fluent}</th>
                        </tr>
                    </thead>
                    <tbody>
                        {languages.map((lang) => (
                            <tr key={lang.language_id}>
                                <td className="py-0.5">{lang.name}</td>
                                <td className="py-0.5 text-center">{lang.literate ? '✓' : ''}</td>
                                <td className="py-0.5 text-center">{lang.fluent ? '✓' : ''}</td>
                            </tr>
                        ))}
                    </tbody>
                </table>
                <dl className="grid grid-cols-1 gap-3 sm:grid-cols-3">
                    <Field label={l.traits} value={traits.join(', ')} />
                    <Field
                        label={l.spellSymbols}
                        value={spellSymbols
                            .map((s) => `${l.spellSymbol(s.spell_symbol_id)} (${l.memoryCost} ${num(s.memory_cost)})`)
                            .join(', ')}
                    />
                    <Field label={l.titles} value={titles.join(', ')} />
                </dl>
            </div>
        </article>
    );
}
