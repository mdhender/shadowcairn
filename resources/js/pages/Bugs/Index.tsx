import { Form, Head, usePage } from '@inertiajs/react';

import SiteLayout, { useLocale } from '../../layouts/SiteLayout';

interface BugReport {
    id: number;
    user_id: number;
    game_id: number | null;
    title: string;
    description: string;
    category: string;
    severity: string;
    status: string;
    resolution_notes: string;
}

interface Props {
    bugs: BugReport[];
    current_user_id: number;
    is_admin: boolean;
}

const copy = {
    en: {
        title: 'Bug Tracker',
        heading: 'Mysticora Bug Tracker',
        intro: 'Report issues in order compilation, simulation mechanics, or reports.',
        reportBug: 'Report a Bug',
        summary: 'Short summary',
        severityOptions: { low: 'Low severity', medium: 'Medium severity', high: 'High severity' },
        description: 'Describe steps to reproduce, game/position ID, and expected behavior…',
        submit: 'Submit Bug Report',
        reported: 'Reported Issues',
        noBugs: 'No bugs reported yet.',
        severity: { low: 'Low', medium: 'Medium', high: 'High' } as Record<string, string>,
        status: {
            open: 'Open',
            in_progress: 'In Progress',
            resolved: 'Resolved',
            closed: 'Closed',
        } as Record<string, string>,
        resolution: 'Resolution:',
        resolutionNotes: 'Resolution notes',
        update: 'Update',
    },
    de: {
        title: 'Fehlermeldungen',
        heading: 'Mysticora-Fehlermeldungen',
        intro: 'Melde Fehler bei der Zugauswertung, den Spielmechaniken oder den Auswertungen.',
        reportBug: 'Fehler melden',
        summary: 'Kurze Zusammenfassung',
        severityOptions: { low: 'Geringe Schwere', medium: 'Mittlere Schwere', high: 'Hohe Schwere' },
        description:
            'Beschreibe, wie man den Fehler nachvollzieht, die Spiel-/Positionsnummer und das erwartete Verhalten…',
        submit: 'Fehlermeldung absenden',
        reported: 'Gemeldete Fehler',
        noBugs: 'Bisher wurden keine Fehler gemeldet.',
        severity: { low: 'Gering', medium: 'Mittel', high: 'Hoch' } as Record<string, string>,
        status: {
            open: 'Offen',
            in_progress: 'In Bearbeitung',
            resolved: 'Behoben',
            closed: 'Geschlossen',
        } as Record<string, string>,
        resolution: 'Lösung:',
        resolutionNotes: 'Lösungshinweise',
        update: 'Aktualisieren',
    },
};

