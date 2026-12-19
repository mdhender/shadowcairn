import { Form, Link } from '@inertiajs/react';
import { useState, type ReactNode } from 'react';

import type { Locale } from '../types';

export interface Choice {
    id: number;
    name: string;
    name_german: string;
    cost: number;
    language_id?: number;
    opposite_id?: number;
    skill_id?: number;
    literacy_needed?: boolean;
    divisible?: boolean;
    priest?: boolean;
}

export interface Catalog {
    races: Choice[];
    sexes: Choice[];
    age_phases: Choice[];
    peoples: Choice[];
    character_classes: Choice[];
    social_classes: Choice[];
    faiths: Choice[];
    skills: Choice[];
    traits: Choice[];
    languages: Choice[];
    spell_symbols: Choice[];
    items: Choice[];
    soldier_types: (Choice & { race_id: number; people_restriction_id?: number })[];
    experience_levels: Choice[];
    race_standards: Record<string, Record<string, number>>;
    race_sexes: [number, number][];
    race_peoples: [number, number][];
    class_social_classes: [number, number][];
    skill_relations: Record<string, Record<string, number>>;
}

export interface CharacterCosts {
    descriptors: number;
    languages: number;
    attributes: number;
    skills: number;
    spell_symbols: number;
    traits: number;
    items: number;
    total: number;
    negative: number;
}

export interface CharacterDraft {
    id: number;
    is_main: boolean;
    first_name: string;
    family_name: string;
    appellation: string;
    use_first_name: boolean;
    use_family_name: boolean;
    use_appellation: boolean;
    race_id: number;
    sex_id: number;
    age_phase_id: number;
    people_id: number;
    character_class_id: number;
    social_class_id: number;
    faith_id: number;
    fanatic: boolean;
    class_level: number;
    morality: number;
    divine_grace: number;
    monthly_pay: number;
    attributes: Record<string, number>;
    skills: { id: number; skill_id: number; level: number; granted_by_class_level: boolean }[];
    traits: { id: number; trait_id: number }[];
    languages: { id: number; language_id: number; fluent: boolean }[];
    spell_symbols: { id: number; spell_symbol_id: number }[];
    items: { id: number; item_id: number; amount: number }[];
    costs: CharacterCosts;
    setup_cost: number;
}

// The order of class.myrCharacter.php makeAttributes().
const attributeNames = [
    'size',
    'charisma',
    'intelligence',
    'supernaturalism',
    'willpower',
    'consistency',
    'loyalty',
    'agility',
    'beauty',
    'constitution',
    'life',
    'quickness',
    'strength',
    'perception',
] as const;

const relationBasic = 2;
const literacySkillID = 21;

