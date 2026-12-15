import { Head, Link, useForm, usePage } from '@inertiajs/react';
import { useState } from 'react';

interface OrderParamSpec {
    name: string;
    name_german: string;
    optional: boolean;
    default_value: string;
}

interface OrderBuilderItem {
    code: string;
    name: string;
    name_german: string;
    has_date: boolean;
    has_retries: boolean;
    has_repeats: boolean;
    has_executor: boolean;
    parameters: OrderParamSpec[];
}

interface SubmissionItem {
    id: number;
    status: string;
    compile_after_day: number;
    compiled_on_day: number | null;
    order_count: number;
    syntax_errors: number;
    billed_orders: number;
    billed_amount: number;
    report_english: string;
    report_german: string;
    rejection_reason: string;
}

interface Props {
    game: {
        id: number;
        current_module_date: number;
    };
    position: {
        id: number;
        game_id: number;
        name: string;
        name_german: string;
        alternative_language: boolean;
    };
    lang: string;
    orders: OrderBuilderItem[];
    submissions: SubmissionItem[];
}

function formatParamValue(raw: string): string {
    const trimmed = raw.trim();
    if (trimmed === '') return '';
    if (
        trimmed.startsWith('"') ||
        trimmed.startsWith('$') ||
        /^-?\d+(\.\d+)?$/.test(trimmed) ||
        /^(true|false|yes|no|ja|nein)$/i.test(trimmed)
    ) {
        return trimmed;
    }
    return `"${trimmed.replaceAll('"', '\\"')}"`;
}

