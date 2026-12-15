import { Form, Head, Link, usePage } from '@inertiajs/react';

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

interface CharacterReport {
    id: number;
    name_presented: string;
    body_location: string;
    soul_location: string;
    character_class: string;
    race: string;
    sex: string;
    faith: string;
    age: number;
    health: number;
    freshness: number;
    wealth: number;
    appearance_text: string;
    summary_description: string;
    skills: CharacterSkill[] | null;
    items: InventoryItem[] | null;
    languages: CharacterLang[] | null;
    rumors: CharacterRumor[] | null;
    traits: string[] | null;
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
        <>
            <Head
                title={`${report.position_name || `Position #${report.position_id}`} — ${report.report_date_fancy}`}
            />
            <div className="min-h-screen bg-[#FDFDFC] px-6 py-10 text-[#1b1b18] dark:bg-[#0a0a0a] dark:text-[#EDEDEC]">
                <main className="mx-auto flex max-w-5xl flex-col gap-8">
                    <header className="flex flex-wrap items-start justify-between gap-4 border-b border-zinc-200 pb-5 dark:border-zinc-800">
                        <div className="flex flex-col gap-1">
                            <Link
                                href="/reports"
                                className="text-xs font-medium text-zinc-500 hover:underline dark:text-zinc-400"
                            >
                                ← {isGerman ? 'Alle Positionen' : 'All positions'}
                            </Link>
                            <h1 className="text-2xl font-semibold tracking-tight">
                                {report.position_name || `Position #${report.position_id}`}
                            </h1>
                            <p className="text-sm text-zinc-600 dark:text-zinc-400">
                                {isGerman ? 'Spiel' : 'Game'} {report.game_id} · Position #{report.position_id} ·{' '}
                                {report.report_date_fancy}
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
                                    <article
                                        key={c.id}
                                        className="flex flex-col gap-3 rounded-lg border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-[#161615]"
                                    >
                                        <div className="flex flex-wrap items-baseline justify-between gap-2">
                                            <h3 className="text-base font-semibold">
                                                {c.name_presented}{' '}
                                                <span className="font-mono text-xs font-normal text-zinc-500">
                                                    ({isGerman ? `Nr. ${c.id}` : `#${c.id}`})
                                                </span>
                                            </h3>
                                            <span className="text-xs text-zinc-500 dark:text-zinc-400">
                                                {c.body_location}
                                            </span>
                                        </div>
                                        {c.summary_description && (
                                            <p className="text-sm text-zinc-700 dark:text-zinc-300">
                                                {c.summary_description}
                                            </p>
                                        )}
                                        {c.appearance_text && (
                                            <p className="text-sm italic text-zinc-600 dark:text-zinc-400">
                                                {c.appearance_text}
                                            </p>
                                        )}
                                        {c.skills && c.skills.length > 0 && (
                                            <div className="flex flex-wrap gap-1.5">
                                                {c.skills.map((s) => (
                                                    <span
                                                        key={s.skill_id}
                                                        className="rounded bg-zinc-100 px-2 py-0.5 text-xs dark:bg-zinc-800"
                                                    >
                                                        {s.name}: {s.effective_level.toFixed(1)}
                                                    </span>
                                                ))}
                                            </div>
                                        )}
                                    </article>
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
                                            <span className="text-xs text-zinc-500 dark:text-zinc-400">
                                                {g.location}
                                            </span>
                                        </div>
                                        <p className="text-sm text-zinc-700 dark:text-zinc-300">
                                            {g.summary_description}
                                        </p>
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
                </main>
            </div>
        </>
    );
}