const copy = {
    en: {
        main: '(Main)',
        pts: 'pts',
        remove: 'Remove',
        edit: 'Customize',
        save: 'Save',
        add: 'Add',
        choose: 'Choose…',
        none: 'None yet.',
        descriptors: 'Name and descriptors',
        firstName: 'First name',
        familyName: 'Family name',
        appellation: 'Appellation',
        useInName: 'use in name',
        race: 'Race',
        sex: 'Sex',
        agePhase: 'Age',
        people: 'People',
        characterClass: 'Class',
        socialClass: 'Social class',
        faith: 'Faith',
        fanatic: 'Fanatic',
        classLevel: 'Class level',
        divineGrace: 'Divine grace',
        monthlyPay: 'Monthly wage (shillings)',
        morality: 'Morality (1–9)',
        attributes: 'Attributes',
        standard: 'standard',
        raceHint: 'Changing the race resets the attributes to its standards.',
        startingWeight: 'Starting weight',
        attributeNames: {
            size: 'Size',
            charisma: 'Charisma',
            intelligence: 'Intelligence',
            supernaturalism: 'Supernaturalism',
            willpower: 'Willpower',
            consistency: 'Consistency',
            loyalty: 'Loyalty',
            agility: 'Agility',
            beauty: 'Beauty',
            constitution: 'Constitution',
            life: 'Life',
            quickness: 'Quickness',
            strength: 'Strength',
            perception: 'Perception',
        } as Record<string, string>,
        costs: 'Setup costs',
        costParts: {
            descriptors: 'Descriptors',
            languages: 'Languages',
            attributes: 'Attributes',
            skills: 'Skills',
            spell_symbols: 'Spell symbols',
            traits: 'Traits',
            items: 'Items',
        } as Record<string, string>,
        givenBack: 'given back',
        skills: 'Skills',
        level: 'Level',
        granted: 'granted by class level',
        relation: { 2: 'basic', 1: 'related', 0: 'unrelated' } as Record<number, string>,
        literacy: 'needs literacy',
        traits: 'Personality traits',
        traitHint: 'A trait replaces its opposite.',
        languages: 'Languages',
        native: 'native',
        fluent: 'fluent',
        basic: 'basic',
        spellSymbols: 'Spell symbols',
        symbolHint: 'Only symbols of the character’s skills are offered.',
        items: 'Starting items',
        amount: 'Amount',
        price: (p: string) => `${p} shillings each`,
    },
    de: {
        main: '(Hauptcharakter)',
        pts: 'Pkt.',
        remove: 'Löschen',
        edit: 'Anpassen',
        save: 'Speichern',
        add: 'Hinzufügen',
        choose: 'Auswählen…',
        none: 'Noch keine.',
        descriptors: 'Name und Merkmale',
        firstName: 'Vorname',
        familyName: 'Familienname',
        appellation: 'Beiname',
        useInName: 'im Namen verwenden',
        race: 'Rasse',
        sex: 'Geschlecht',
        agePhase: 'Alter',
        people: 'Volk',
        characterClass: 'Klasse',
        socialClass: 'Stand',
        faith: 'Glaube',
        fanatic: 'Fanatisch',
        classLevel: 'Klassenstufe',
        divineGrace: 'Göttliche Gnade',
        monthlyPay: 'Monatslohn (Schillinge)',
        morality: 'Moral (1–9)',
        attributes: 'Attribute',
        standard: 'Standard',
        raceHint: 'Eine andere Rasse setzt die Attribute auf ihre Standardwerte zurück.',
        startingWeight: 'Anfangsgewicht',
        attributeNames: {
            size: 'Größe',
            charisma: 'Charisma',
            intelligence: 'Intelligenz',
            supernaturalism: 'Übernatürlichkeit',
            willpower: 'Willenskraft',
            consistency: 'Beständigkeit',
            loyalty: 'Loyalität',
            agility: 'Geschicklichkeit',
            beauty: 'Schönheit',
            constitution: 'Konstitution',
            life: 'Leben',
            quickness: 'Schnelligkeit',
            strength: 'Stärke',
            perception: 'Wahrnehmung',
        } as Record<string, string>,
        costs: 'Aufbaukosten',
        costParts: {
            descriptors: 'Merkmale',
            languages: 'Sprachen',
            attributes: 'Attribute',
            skills: 'Fertigkeiten',
            spell_symbols: 'Zaubersymbole',
            traits: 'Eigenschaften',
            items: 'Gegenstände',
        } as Record<string, string>,
        givenBack: 'zurückerhalten',
        skills: 'Fertigkeiten',
        level: 'Stufe',
        granted: 'durch Klassenstufe gewährt',
        relation: { 2: 'grundeigen', 1: 'verwandt', 0: 'unverwandt' } as Record<number, string>,
        literacy: 'braucht Lesen und Schreiben',
        traits: 'Charaktereigenschaften',
        traitHint: 'Eine Eigenschaft ersetzt ihr Gegenteil.',
        languages: 'Sprachen',
        native: 'Muttersprache',
        fluent: 'fließend',
        basic: 'Grundkenntnisse',
        spellSymbols: 'Zaubersymbole',
        symbolHint: 'Angeboten werden nur Symbole der Fertigkeiten des Charakters.',
        items: 'Startausrüstung',
        amount: 'Menge',
        price: (p: string) => `${p} Schillinge pro Stück`,
    },
};

const inputClass =
    'rounded-md border border-zinc-300 bg-white px-2 py-1 text-sm dark:border-zinc-700 dark:bg-[#0a0a0a]';
