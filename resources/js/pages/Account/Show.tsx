import { Form, Head, usePage } from '@inertiajs/react';

import SiteLayout, { useLocale } from '../../layouts/SiteLayout';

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

const copy = {
    en: {
        account: 'Account',
        intro: 'Balance, holiday substitute settings, linked positions, and billing ledger.',
        balance: 'Current Balance',
        creditLimit: 'Credit Limit',
        billingStatus: 'Billing Status',
        goodStanding: 'Good standing',
        belowLimit: 'Below credit limit',
        profile: 'Profile & Holiday Substitute',
        firstName: 'First Name',
        lastName: 'Last Name',
        language: 'Language',
        headerPassword: 'Legacy Move Header Password (optional)',
        keepPassword: 'Leave blank to keep unchanged',
        allowSubstitute: 'Permanently allow holiday substitute player',
        holidayStart: 'Holiday Start (YYYY-MM-DD)',
        holidayEnd: 'Holiday End (YYYY-MM-DD)',
        saving: 'Saving…',
        save: 'Save Settings',
        positions: 'Your Positions',
        noPositions: 'No positions linked to this account yet.',
        position: 'Position',
        game: 'Game',
        movesSent: 'Moves sent',
        freeMode: 'Free mode',
        substitute: 'Substitute Account #',
        setSub: 'Set Sub',
        ledger: 'Billing Ledger',
        noTransactions: 'No transactions recorded yet.',
        date: 'Date',
        type: 'Type',
        amount: 'Amount',
        balanceColumn: 'Balance',
        remark: 'Remark',
    },
    de: {
        account: 'Konto',
        intro: 'Kontostand, Urlaubsvertretung, verknüpfte Positionen und Buchungsübersicht.',
        balance: 'Aktueller Kontostand',
        creditLimit: 'Kreditlimit',
        billingStatus: 'Kontostatus',
        goodStanding: 'Ausgeglichen',
        belowLimit: 'Unter dem Kreditlimit',
        profile: 'Profil & Urlaubsvertretung',
        firstName: 'Vorname',
        lastName: 'Nachname',
        language: 'Sprache',
        headerPassword: 'Altes Zug-Kopfzeilen-Passwort (optional)',
        keepPassword: 'Leer lassen, um es nicht zu ändern',
        allowSubstitute: 'Urlaubsvertretung dauerhaft erlauben',
        holidayStart: 'Urlaubsbeginn (JJJJ-MM-TT)',
        holidayEnd: 'Urlaubsende (JJJJ-MM-TT)',
        saving: 'Wird gespeichert…',
        save: 'Einstellungen speichern',
        positions: 'Deine Positionen',
        noPositions: 'Mit diesem Konto sind noch keine Positionen verknüpft.',
        position: 'Position',
        game: 'Spiel',
        movesSent: 'Gesendete Züge',
        freeMode: 'Freier Modus',
        substitute: 'Vertretungskonto #',
        setSub: 'Vertretung setzen',
        ledger: 'Buchungsübersicht',
        noTransactions: 'Bisher wurden keine Buchungen erfasst.',
        date: 'Datum',
        type: 'Art',
        amount: 'Betrag',
        balanceColumn: 'Kontostand',
        remark: 'Bemerkung',
    },
};

function money(value: number, locale: 'en' | 'de'): string {
    const fixed = value.toFixed(2);
    return locale === 'de' ? fixed.replace('.', ',') : fixed;
}

