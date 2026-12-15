import { Form, Head, Link, usePage } from '@inertiajs/react';

interface AccountView {
    id: number;
    login_name: string;
    email: string;
    first_name: string;
    last_name: string;
    is_admin: boolean;
    is_test_player: boolean;
    setup_language_id: number;
    balance: number;
    credit_limit: number;
    balance_ok: boolean;
    allow_holiday_substitute: boolean;
    holiday_start: string;
    holiday_end: string;
}

interface PositionSummary {
    id: number;
    game_id: number;
    name: string;
    name_german: string;
    free_mode: boolean;
    moves_sent_in: number;
    holiday_substitute_account_id: number | null;
}

interface TransactionView {
    id: number;
    game_id: number | null;
    position_id: number | null;
    transaction_type: number;
    type_label: string;
    amount: number;
    new_balance: number;
    remark: string;
    reported: boolean;
    created_at: string;
}

interface Props {
    account: AccountView;
    positions: PositionSummary[];
    transactions: TransactionView[];
}

export default function Show({ account, positions, transactions }: Props) {
    const page = usePage();
    const flash = (page.props as { flash?: { toast?: unknown } }).flash;
    const toast = typeof flash?.toast === 'string' ? flash.toast : null;

    return (
        <>
            <Head title={`Account #${account.id}`} />
            <div className="min-h-screen bg-[#FDFDFC] px-6 py-10 text-[#1b1b18] dark:bg-[#0a0a0a] dark:text-[#EDEDEC]">
                <main className="mx-auto flex max-w-5xl flex-col gap-8">
                    <header className="flex flex-wrap items-center justify-between gap-4 border-b border-zinc-200 pb-4 dark:border-zinc-800">
                        <div className="flex flex-col gap-1">
                            <h1 className="text-2xl font-semibold tracking-tight">
                                Account #{account.id} · {account.login_name}
                            </h1>
                            <p className="text-sm text-zinc-600 dark:text-zinc-400">
                                Balance, holiday substitute settings, linked positions, and billing ledger.
                            </p>
                        </div>
                        <div className="flex flex-wrap items-center gap-2 text-sm">
                            <Link
                                href="/reports"
                                className="rounded-md border border-zinc-300 px-3 py-1.5 font-medium hover:bg-zinc-100 dark:border-zinc-700 dark:hover:bg-zinc-800"
                            >
                                Reports
                            </Link>
                            <Link
                                href="/moves"
                                className="rounded-md border border-zinc-300 px-3 py-1.5 font-medium hover:bg-zinc-100 dark:border-zinc-700 dark:hover:bg-zinc-800"
                            >
                                Moves
                            </Link>
                            {account.is_admin && (
                                <Link
                                    href="/gm"
                                    className="rounded-md border border-amber-400 px-3 py-1.5 font-medium text-amber-800 hover:bg-amber-50 dark:border-amber-700 dark:text-amber-300 dark:hover:bg-amber-950"
                                >
                                    GM Tools
                                </Link>
                            )}
                            <Link
                                href="/logout"
                                method="post"
                                as="button"
                                className="rounded-md border border-zinc-300 px-3 py-1.5 font-medium hover:bg-zinc-100 dark:border-zinc-700 dark:hover:bg-zinc-800"
                            >
                                Sign out
                            </Link>
                        </div>
                    </header>

                    {toast && (
                        <div className="rounded-lg border border-emerald-300 bg-emerald-50 px-4 py-3 text-sm text-emerald-900 dark:border-emerald-800 dark:bg-emerald-950 dark:text-emerald-200">
                            {toast}
                        </div>
                    )}

                    <section className="grid grid-cols-1 gap-4 sm:grid-cols-3">
                        <div className="rounded-lg border border-zinc-200 bg-white p-4 dark:border-zinc-800 dark:bg-[#161615]">
                            <p className="text-xs uppercase tracking-wide text-zinc-500">Current Balance</p>
                            <p className="mt-1 text-2xl font-semibold">{account.balance.toFixed(2)}</p>
                        </div>
                        <div className="rounded-lg border border-zinc-200 bg-white p-4 dark:border-zinc-800 dark:bg-[#161615]">
                            <p className="text-xs uppercase tracking-wide text-zinc-500">Credit Limit</p>
                            <p className="mt-1 text-2xl font-semibold">{account.credit_limit.toFixed(2)}</p>
                        </div>
                        <div className="rounded-lg border border-zinc-200 bg-white p-4 dark:border-zinc-800 dark:bg-[#161615]">
                            <p className="text-xs uppercase tracking-wide text-zinc-500">Billing Status</p>
                            <p
                                className={`mt-1 text-lg font-medium ${account.balance_ok ? 'text-emerald-700 dark:text-emerald-400' : 'text-red-600'}`}
                            >
                                {account.balance_ok ? 'Good standing' : 'Below credit limit'}
                            </p>
                        </div>
                    </section>

                    <section className="rounded-lg border border-zinc-200 bg-white p-6 dark:border-zinc-800 dark:bg-[#161615]">
                        <h2 className="text-lg font-semibold">Profile & Holiday Substitute</h2>
                        <Form action="/account" method="patch" className="mt-4 flex flex-col gap-4">
                            {({ errors, processing }) => (
                                <>
                                    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                                        <div className="flex flex-col gap-1">
                                            <label htmlFor="first_name" className="text-sm font-medium">
                                                First Name
                                            </label>
                                            <input
                                                id="first_name"
                                                name="first_name"
                                                defaultValue={account.first_name}
                                                className="rounded-md border border-zinc-300 bg-transparent px-3 py-2 text-sm dark:border-zinc-700"
                                            />
                                        </div>
                                        <div className="flex flex-col gap-1">
                                            <label htmlFor="last_name" className="text-sm font-medium">
                                                Last Name
                                            </label>
                                            <input
                                                id="last_name"
                                                name="last_name"
                                                defaultValue={account.last_name}
                                                className="rounded-md border border-zinc-300 bg-transparent px-3 py-2 text-sm dark:border-zinc-700"
                                            />
                                        </div>
                                    </div>

                                    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                                        <div className="flex flex-col gap-1">
                                            <label htmlFor="setup_language_id" className="text-sm font-medium">
                                                Language
                                            </label>
                                            <select
                                                id="setup_language_id"
                                                name="setup_language_id"
                                                defaultValue={String(account.setup_language_id)}
                                                className="rounded-md border border-zinc-300 bg-transparent px-3 py-2 text-sm dark:border-zinc-700"
                                            >
                                                <option value="1">English</option>
                                                <option value="2">Deutsch</option>
                                            </select>
                                        </div>
                                        <div className="flex flex-col gap-1">
                                            <label htmlFor="header_password" className="text-sm font-medium">
                                                Legacy Move Header Password (optional)
                                            </label>
                                            <input
                                                id="header_password"
                                                name="header_password"
                                                type="password"
                                                placeholder="Leave blank to keep unchanged"
                                                className="rounded-md border border-zinc-300 bg-transparent px-3 py-2 text-sm dark:border-zinc-700"
                                            />
                                        </div>
                                    </div>

                                    <div className="flex items-center gap-2 pt-2">
                                        <input
                                            id="allow_holiday_substitute"
                                            name="allow_holiday_substitute"
                                            type="checkbox"
                                            defaultChecked={account.allow_holiday_substitute}
                                            className="h-4 w-4 rounded border-zinc-300"
                                        />
                                        <label htmlFor="allow_holiday_substitute" className="text-sm font-medium">
                                            Permanently allow holiday substitute player
                                        </label>
                                    </div>

                                    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                                        <div className="flex flex-col gap-1">
                                            <label htmlFor="holiday_start" className="text-sm font-medium">
                                                Holiday Start (YYYY-MM-DD)
                                            </label>
                                            <input
                                                id="holiday_start"
                                                name="holiday_start"
                                                defaultValue={account.holiday_start}
                                                placeholder="2026-07-01"
                                                className="rounded-md border border-zinc-300 bg-transparent px-3 py-2 text-sm dark:border-zinc-700"
                                            />
                                            {errors.holiday_start && (
                                                <p className="text-xs text-red-600">{errors.holiday_start}</p>
                                            )}
                                        </div>
                                        <div className="flex flex-col gap-1">
                                            <label htmlFor="holiday_end" className="text-sm font-medium">
                                                Holiday End (YYYY-MM-DD)
                                            </label>
                                            <input
                                                id="holiday_end"
                                                name="holiday_end"
                                                defaultValue={account.holiday_end}
                                                placeholder="2026-07-14"
                                                className="rounded-md border border-zinc-300 bg-transparent px-3 py-2 text-sm dark:border-zinc-700"
                                            />
                                            {errors.holiday_end && (
                                                <p className="text-xs text-red-600">{errors.holiday_end}</p>
                                            )}
                                        </div>
                                    </div>

                                    <div>
                                        <button
                                            type="submit"
                                            disabled={processing}
                                            className="rounded-md bg-[#1b1b18] px-4 py-2 text-sm font-medium text-white hover:opacity-90 disabled:opacity-50 dark:bg-[#EDEDEC] dark:text-[#1b1b18]"
                                        >
                                            {processing ? 'Saving…' : 'Save Settings'}
                                        </button>
                                    </div>
                                </>
                            )}
                        </Form>
                    </section>

                    <section className="rounded-lg border border-zinc-200 bg-white p-6 dark:border-zinc-800 dark:bg-[#161615]">
                        <h2 className="text-lg font-semibold">Your Positions</h2>
                        {positions.length === 0 ? (
                            <p className="mt-2 text-sm text-zinc-600 dark:text-zinc-400">
                                No positions linked to this account yet.
                            </p>
                        ) : (
                            <ul className="mt-4 flex flex-col gap-3">
                                {positions.map((pos) => (
                                    <li
                                        key={`${pos.game_id}-${pos.id}`}
                                        className="flex flex-wrap items-center justify-between gap-4 rounded-md border border-zinc-200 p-3 text-sm dark:border-zinc-800"
                                    >
                                        <div>
                                            <p className="font-medium">
                                                {pos.name || pos.name_german || `Position #${pos.id}`}
                                            </p>
                                            <p className="text-xs text-zinc-500">
                                                Game {pos.game_id} · Position #{pos.id} · Moves sent:{' '}
                                                {pos.moves_sent_in}
                                                {pos.free_mode ? ' · Free mode' : ''}
                                            </p>
                                        </div>
                                        <Form action="/account" method="patch" className="flex items-center gap-2">
                                            {({ processing }) => (
                                                <>
                                                    <input type="hidden" name="position_id" value={pos.id} />
                                                    <input type="hidden" name="position_game_id" value={pos.game_id} />
                                                    <input type="hidden" name="first_name" value={account.first_name} />
                                                    <input type="hidden" name="last_name" value={account.last_name} />
                                                    <input
                                                        type="hidden"
                                                        name="setup_language_id"
                                                        value={account.setup_language_id}
                                                    />
                                                    <input
                                                        type="hidden"
                                                        name="holiday_start"
                                                        value={account.holiday_start}
                                                    />
                                                    <input
                                                        type="hidden"
                                                        name="holiday_end"
                                                        value={account.holiday_end}
                                                    />
                                                    {account.allow_holiday_substitute && (
                                                        <input
                                                            type="hidden"
                                                            name="allow_holiday_substitute"
                                                            value="1"
                                                        />
                                                    )}
                                                    <input
                                                        name="holiday_substitute_account_id"
                                                        type="number"
                                                        defaultValue={pos.holiday_substitute_account_id ?? ''}
                                                        placeholder="Substitute Account #"
                                                        className="w-40 rounded-md border border-zinc-300 bg-transparent px-2 py-1 text-xs dark:border-zinc-700"
                                                    />
                                                    <button
                                                        type="submit"
                                                        disabled={processing}
                                                        className="rounded-md border border-zinc-300 px-2.5 py-1 text-xs font-medium hover:bg-zinc-100 dark:border-zinc-700 dark:hover:bg-zinc-800"
                                                    >
                                                        Set Sub
                                                    </button>
                                                </>
                                            )}
                                        </Form>
                                    </li>
                                ))}
                            </ul>
                        )}
                    </section>

                    <section className="rounded-lg border border-zinc-200 bg-white p-6 dark:border-zinc-800 dark:bg-[#161615]">
                        <h2 className="text-lg font-semibold">Billing Ledger</h2>
                        {transactions.length === 0 ? (
                            <p className="mt-2 text-sm text-zinc-600 dark:text-zinc-400">
                                No transactions recorded yet.
                            </p>
                        ) : (
                            <div className="mt-4 overflow-x-auto">
                                <table className="w-full text-left text-sm">
                                    <thead className="border-b border-zinc-200 text-xs uppercase text-zinc-500 dark:border-zinc-800">
                                        <tr>
                                            <th className="py-2 pr-4">Date</th>
                                            <th className="py-2 pr-4">Type</th>
                                            <th className="py-2 pr-4 text-right">Amount</th>
                                            <th className="py-2 pr-4 text-right">Balance</th>
                                            <th className="py-2">Remark</th>
                                        </tr>
                                    </thead>
                                    <tbody className="divide-y divide-zinc-200 dark:divide-zinc-800">
                                        {transactions.map((tx) => (
                                            <tr key={tx.id}>
                                                <td className="py-2 pr-4 whitespace-nowrap text-zinc-500">
                                                    {tx.created_at}
                                                </td>
                                                <td className="py-2 pr-4">{tx.type_label}</td>
                                                <td
                                                    className={`py-2 pr-4 text-right font-mono ${tx.amount >= 0 ? 'text-emerald-700 dark:text-emerald-400' : 'text-red-600'}`}
                                                >
                                                    {tx.amount >= 0 ? `+${tx.amount.toFixed(2)}` : tx.amount.toFixed(2)}
                                                </td>
                                                <td className="py-2 pr-4 text-right font-mono">
                                                    {tx.new_balance.toFixed(2)}
                                                </td>
                                                <td className="py-2 text-zinc-600 dark:text-zinc-400">{tx.remark}</td>
                                            </tr>
                                        ))}
                                    </tbody>
                                </table>
                            </div>
                        )}
                    </section>
                </main>
            </div>
        </>
    );
}