const buttonClass =
    'rounded-md bg-[#1b1b18] px-3 py-1 text-xs font-medium text-white disabled:opacity-40 dark:bg-[#EDEDEC] dark:text-[#1b1b18]';
const labelClass = 'flex flex-col gap-1 text-xs font-medium text-zinc-600 dark:text-zinc-400';

function formatNumber(value: number, digits: number, locale: Locale): string {
    return value.toLocaleString(locale === 'de' ? 'de-DE' : 'en-US', {
        minimumFractionDigits: digits,
        maximumFractionDigits: digits,
        useGrouping: false,
    });
}

function byID(list: Choice[], id: number | undefined): Choice | undefined {
    return list.find((c) => c.id === id);
}

const keep = { preserveScroll: true, preserveState: true } as const;

interface Props {
    setupID: number;
    character: CharacterDraft;
    catalog: Catalog;
    editable: boolean;
    locale: Locale;
}

// SetupCharacter shows one setup character with its costs and, while the
// position is a draft, the sub-forms of class.myrCharacter.php: descriptors
// and attributes, skills, traits, languages, spell symbols and items.
export default function SetupCharacter({ setupID, character: c, catalog, editable, locale }: Props) {
    const t = copy[locale];
    const label = (choice?: Choice) =>
        choice ? (locale === 'de' ? choice.name_german || choice.name : choice.name) : '–';
    const pts = (v: number) => `${formatNumber(v, 2, locale)} ${t.pts}`;
    const base = `/setup/${setupID}/characters/${c.id}`;
    const name =
        [c.use_appellation && c.appellation, c.use_first_name && c.first_name, c.use_family_name && c.family_name]
            .filter(Boolean)
            .join(' ') || c.first_name;
    const relation = (skillID: number) => catalog.skill_relations[c.character_class_id]?.[skillID] ?? 0;
    const people = byID(catalog.peoples, c.people_id);

    const addForm = (kind: string, children: ReactNode) => (
        <Form
            action={`${base}/choices`}
            method="post"
            options={keep}
            resetOnSuccess
            className="flex flex-wrap items-end gap-2"
        >
            {({ processing }) => (
                <>
                    <input type="hidden" name="kind" value={kind} />
                    {children}
                    <button type="submit" disabled={processing} className={buttonClass}>
                        {t.add}
                    </button>
                </>
            )}
        </Form>
    );
    const removeLink = (kind: string, id: number) =>
        editable && (
            <Link
                href={`${base}/choices/${kind}/${id}`}
                method="delete"
                as="button"
                preserveScroll
                preserveState
                className="text-xs text-red-600"
            >
                {t.remove}
            </Link>
        );
    const select = (name: string, options: Choice[], withCost: boolean, value?: number) => (
        <select name={name} defaultValue={value ?? ''} required className={inputClass}>
            <option value="" disabled>
                {t.choose}
            </option>
            {options.map((o) => (
                <option key={o.id} value={o.id}>
                    {label(o)}
                    {withCost && o.cost !== 0 ? ` (${formatNumber(o.cost, 1, locale)})` : ''}
                </option>
            ))}
        </select>
    );
    const section = (title: string, children: ReactNode, hint?: string) => (
        <section className="flex flex-col gap-2">
            <h4 className="text-sm font-semibold">{title}</h4>
            {children}
            {hint && <p className="text-xs text-zinc-500">{hint}</p>}
        </section>
    );

    const ownedSkills = new Set(c.skills.map((s) => s.skill_id));
    const weight = catalog.race_standards[c.race_id]?.weight;
    const needsLiteracy = c.skills.some((s) => byID(catalog.skills, s.skill_id)?.literacy_needed);
    const symbolOptions = catalog.spell_symbols.filter(
        (s) =>
            s.skill_id !== undefined &&
            ownedSkills.has(s.skill_id) &&
            !c.spell_symbols.some((x) => x.spell_symbol_id === s.id),
    );

    return (
        <div className="rounded-md border border-zinc-200 p-3 dark:border-zinc-800">
            <details>
                <summary className="flex cursor-pointer flex-wrap items-center justify-between gap-2 text-sm">
                    <span>
                        <span className="font-medium">{name}</span> {c.is_main ? t.main : ''} ·{' '}
                        {label(byID(catalog.races, c.race_id))}{' '}
                        {label(byID(catalog.character_classes, c.character_class_id))}{' '}
                        {formatNumber(c.class_level, 1, locale)} · {pts(c.setup_cost)}
                        {weight != null && ` · ${t.startingWeight}: ${formatNumber(weight, 1, locale)} kg`}
                    </span>
                    <span className="text-xs text-zinc-500 underline">{t.edit}</span>
                </summary>
                <div className="mt-4 flex flex-col gap-6">
                    {section(
                        t.costs,
                        <dl className="grid grid-cols-2 gap-x-4 gap-y-1 text-xs sm:grid-cols-4">
                            {Object.entries(t.costParts).map(([key, title]) => (
                                <div key={key} className="flex justify-between gap-2">
                                    <dt className="text-zinc-500">{title}</dt>
                                    <dd>{formatNumber(c.costs[key as keyof CharacterCosts], 2, locale)}</dd>
                                </div>
                            ))}
                            <div className="flex justify-between gap-2 font-semibold">
                                <dt>Σ</dt>
                                <dd>{pts(c.costs.total)}</dd>
                            </div>
                            {c.costs.negative < 0 && (
                                <div className="col-span-2 text-zinc-500 sm:col-span-4">
                                    {formatNumber(-c.costs.negative, 2, locale)} {t.pts} {t.givenBack}
                                </div>
                            )}
                        </dl>,
                    )}

                    {editable && (
                        <DescriptorsForm key={JSON.stringify(c)} base={base} c={c} catalog={catalog} locale={locale} />
                    )}

                    {section(
                        t.skills,
                        <>
                            <ul className="flex flex-col gap-1 text-sm">
                                {c.skills.length === 0 && <li className="text-xs text-zinc-500">{t.none}</li>}
                                {c.skills.map((s) => {
                                    const skill = byID(catalog.skills, s.skill_id);
                                    const rel = relation(s.skill_id);
                                    return (
                                        <li key={s.id} className="flex flex-wrap items-center gap-2">
                                            <span className="min-w-40">{label(skill)}</span>
                                            <span className="text-xs text-zinc-500">
                                                {t.relation[rel]}
                                                {skill?.literacy_needed ? ` · ${t.literacy}` : ''}
                                            </span>
                                            {editable ? (
                                                <Form
                                                    action={`${base}/choices/skill/${s.id}`}
                                                    method="patch"
                                                    options={keep}
                                                    className="flex items-center gap-2"
                                                >
                                                    <input
                                                        name="level"
                                                        type="number"
                                                        step="0.1"
                                                        min={1}
                                                        max={10}
                                                        defaultValue={s.level}
                                                        aria-label={t.level}
                                                        className={`${inputClass} w-20`}
                                                    />
                                                    {rel === relationBasic && c.class_level > 0 && (
                                                        <label className="flex items-center gap-1 text-xs">
                                                            <input
                                                                key={c.character_class_id}
                                                                type="checkbox"
                                                                name="granted_by_class_level"
                                                                value="1"
                                                                defaultChecked={s.granted_by_class_level}
                                                            />
                                                            {t.granted}
                                                        </label>
                                                    )}
                                                    <button type="submit" className="text-xs underline">
                                                        {t.save}
                                                    </button>
                                                </Form>
                                            ) : (
                                                <span>
                                                    {t.level} {formatNumber(s.level, 1, locale)}
                                                    {s.granted_by_class_level ? ` · ${t.granted}` : ''}
                                                </span>
                                            )}
                                            {!(s.skill_id === literacySkillID && needsLiteracy) &&
                                                removeLink('skill', s.id)}
                                        </li>
                                    );
                                })}
                            </ul>
                            {editable &&
                                addForm(
                                    'skill',
                                    <>
                                        <select name="choice_id" defaultValue="" required className={inputClass}>
                                            <option value="" disabled>
                                                {t.choose}
                                            </option>
                                            {catalog.skills
                                                .filter((s) => !ownedSkills.has(s.id))
                                                .map((s) => (
                                                    <option key={s.id} value={s.id}>
                                                        {label(s)} ({t.relation[relation(s.id)]})
                                                    </option>
                                                ))}
                                        </select>
                                        <input
                                            name="level"
                                            type="number"
                                            step="0.1"
                                            min={1}
                                            max={10}
                                            defaultValue={1}
                                            aria-label={t.level}
                                            className={`${inputClass} w-20`}
                                        />
                                    </>,
                                )}
                        </>,
                    )}

                    {section(
                        t.traits,
                        <>
                            <ul className="flex flex-wrap gap-2 text-sm">
                                {c.traits.length === 0 && <li className="text-xs text-zinc-500">{t.none}</li>}
                                {c.traits.map((x) => {
                                    const trait = byID(catalog.traits, x.trait_id);
                                    return (
                                        <li
                                            key={x.id}
                                            className="flex items-center gap-2 rounded-full border border-zinc-300 px-3 py-0.5 dark:border-zinc-700"
                                        >
                                            {label(trait)} ({formatNumber(trait?.cost ?? 0, 0, locale)})
                                            {removeLink('trait', x.id)}
                                        </li>
                                    );
                                })}
                            </ul>
                            {editable &&
                                addForm(
                                    'trait',
                                    select(
                                        'choice_id',
                                        catalog.traits.filter((x) => !c.traits.some((own) => own.trait_id === x.id)),
                                        true,
                                    ),
                                )}
                        </>,
                        editable ? t.traitHint : undefined,
                    )}

                    {section(
                        t.languages,
                        <>
                            <ul className="flex flex-col gap-1 text-sm">
                                {people?.language_id && (
                                    <li>
                                        {label(byID(catalog.languages, people.language_id))}{' '}
                                        <span className="text-xs text-zinc-500">({t.native})</span>
                                    </li>
                                )}
                                {c.languages.map((l) => (
                                    <li key={l.id} className="flex flex-wrap items-center gap-2">
                                        <span className="min-w-40">
                                            {label(byID(catalog.languages, l.language_id))}
                                        </span>
                                        {editable ? (
                                            <Form
                                                action={`${base}/choices/language/${l.id}`}
                                                method="patch"
                                                options={keep}
                                                className="flex items-center gap-2"
                                            >
                                                <label className="flex items-center gap-1 text-xs">
                                                    <input
                                                        type="checkbox"
                                                        name="fluent"
                                                        value="1"
                                                        defaultChecked={l.fluent}
                                                    />
                                                    {t.fluent}
                                                </label>
                                                <button type="submit" className="text-xs underline">
                                                    {t.save}
                                                </button>
                                            </Form>
                                        ) : (
                                            <span className="text-xs text-zinc-500">
                                                {l.fluent ? t.fluent : t.basic}
                                            </span>
                                        )}
                                        {removeLink('language', l.id)}
                                    </li>
                                ))}
                            </ul>
                            {editable &&
                                addForm(
                                    'language',
                                    <>
                                        {select(
                                            'choice_id',
                                            catalog.languages.filter(
                                                (l) =>
                                                    l.id !== people?.language_id &&
                                                    !c.languages.some((own) => own.language_id === l.id),
                                            ),
                                            false,
                                        )}
                                        <label className="flex items-center gap-1 text-xs">
                                            <input type="checkbox" name="fluent" value="1" />
                                            {t.fluent}
                                        </label>
                                    </>,
                                )}
                        </>,
                    )}

                    {section(
                        t.spellSymbols,
                        <>
                            <ul className="flex flex-wrap gap-2 text-sm">
                                {c.spell_symbols.length === 0 && <li className="text-xs text-zinc-500">{t.none}</li>}
                                {c.spell_symbols.map((s) => {
                                    const symbol = byID(catalog.spell_symbols, s.spell_symbol_id);
                                    return (
                                        <li
                                            key={s.id}
                                            className="flex items-center gap-2 rounded-full border border-zinc-300 px-3 py-0.5 dark:border-zinc-700"
                                        >
                                            {label(symbol)} ({formatNumber(symbol?.cost ?? 0, 1, locale)})
                                            {removeLink('spell_symbol', s.id)}
                                        </li>
                                    );
                                })}
                            </ul>
                            {editable &&
                                symbolOptions.length > 0 &&
                                addForm('spell_symbol', select('choice_id', symbolOptions, true))}
                        </>,
                        editable ? t.symbolHint : undefined,
                    )}

                    {section(
                        t.items,
                        <>
                            <ul className="flex flex-col gap-1 text-sm">
                                {c.items.length === 0 && <li className="text-xs text-zinc-500">{t.none}</li>}
                                {c.items.map((it) => {
                                    const item = byID(catalog.items, it.item_id);
                                    return (
                                        <li key={it.id} className="flex flex-wrap items-center gap-2">
                                            <span className="min-w-40">{label(item)}</span>
                                            {editable ? (
                                                <Form
                                                    action={`${base}/choices/item/${it.id}`}
                                                    method="patch"
                                                    options={keep}
                                                    className="flex items-center gap-2"
                                                >
                                                    <input
                                                        name="amount"
                                                        type="number"
                                                        min={0}
                                                        step={item?.divisible ? 'any' : 1}
                                                        defaultValue={it.amount}
                                                        aria-label={t.amount}
                                                        className={`${inputClass} w-28`}
                                                    />
                                                    <button type="submit" className="text-xs underline">
                                                        {t.save}
                                                    </button>
                                                </Form>
                                            ) : (
                                                <span>{formatNumber(it.amount, item?.divisible ? 2 : 0, locale)}</span>
                                            )}
                                            <span className="text-xs text-zinc-500">
                                                {t.price(formatNumber(item?.cost ?? 0, 2, locale))}
                                            </span>
                                            {removeLink('item', it.id)}
                                        </li>
                                    );
                                })}
                            </ul>
                            {editable &&
                                addForm(
                                    'item',
                                    <>
                                        {select(
                                            'choice_id',
                                            catalog.items.filter((i) => !c.items.some((own) => own.item_id === i.id)),
                                            false,
                                        )}
                                        <input
                                            name="amount"
                                            type="number"
                                            min={0}
                                            step="any"
                                            defaultValue={1}
                                            aria-label={t.amount}
                                            className={`${inputClass} w-28`}
                                        />
                                    </>,
                                )}
                        </>,
                    )}
                </div>
            </details>
        </div>
    );
}