export default function Show({ account, positions, transactions }: Props) {
    const locale = useLocale();
    const t = copy[locale];
    const page = usePage();
    const flash = (page.props as { flash?: { toast?: unknown } }).flash;
    const toast = typeof flash?.toast === 'string' ? flash.toast : null;

    return (
        <SiteLayout maxWidth="5xl">
            <Head title={`${t.account} #${account.id}`} />
            <div className="flex flex-col gap-8">
                <header className="border-b border-zinc-200 pb-4 dark:border-zinc-800">
                    <div className="flex flex-col gap-1">
                        <h1 className="text-2xl font-semibold tracking-tight">
                            {t.account} #{account.id} · {account.login_name}
                        </h1>
                        <p className="text-sm text-zinc-600 dark:text-zinc-400">{t.intro}</p>
                    </div>
                </header>

                {toast && (
                    <div className="rounded-lg border border-emerald-300 bg-emerald-50 px-4 py-3 text-sm text-emerald-900 dark:border-emerald-800 dark:bg-emerald-950 dark:text-emerald-200">
                        {toast}
                    </div>
                )}

                <section className="grid grid-cols-1 gap-4 sm:grid-cols-3">
                    <div className="rounded-lg border border-zinc-200 bg-white p-4 dark:border-zinc-800 dark:bg-[#161615]">
                        <p className="text-xs uppercase tracking-wide text-zinc-500">{t.balance}</p>
                        <p className="mt-1 text-2xl font-semibold">{money(account.balance, locale)}</p>
                    </div>
                    <div className="rounded-lg border border-zinc-200 bg-white p-4 dark:border-zinc-800 dark:bg-[#161615]">
                        <p className="text-xs uppercase tracking-wide text-zinc-500">{t.creditLimit}</p>
                        <p className="mt-1 text-2xl font-semibold">{money(account.credit_limit, locale)}</p>
                    </div>
                    <div className="rounded-lg border border-zinc-200 bg-white p-4 dark:border-zinc-800 dark:bg-[#161615]">
                        <p className="text-xs uppercase tracking-wide text-zinc-500">{t.billingStatus}</p>
                        <p
                            className={`mt-1 text-lg font-medium ${account.balance_ok ? 'text-emerald-700 dark:text-emerald-400' : 'text-red-600'}`}
                        >
                            {account.balance_ok ? t.goodStanding : t.belowLimit}
                        </p>
                    </div>
                </section>

                <section className="rounded-lg border border-zinc-200 bg-white p-6 dark:border-zinc-800 dark:bg-[#161615]">
                    <h2 className="text-lg font-semibold">{t.profile}</h2>
                    <Form action="/account" method="patch" className="mt-4 flex flex-col gap-4">
                        {({ errors, processing }) => (
                            <>
                                <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                                    <div className="flex flex-col gap-1">
                                        <label htmlFor="first_name" className="text-sm font-medium">
                                            {t.firstName}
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
                                            {t.lastName}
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
                                            {t.language}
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
                                            {t.headerPassword}
                                        </label>
                                        <input
                                            id="header_password"
                                            name="header_password"
                                            type="password"
                                            placeholder={t.keepPassword}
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
                                        {t.allowSubstitute}
                                    </label>
                                </div>

                                <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                                    <div className="flex flex-col gap-1">
                                        <label htmlFor="holiday_start" className="text-sm font-medium">
                                            {t.holidayStart}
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
                                            {t.holidayEnd}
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
                                        {processing ? t.saving : t.save}
                                    </button>
                                </div>
                            </>
                        )}
                    </Form>
                </section>

                <section className="rounded-lg border border-zinc-200 bg-white p-6 dark:border-zinc-800 dark:bg-[#161615]">
                    <h2 className="text-lg font-semibold">{t.positions}</h2>
                    {positions.length === 0 ? (
                        <p className="mt-2 text-sm text-zinc-600 dark:text-zinc-400">{t.noPositions}</p>
                    ) : (
                        <ul className="mt-4 flex flex-col gap-3">
                            {positions.map((pos) => (
                                <li
                                    key={`${pos.game_id}-${pos.id}`}
                                    className="flex flex-wrap items-center justify-between gap-4 rounded-md border border-zinc-200 p-3 text-sm dark:border-zinc-800"
                                >
                                    <div>
                                        <p className="font-medium">
                                            {(locale === 'de'
                                                ? pos.name_german || pos.name
                                                : pos.name || pos.name_german) || `${t.position} #${pos.id}`}
                                        </p>
                                        <p className="text-xs text-zinc-500">
                                            {t.game} {pos.game_id} · {t.position} #{pos.id} · {t.movesSent}:{' '}
                                            {pos.moves_sent_in}
                                            {pos.free_mode ? ` · ${t.freeMode}` : ''}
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
                                                <input type="hidden" name="holiday_end" value={account.holiday_end} />
                                                {account.allow_holiday_substitute && (
                                                    <input type="hidden" name="allow_holiday_substitute" value="1" />
                                                )}
                                                <input
                                                    name="holiday_substitute_account_id"
                                                    type="number"
                                                    defaultValue={pos.holiday_substitute_account_id ?? ''}
                                                    placeholder={t.substitute}
                                                    className="w-40 rounded-md border border-zinc-300 bg-transparent px-2 py-1 text-xs dark:border-zinc-700"
                                                />
                                                <button
                                                    type="submit"
                                                    disabled={processing}
                                                    className="rounded-md border border-zinc-300 px-2.5 py-1 text-xs font-medium hover:bg-zinc-100 dark:border-zinc-700 dark:hover:bg-zinc-800"
                                                >
                                                    {t.setSub}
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
                    <h2 className="text-lg font-semibold">{t.ledger}</h2>
                    {transactions.length === 0 ? (
                        <p className="mt-2 text-sm text-zinc-600 dark:text-zinc-400">{t.noTransactions}</p>
                    ) : (
                        <div className="mt-4 overflow-x-auto">
                            <table className="w-full text-left text-sm">
                                <thead className="border-b border-zinc-200 text-xs uppercase text-zinc-500 dark:border-zinc-800">
                                    <tr>
                                        <th className="py-2 pr-4">{t.date}</th>
                                        <th className="py-2 pr-4">{t.type}</th>
                                        <th className="py-2 pr-4 text-right">{t.amount}</th>
                                        <th className="py-2 pr-4 text-right">{t.balanceColumn}</th>
                                        <th className="py-2">{t.remark}</th>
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
                                                {tx.amount >= 0
                                                    ? `+${money(tx.amount, locale)}`
                                                    : money(tx.amount, locale)}
                                            </td>
                                            <td className="py-2 pr-4 text-right font-mono">
                                                {money(tx.new_balance, locale)}
                                            </td>
                                            <td className="py-2 text-zinc-600 dark:text-zinc-400">{tx.remark}</td>
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                        </div>
                    )}
                </section>
            </div>
        </SiteLayout>
    );
}
