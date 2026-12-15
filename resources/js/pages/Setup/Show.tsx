import { Form, Head, Link, usePage } from '@inertiajs/react';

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

export default function Show({ draft, checks, has_errors }: Props) {
    const page = usePage();
    const flash = (page.props as { flash?: { toast?: unknown } }).flash;
    const toast = typeof flash?.toast === 'string' ? flash.toast : null;
    const remaining = Math.max(0, draft.max_setup_points - draft.setup_points_used);

    return (
        <>
            <Head title={`Setup · ${draft.name}`} />
            <div className="min-h-screen bg-[#FDFDFC] px-6 py-10 text-[#1b1b18] dark:bg-[#0a0a0a] dark:text-[#EDEDEC]">
                <main className="mx-auto flex max-w-5xl flex-col gap-8">
                    <header className="flex flex-wrap items-center justify-between gap-4 border-b border-zinc-200 pb-4 dark:border-zinc-800">
                        <div>
                            <h1 className="text-2xl font-semibold tracking-tight">{draft.name}</h1>
                            <p className="text-sm text-zinc-600 dark:text-zinc-400">
                                Game #{draft.game_id} · Used {draft.setup_points_used.toFixed(2)} /{' '}
                                {draft.max_setup_points.toFixed(2)} pts (Remaining: {remaining.toFixed(2)})
                            </p>
                        </div>
                        <div className="flex items-center gap-2 text-sm">
                            <Link
                                href="/setup"
                                className="rounded-md border border-zinc-300 px-3 py-1.5 font-medium dark:border-zinc-700"
                            >
                                All Drafts
                            </Link>
                            {!draft.submitted ? (
                                <Form action={`/setup/${draft.id}/submission`} method="post">
                                    {({ processing }) => (
                                        <button
                                            type="submit"
                                            disabled={processing || has_errors}
                                            className="rounded-md bg-emerald-700 px-3 py-1.5 font-medium text-white disabled:opacity-40"
                                        >
                                            Submit Position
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
                                            Unsubmit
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
                        <h2 className="text-base font-semibold">Validation Checklist</h2>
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
                                    [{c.severity.toUpperCase()}] {c.message}
                                </li>
                            ))}
                        </ul>
                    </section>

                    <section className="rounded-lg border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-[#161615]">
                        <h2 className="text-base font-semibold">Characters ({draft.characters.length})</h2>
                        <ul className="mt-3 flex flex-col gap-2 text-sm">
                            {draft.characters.map((c) => (
                                <li
                                    key={c.id}
                                    className="flex items-center justify-between border-b border-zinc-100 pb-2 dark:border-zinc-800"
                                >
                                    <span>
                                        {c.first_name} {c.family_name} {c.is_main ? '(Main)' : ''} · Lv {c.class_level}{' '}
                                        · {c.setup_cost.toFixed(1)} pts
                                    </span>
                                    {!draft.submitted && (
                                        <Link
                                            href={`/setup/${draft.id}/entities/character/${c.id}`}
                                            method="delete"
                                            as="button"
                                            className="text-xs text-red-600"
                                        >
                                            Remove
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
                                            placeholder="First name"
                                            className="rounded-md border border-zinc-300 bg-transparent px-2 py-1 text-sm dark:border-zinc-700"
                                        />
                                        <input
                                            name="family_name"
                                            placeholder="Family name"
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
                                            Add Character
                                        </button>
                                    </>
                                )}
                            </Form>
                        )}
                    </section>

                    <section className="rounded-lg border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-[#161615]">
                        <h2 className="text-base font-semibold">Groups & Soldier Units ({draft.groups.length})</h2>
                        <ul className="mt-3 flex flex-col gap-3 text-sm">
                            {draft.groups.map((g) => (
                                <li key={g.id} className="rounded-md border border-zinc-200 p-3 dark:border-zinc-800">
                                    <div className="flex items-center justify-between">
                                        <span className="font-medium">
                                            {g.name} · {g.setup_cost.toFixed(1)} pts
                                        </span>
                                        {!draft.submitted && (
                                            <Link
                                                href={`/setup/${draft.id}/entities/group/${g.id}`}
                                                method="delete"
                                                as="button"
                                                className="text-xs text-red-600"
                                            >
                                                Remove Group
                                            </Link>
                                        )}
                                    </div>
                                    <ul className="mt-2 ml-4 flex flex-col gap-1 text-xs text-zinc-600 dark:text-zinc-400">
                                        {g.soldier_units.map((u) => (
                                            <li key={u.id}>
                                                Unit #{u.id}: {u.amount} soldiers (type {u.soldier_type_id}, exp{' '}
                                                {u.experience_level_id}) · {u.setup_cost.toFixed(1)} pts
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
                                            placeholder="Group name"
                                            className="rounded-md border border-zinc-300 bg-transparent px-2 py-1 text-sm dark:border-zinc-700"
                                        />
                                        <button
                                            type="submit"
                                            disabled={processing}
                                            className="rounded-md bg-[#1b1b18] px-3 py-1 text-xs font-medium text-white dark:bg-[#EDEDEC] dark:text-[#1b1b18]"
                                        >
                                            Add Group
                                        </button>
                                    </>
                                )}
                            </Form>
                        )}
                    </section>

                    <div className="grid grid-cols-1 gap-4 md:grid-cols-3">
                        <section className="rounded-lg border border-zinc-200 bg-white p-4 dark:border-zinc-800 dark:bg-[#161615]">
                            <h2 className="text-sm font-semibold">Habitations ({draft.habitations.length})</h2>
                            <ul className="mt-2 flex flex-col gap-1 text-xs">
                                {draft.habitations.map((h) => (
                                    <li key={h.id}>
                                        {h.name} ({h.inhabitants} pop) · {h.setup_cost.toFixed(1)} pts
                                    </li>
                                ))}
                            </ul>
                        </section>
                        <section className="rounded-lg border border-zinc-200 bg-white p-4 dark:border-zinc-800 dark:bg-[#161615]">
                            <h2 className="text-sm font-semibold">Estates ({draft.estates.length})</h2>
                            <ul className="mt-2 flex flex-col gap-1 text-xs">
                                {draft.estates.map((e) => (
                                    <li key={e.id}>
                                        {e.name} ({e.inhabitants} pop) · {e.setup_cost.toFixed(1)} pts
                                    </li>
                                ))}
                            </ul>
                        </section>
                        <section className="rounded-lg border border-zinc-200 bg-white p-4 dark:border-zinc-800 dark:bg-[#161615]">
                            <h2 className="text-sm font-semibold">Buildings ({draft.buildings.length})</h2>
                            <ul className="mt-2 flex flex-col gap-1 text-xs">
                                {draft.buildings.map((b) => (
                                    <li key={b.id}>
                                        {b.name} · {b.setup_cost.toFixed(1)} pts
                                    </li>
                                ))}
                            </ul>
                        </section>
                    </div>
                </main>
            </div>
        </>
    );
}