interface DescriptorsProps {
    base: string;
    c: CharacterDraft;
    catalog: Catalog;
    locale: Locale;
}

function DescriptorsForm({ base, c, catalog, locale }: DescriptorsProps) {
    const t = copy[locale];
    const [raceID, setRaceID] = useState(c.race_id);
    const [classID, setClassID] = useState(c.character_class_id);
    const label = (choice: Choice) => (locale === 'de' ? choice.name_german || choice.name : choice.name);
    const std = catalog.race_standards[c.race_id] ?? {};
    const sexes = catalog.sexes.filter((s) => catalog.race_sexes.some(([r, x]) => r === raceID && x === s.id));
    const peoples = catalog.peoples.filter((p) => catalog.race_peoples.some(([r, x]) => r === raceID && x === p.id));
    const socialClasses = catalog.social_classes.filter((s) =>
        catalog.class_social_classes.some(([k, x]) => k === classID && x === s.id),
    );

    const choiceSelect = (
        name: string,
        title: string,
        options: Choice[],
        value: number,
        onChange?: (id: number) => void,
    ) => (
        <label className={labelClass}>
            {title}
            <select
                name={name}
                defaultValue={options.some((o) => o.id === value) ? value : ''}
                onChange={onChange && ((e) => onChange(Number(e.target.value)))}
                className={inputClass}
            >
                <option value="">{t.choose}</option>
                {options.map((o) => (
                    <option key={o.id} value={o.id}>
                        {label(o)}
                        {o.cost !== 0 ? ` (${formatNumber(o.cost, 1, locale)})` : ''}
                    </option>
                ))}
            </select>
        </label>
    );
    const nameField = (
        field: 'first_name' | 'family_name' | 'appellation',
        use: string,
        title: string,
        checked: boolean,
    ) => (
        <div className={labelClass}>
            <label htmlFor={`${base}-${field}`}>{title}</label>
            <input id={`${base}-${field}`} name={field} defaultValue={c[field]} className={inputClass} />
            <label className="flex items-center gap-1 font-normal">
                <input type="checkbox" name={use} value="1" defaultChecked={checked} />
                {t.useInName}
            </label>
        </div>
    );

    return (
        <Form action={base} method="patch" options={keep} className="flex flex-col gap-4">
            {({ processing, errors }) => (
                <>
                    <h4 className="text-sm font-semibold">{t.descriptors}</h4>
                    <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
                        {nameField('first_name', 'use_first_name', t.firstName, c.use_first_name)}
                        {nameField('family_name', 'use_family_name', t.familyName, c.use_family_name)}
                        {nameField('appellation', 'use_appellation', t.appellation, c.use_appellation)}
                    </div>
                    <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
                        {choiceSelect('race_id', t.race, catalog.races, c.race_id, setRaceID)}
                        {choiceSelect('sex_id', t.sex, sexes, c.sex_id)}
                        {choiceSelect('age_phase_id', t.agePhase, catalog.age_phases, c.age_phase_id)}
                        {choiceSelect('people_id', t.people, peoples, c.people_id)}
                        {choiceSelect(
                            'character_class_id',
                            t.characterClass,
                            catalog.character_classes,
                            c.character_class_id,
                            setClassID,
                        )}
                        {choiceSelect('social_class_id', t.socialClass, socialClasses, c.social_class_id)}
                        {choiceSelect('faith_id', t.faith, catalog.faiths, c.faith_id)}
                        <label className={`${labelClass} justify-end`}>
                            <span className="flex items-center gap-1">
                                <input type="checkbox" name="fanatic" value="1" defaultChecked={c.fanatic} />
                                {t.fanatic}
                            </span>
                        </label>
                        {(
                            [
                                ['class_level', t.classLevel, c.class_level, 0, undefined],
                                ['divine_grace', t.divineGrace, c.divine_grace, 0, 4],
                                ['monthly_pay', t.monthlyPay, c.monthly_pay, 0, undefined],
                                ['morality', t.morality, c.morality, 1, 9],
                            ] as const
                        )
                            .filter(([field]) => field !== 'monthly_pay' || !c.is_main)
                            .map(([field, title, value, min, max]) => (
                                <label key={field} className={labelClass}>
                                    {title}
                                    <input
                                        name={field}
                                        type="number"
                                        step="0.1"
                                        min={min}
                                        max={max}
                                        defaultValue={value}
                                        className={inputClass}
                                    />
                                    {errors[field] && <span className="text-red-600">{errors[field]}</span>}
                                </label>
                            ))}
                    </div>

                    <h4 className="text-sm font-semibold">{t.attributes}</h4>
                    <div className="grid grid-cols-2 gap-3 sm:grid-cols-4 lg:grid-cols-7">
                        {attributeNames.map((name) => (
                            <label key={name} className={labelClass}>
                                <span>
                                    {t.attributeNames[name]}{' '}
                                    <span className="font-normal text-zinc-400">
                                        ({t.standard} {formatNumber(std[name] ?? 0, 1, locale)})
                                    </span>
                                </span>
                                <input
                                    name={name}
                                    type="number"
                                    step={name === 'loyalty' || name === 'size' ? 0.05 : 0.1}
                                    min={0.5}
                                    max={10}
                                    defaultValue={c.attributes[name]}
                                    readOnly={name === 'life' || (name === 'loyalty' && c.is_main)}
                                    className={inputClass}
                                />
                            </label>
                        ))}
                    </div>
                    <div className="flex items-center gap-3">
                        <button type="submit" disabled={processing} className={buttonClass}>
                            {t.save}
                        </button>
                        <span className="text-xs text-zinc-500">{t.raceHint}</span>
                    </div>
                </>
            )}
        </Form>
    );
}