export default function Index({ bugs, current_user_id, is_admin }: Props) {
    const t = copy[useLocale()];
    const page = usePage();
    const flash = (page.props as { flash?: { toast?: unknown } }).flash;
    const toast = typeof flash?.toast === 'string' ? flash.toast : null;

    return (
        <SiteLayout maxWidth="5xl">
            <Head title={t.title} />
            <div className="flex flex-col gap-8">
                <header className="border-b border-zinc-200 pb-4 dark:border-zinc-800">
                    <h1 className="text-2xl font-semibold tracking-tight">{t.heading}</h1>
                    <p className="text-sm text-zinc-600 dark:text-zinc-400">{t.intro}</p>
                </header>

                {toast && (
                    <div className="rounded-lg border border-emerald-300 bg-emerald-50 px-4 py-3 text-sm text-emerald-900 dark:border-emerald-800 dark:bg-emerald-950 dark:text-emerald-200">
                        {toast}
                    </div>
                )}

                <section className="rounded-lg border border-zinc-200 bg-white p-6 dark:border-zinc-800 dark:bg-[#161615]">
                    <h2 className="text-lg font-semibold">{t.reportBug}</h2>
                    <Form action="/bugs" method="post" className="mt-4 flex flex-col gap-3">
                        {({ errors, processing }) => (
                            <>
                                <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
                                    <input
                                        name="title"
                                        required
                                        placeholder={t.summary}
                                        className="sm:col-span-2 rounded-md border border-zinc-300 bg-transparent px-3 py-2 text-sm dark:border-zinc-700"
                                    />
                                    <select
                                        name="severity"
                                        defaultValue="medium"
                                        className="rounded-md border border-zinc-300 bg-transparent px-3 py-2 text-sm dark:border-zinc-700"
                                    >
                                        <option value="low">{t.severityOptions.low}</option>
                                        <option value="medium">{t.severityOptions.medium}</option>
                                        <option value="high">{t.severityOptions.high}</option>
                                    </select>
                                </div>
                                {errors.title && <p className="text-xs text-red-600">{errors.title}</p>}
                                <textarea
                                    name="description"
                                    required
                                    rows={3}
                                    placeholder={t.description}
                                    className="rounded-md border border-zinc-300 bg-transparent px-3 py-2 text-sm dark:border-zinc-700"
                                />
                                {errors.description && <p className="text-xs text-red-600">{errors.description}</p>}
                                <div>
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="rounded-md bg-[#1b1b18] px-4 py-2 text-sm font-medium text-white dark:bg-[#EDEDEC] dark:text-[#1b1b18]"
                                    >
                                        {t.submit}
                                    </button>
                                </div>
                            </>
                        )}
                    </Form>
                </section>

                <section className="flex flex-col gap-3">
                    <h2 className="text-lg font-semibold">
                        {t.reported} ({bugs.length})
                    </h2>
                    {bugs.length === 0 ? (
                        <p className="text-sm text-zinc-500">{t.noBugs}</p>
                    ) : (
                        bugs.map((b) => (
                            <article
                                key={b.id}
                                className="rounded-lg border border-zinc-200 bg-white p-4 dark:border-zinc-800 dark:bg-[#161615]"
                            >
                                <div className="flex flex-wrap items-center justify-between gap-2">
                                    <h3 className="font-medium">
                                        #{b.id} · {b.title}
                                    </h3>
                                    <span className="rounded-full border border-zinc-300 px-2 py-0.5 text-xs uppercase dark:border-zinc-700">
                                        {t.severity[b.severity] ?? b.severity} · {t.status[b.status] ?? b.status}
                                    </span>
                                </div>
                                <p className="mt-2 text-sm text-zinc-600 dark:text-zinc-400">{b.description}</p>
                                {b.resolution_notes && (
                                    <p className="mt-2 text-xs text-emerald-700 dark:text-emerald-400">
                                        {t.resolution} {b.resolution_notes}
                                    </p>
                                )}
                                {(is_admin || b.user_id === current_user_id) && b.status !== 'closed' && (
                                    <Form
                                        action={`/bugs/${b.id}`}
                                        method="patch"
                                        className="mt-3 flex flex-wrap items-center gap-2"
                                    >
                                        {({ processing }) => (
                                            <>
                                                <select
                                                    name="status"
                                                    defaultValue={b.status}
                                                    className="rounded-md border border-zinc-300 bg-transparent px-2 py-1 text-xs dark:border-zinc-700"
                                                >
                                                    <option value="open">{t.status.open}</option>
                                                    <option value="in_progress">{t.status.in_progress}</option>
                                                    <option value="resolved">{t.status.resolved}</option>
                                                    <option value="closed">{t.status.closed}</option>
                                                </select>
                                                <input
                                                    name="resolution_notes"
                                                    defaultValue={b.resolution_notes}
                                                    placeholder={t.resolutionNotes}
                                                    className="grow rounded-md border border-zinc-300 bg-transparent px-2 py-1 text-xs dark:border-zinc-700"
                                                />
                                                <button
                                                    type="submit"
                                                    disabled={processing}
                                                    className="rounded-md border border-zinc-300 px-2.5 py-1 text-xs font-medium dark:border-zinc-700"
                                                >
                                                    {t.update}
                                                </button>
                                            </>
                                        )}
                                    </Form>
                                )}
                            </article>
                        ))
                    )}
                </section>
            </div>
        </SiteLayout>
    );
}