export default function Show({ game, position, lang, orders, submissions }: Props) {
    const isGerman = lang === 'de';
    const page = usePage();
    const notice = typeof page.flash?.notice === 'string' ? page.flash.notice : null;

    const [selectedCode, setSelectedCode] = useState(orders[0]?.code ?? '');
    const [orderDate, setOrderDate] = useState('');
    const [retries, setRetries] = useState('');
    const [repeats, setRepeats] = useState('');
    const [executor, setExecutor] = useState('');
    const [paramValues, setParamValues] = useState<Record<number, string>>({});

    const { data, setData, post, processing, errors } = useForm({
        raw_move: '',
        lang,
    });

    const selectedOrder = orders.find((o) => o.code === selectedCode) ?? orders[0];

    function handleSelectOrder(code: string) {
        setSelectedCode(code);
        setParamValues({});
    }

    function appendBuiltOrder() {
        if (!selectedOrder) return;
        const args: string[] = [];
        if (selectedOrder.has_date) args.push(formatParamValue(orderDate));
        if (selectedOrder.has_retries) args.push(retries.trim());
        if (selectedOrder.has_repeats) args.push(repeats.trim());
        if (selectedOrder.has_executor) args.push(formatParamValue(executor));
        selectedOrder.parameters.forEach((_, idx) => {
            args.push(formatParamValue(paramValues[idx] ?? ''));
        });
        while (args.length > 0 && args[args.length - 1] === '') {
            args.pop();
        }
        const fnName = (isGerman ? selectedOrder.name_german : selectedOrder.name) || selectedOrder.code;
        const line = `${fnName}(${args.join(',')})`;
        const next = data.raw_move.trim() ? `${data.raw_move.trimEnd()}\n${line}` : line;
        setData('raw_move', next);
    }

    function handleSubmit(e: React.FormEvent) {
        e.preventDefault();
        post(`/games/${game.id}/positions/${position.id}/moves`);
    }

    const displayName =
        (isGerman ? position.name_german : position.name) ||
        position.name ||
        position.name_german ||
        `Position #${position.id}`;
    const latest = submissions[0] ?? null;

    return (
        <>
            <Head title={`${displayName} — Moves`} />
            <div className="min-h-screen bg-[#FDFDFC] px-6 py-10 text-[#1b1b18] dark:bg-[#0a0a0a] dark:text-[#EDEDEC]">
                <main className="mx-auto flex max-w-5xl flex-col gap-6">
                    <header className="flex flex-wrap items-center justify-between gap-4 border-b border-zinc-200 pb-4 dark:border-zinc-800">
                        <div className="flex flex-col gap-1">
                            <div className="flex items-center gap-2 text-xs text-zinc-500 dark:text-zinc-400">
                                <Link href="/moves" className="hover:underline">
                                    Moves
                                </Link>
                                <span>/</span>
                                <span>
                                    Game {game.id} · Position #{position.id} · Day {game.current_module_date}
                                </span>
                            </div>
                            <h1 className="text-2xl font-semibold tracking-tight">{displayName}</h1>
                        </div>
                        <div className="flex items-center gap-2 text-sm">
                            <Link
                                href={`/games/${game.id}/positions/${position.id}/moves?lang=en`}
                                className={`rounded-md border px-3 py-1.5 font-medium ${
                                    !isGerman
                                        ? 'border-[#1b1b18] bg-[#1b1b18] text-white dark:border-[#EDEDEC] dark:bg-[#EDEDEC] dark:text-[#1b1b18]'
                                        : 'border-zinc-300 hover:bg-zinc-100 dark:border-zinc-700 dark:hover:bg-zinc-800'
                                }`}
                            >
                                English
                            </Link>
                            <Link
                                href={`/games/${game.id}/positions/${position.id}/moves?lang=de`}
                                className={`rounded-md border px-3 py-1.5 font-medium ${
                                    isGerman
                                        ? 'border-[#1b1b18] bg-[#1b1b18] text-white dark:border-[#EDEDEC] dark:bg-[#EDEDEC] dark:text-[#1b1b18]'
                                        : 'border-zinc-300 hover:bg-zinc-100 dark:border-zinc-700 dark:hover:bg-zinc-800'
                                }`}
                            >
                                Deutsch
                            </Link>
                            <Link
                                href={`/games/${game.id}/positions/${position.id}/report?lang=${lang}`}
                                className="rounded-md border border-zinc-300 px-3 py-1.5 font-medium hover:bg-zinc-100 dark:border-zinc-700 dark:hover:bg-zinc-800"
                            >
                                {isGerman ? 'Auswertung' : 'Report'}
                            </Link>
                        </div>
                    </header>

                    {notice && (
                        <div className="rounded-md border border-emerald-300 bg-emerald-50 px-4 py-3 text-sm text-emerald-900 dark:border-emerald-800 dark:bg-emerald-950/40 dark:text-emerald-200">
                            {notice}
                        </div>
                    )}

                    {selectedOrder && (
                        <section className="flex flex-col gap-4 rounded-lg border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-[#161615]">
                            <h2 className="text-lg font-semibold">
                                {isGerman ? 'Befehls-Assistent' : 'Order Builder'}
                            </h2>
                            <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-4">
                                <div className="flex flex-col gap-1 sm:col-span-2">
                                    <label
                                        htmlFor="order-select"
                                        className="text-xs font-medium text-zinc-600 dark:text-zinc-400"
                                    >
                                        {isGerman ? 'Befehl' : 'Order'}
                                    </label>
                                    <select
                                        id="order-select"
                                        value={selectedOrder.code}
                                        onChange={(e) => handleSelectOrder(e.target.value)}
                                        className="rounded-md border border-zinc-300 bg-white px-3 py-2 text-sm dark:border-zinc-700 dark:bg-[#0a0a0a]"
                                    >
                                        {orders.map((o) => (
                                            <option key={o.code} value={o.code}>
                                                {(isGerman ? o.name_german : o.name) || o.code} ({o.code})
                                            </option>
                                        ))}
                                    </select>
                                </div>
                                {selectedOrder.has_date && (
                                    <div className="flex flex-col gap-1">
                                        <label className="text-xs font-medium text-zinc-600 dark:text-zinc-400">
                                            {isGerman ? 'Datum (optional)' : 'Date (optional)'}
                                        </label>
                                        <input
                                            type="text"
                                            value={orderDate}
                                            onChange={(e) => setOrderDate(e.target.value)}
                                            placeholder="0"
                                            className="rounded-md border border-zinc-300 bg-transparent px-3 py-2 text-sm dark:border-zinc-700"
                                        />
                                    </div>
                                )}
                                {selectedOrder.has_retries && (
                                    <div className="flex flex-col gap-1">
                                        <label className="text-xs font-medium text-zinc-600 dark:text-zinc-400">
                                            {isGerman ? 'Wiederholungen (Versuche)' : 'Retries'}
                                        </label>
                                        <input
                                            type="text"
                                            value={retries}
                                            onChange={(e) => setRetries(e.target.value)}
                                            placeholder="0"
                                            className="rounded-md border border-zinc-300 bg-transparent px-3 py-2 text-sm dark:border-zinc-700"
                                        />
                                    </div>
                                )}
                                {selectedOrder.has_repeats && (
                                    <div className="flex flex-col gap-1">
                                        <label className="text-xs font-medium text-zinc-600 dark:text-zinc-400">
                                            {isGerman ? 'Wiederholungen (Tage)' : 'Repeats'}
                                        </label>
                                        <input
                                            type="text"
                                            value={repeats}
                                            onChange={(e) => setRepeats(e.target.value)}
                                            placeholder="0"
                                            className="rounded-md border border-zinc-300 bg-transparent px-3 py-2 text-sm dark:border-zinc-700"
                                        />
                                    </div>
                                )}
                                {selectedOrder.has_executor && (
                                    <div className="flex flex-col gap-1">
                                        <label className="text-xs font-medium text-zinc-600 dark:text-zinc-400">
                                            {isGerman ? 'Ausführender' : 'Executor'}
                                        </label>
                                        <input
                                            type="text"
                                            value={executor}
                                            onChange={(e) => setExecutor(e.target.value)}
                                            placeholder="c#93012"
                                            className="rounded-md border border-zinc-300 bg-transparent px-3 py-2 text-sm dark:border-zinc-700"
                                        />
                                    </div>
                                )}
                                {selectedOrder.parameters.map((p, idx) => (
                                    <div key={`${selectedOrder.code}-${idx}`} className="flex flex-col gap-1">
                                        <label className="text-xs font-medium text-zinc-600 dark:text-zinc-400">
                                            {isGerman ? p.name_german : p.name}
                                            {p.optional ? ' (opt)' : ''}
                                        </label>
                                        <input
                                            type="text"
                                            value={paramValues[idx] ?? ''}
                                            onChange={(e) => setParamValues({ ...paramValues, [idx]: e.target.value })}
                                            placeholder={p.default_value}
                                            className="rounded-md border border-zinc-300 bg-transparent px-3 py-2 text-sm dark:border-zinc-700"
                                        />
                                    </div>
                                ))}
                            </div>
                            <div>
                                <button
                                    type="button"
                                    onClick={appendBuiltOrder}
                                    className="rounded-md border border-zinc-300 px-3 py-1.5 text-sm font-medium hover:bg-zinc-100 dark:border-zinc-700 dark:hover:bg-zinc-800"
                                >
                                    {isGerman ? 'Befehl hinzufügen' : 'Add Order to Move'}
                                </button>
                            </div>
                        </section>
                    )}

                    <form
                        onSubmit={handleSubmit}
                        className="flex flex-col gap-4 rounded-lg border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-[#161615]"
                    >
                        <div className="flex flex-col gap-1">
                            <label htmlFor="raw_move" className="text-lg font-semibold">
                                {isGerman ? 'Zugdatei' : 'Move File'}
                            </label>
                            <p className="text-xs text-zinc-500 dark:text-zinc-400">
                                {isGerman
                                    ? 'Befehle direkt einfügen oder oben zusammenstellen. beginne_Mys/beende_Mys wird bei Bedarf automatisch ergänzt.'
                                    : 'Paste a move file or build orders above. begin_Mys/end_Mys framing is added automatically if omitted.'}
                            </p>
                        </div>
                        <textarea
                            id="raw_move"
                            rows={10}
                            value={data.raw_move}
                            onChange={(e) => setData('raw_move', e.target.value)}
                            placeholder={
                                isGerman
                                    ? 'ruhe(,,,"c#93012",1)\nbewege(,,"c#93012",2,7)'
                                    : 'rest(,,,"c#93012",1)\nmove(,,"c#93012",2,7)'
                            }
                            className="w-full rounded-md border border-zinc-300 bg-transparent p-3 font-mono text-sm dark:border-zinc-700"
                        />
                        {errors.raw_move && <p className="text-xs text-red-600 dark:text-red-400">{errors.raw_move}</p>}
                        <div className="flex items-center gap-3">
                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-md bg-[#1b1b18] px-4 py-2 text-sm font-medium text-white hover:opacity-90 disabled:opacity-50 dark:bg-[#EDEDEC] dark:text-[#1b1b18]"
                            >
                                {processing
                                    ? isGerman
                                        ? 'Kompiliere...'
                                        : 'Compiling...'
                                    : isGerman
                                      ? 'Zug kompilieren & absenden'
                                      : 'Compile & Submit Move'}
                            </button>
                        </div>
                    </form>

                    {latest && (
                        <section className="flex flex-col gap-3 rounded-lg border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-[#161615]">
                            <div className="flex flex-wrap items-center justify-between gap-2">
                                <h2 className="text-lg font-semibold">
                                    {isGerman ? 'Letzter Kompilierungsbericht' : 'Latest Compilation Report'}
                                </h2>
                                <span className="text-xs text-zinc-500 dark:text-zinc-400">
                                    #{latest.id} · {latest.status} · {latest.order_count} orders ·{' '}
                                    {latest.syntax_errors} errors
                                </span>
                            </div>
                            {latest.rejection_reason ? (
                                <p className="text-sm text-amber-700 dark:text-amber-300">{latest.rejection_reason}</p>
                            ) : (
                                <pre className="overflow-x-auto rounded-md bg-zinc-50 p-4 font-mono text-xs leading-relaxed dark:bg-[#0a0a0a]">
                                    {isGerman ? latest.report_german : latest.report_english}
                                </pre>
                            )}
                        </section>
                    )}
                </main>
            </div>
        </>
    );
}
