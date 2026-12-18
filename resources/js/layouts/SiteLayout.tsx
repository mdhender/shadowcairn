import { Link, router, usePage } from '@inertiajs/react';
import { type ReactNode, useEffect, useState } from 'react';

import type { Locale, SharedProps } from '../types';

type MaxWidth = 'md' | '4xl' | '5xl' | '6xl' | 'full';

interface SiteLayoutProps {
    children: ReactNode;
    maxWidth?: MaxWidth;
    centered?: boolean;
}

interface NavItem {
    href: string;
    label: string;
    external?: boolean;
    accent?: boolean;
    match: (path: string) => boolean;
}

const maxWidthClasses: Record<MaxWidth, string> = {
    md: 'max-w-md',
    '4xl': 'max-w-4xl',
    '5xl': 'max-w-5xl',
    '6xl': 'max-w-6xl',
    full: 'max-w-7xl',
};

const copy: Record<
    Locale,
    {
        tagline: string;
        home: string;
        news: string;
        docs: string;
        rss: string;
        setup: string;
        moves: string;
        reports: string;
        bugs: string;
        account: string;
        gm: string;
        signIn: string;
        register: string;
        signOut: string;
        menu: string;
        closeMenu: string;
        language: string;
        publicNav: string;
        playerNav: string;
    }
> = {
    en: {
        tagline: 'The Mystical Realms · Fantasy Play-by-Email Strategy',
        home: 'Home',
        news: 'News',
        docs: 'Docs',
        rss: 'RSS',
        setup: 'Setup',
        moves: 'Moves',
        reports: 'Reports',
        bugs: 'Bugs',
        account: 'Account',
        gm: 'GM',
        signIn: 'Sign in',
        register: 'Register',
        signOut: 'Sign out',
        menu: 'Open navigation menu',
        closeMenu: 'Close navigation menu',
        language: 'Language',
        publicNav: 'Site',
        playerNav: 'Player',
    },
    de: {
        tagline: 'Die Mystischen Reiche · Fantasy-E-Mail-Strategiespiel',
        home: 'Startseite',
        news: 'Neuigkeiten',
        docs: 'Handbuch',
        rss: 'RSS',
        setup: 'Aufbau',
        moves: 'Züge',
        reports: 'Auswertungen',
        bugs: 'Fehler',
        account: 'Konto',
        gm: 'SL',
        signIn: 'Anmelden',
        register: 'Registrieren',
        signOut: 'Abmelden',
        menu: 'Navigationsmenü öffnen',
        closeMenu: 'Navigationsmenü schließen',
        language: 'Sprache',
        publicNav: 'Website',
        playerNav: 'Spieler',
    },
};

function stripQuery(url: string): string {
    const idx = url.indexOf('?');
    return idx === -1 ? url : url.slice(0, idx);
}

export function useLocale(): Locale {
    const { props } = usePage<SharedProps>();
    return props.locale === 'de' ? 'de' : 'en';
}

// realDate shows the server's UTC calendar date, so a legacy news item dated
// midnight keeps its day in every reader's time zone.
export function realDate(value: string | null, locale: Locale): string {
    if (!value) return '';
    const iso = value.replace(' ', 'T');
    const d = new Date(/Z|[+-]\d\d:\d\d$/.test(iso) ? iso : `${iso}Z`);
    if (Number.isNaN(d.getTime())) return '';
    return d.toLocaleDateString(locale === 'de' ? 'de-DE' : 'en-US', {
        year: 'numeric',
        month: 'short',
        day: 'numeric',
        timeZone: 'UTC',
    });
}

export default function SiteLayout({ children, maxWidth = '5xl', centered = false }: SiteLayoutProps) {
    const page = usePage<SharedProps>();
    const user = page.props.auth?.user ?? null;
    const locale: Locale = page.props.locale === 'de' ? 'de' : 'en';
    const status = typeof page.props.status === 'string' && page.props.status !== '' ? page.props.status : null;
    const currentPath = stripQuery(page.url || '/');
    const t = copy[locale];

    const [mobileOpen, setMobileOpen] = useState(false);

    useEffect(() => {
        document.documentElement.lang = locale;
    }, [locale]);

    useEffect(() => {
        setMobileOpen(false);
    }, [page.url]);

    const publicLinks: NavItem[] = [
        { href: '/', label: t.home, match: (p) => p === '/' },
        { href: '/news', label: t.news, match: (p) => p === '/news' || p.startsWith('/news/') },
        { href: '/docs/', label: t.docs, external: true, match: (p) => p.startsWith('/docs') },
        { href: '/feed.xml', label: t.rss, external: true, match: () => false },
    ];

    const playerLinks: NavItem[] = user
        ? [
              { href: '/setup', label: t.setup, match: (p) => p === '/setup' || p.startsWith('/setup/') },
              {
                  href: '/moves',
                  label: t.moves,
                  match: (p) =>
                      p === '/moves' || p.startsWith('/moves/') || /^\/games\/\d+\/positions\/\d+\/moves/.test(p),
              },
              {
                  href: '/reports',
                  label: t.reports,
                  match: (p) =>
                      p === '/reports' || p.startsWith('/reports/') || /^\/games\/\d+\/positions\/\d+\/report/.test(p),
              },
              { href: '/bugs', label: t.bugs, match: (p) => p === '/bugs' || p.startsWith('/bugs/') },
              { href: '/account', label: t.account, match: (p) => p === '/account' || p.startsWith('/account/') },
              ...(user.is_admin
                  ? [
                        {
                            href: '/gm',
                            label: t.gm,
                            accent: true,
                            match: (p: string) => p === '/gm' || p.startsWith('/gm/'),
                        },
                    ]
                  : []),
          ]
        : [];

    function switchLocale(next: Locale) {
        if (next === locale) return;
        router.put('/locale', { locale: next }, { preserveScroll: true });
    }

    function navLinkClasses(item: NavItem): string {
        const active = item.match(currentPath);
        if (item.accent) {
            return active
                ? 'rounded-md bg-amber-700 px-2.5 py-1.5 text-sm font-medium text-white dark:bg-amber-500 dark:text-zinc-950'
                : 'rounded-md border border-amber-600/40 bg-amber-50/70 px-2.5 py-1.5 text-sm font-medium text-amber-900 hover:bg-amber-100/80 dark:border-amber-500/40 dark:bg-amber-950/40 dark:text-amber-300 dark:hover:bg-amber-950/80';
        }
        return active
            ? 'rounded-md bg-stone-900/8 px-2.5 py-1.5 text-sm font-medium text-[#1b1b18] dark:bg-white/10 dark:text-[#EDEDEC]'
            : 'rounded-md px-2.5 py-1.5 text-sm font-medium text-zinc-600 hover:bg-stone-900/5 hover:text-[#1b1b18] dark:text-zinc-400 dark:hover:bg-white/5 dark:hover:text-[#EDEDEC]';
    }

    function renderNavItem(item: NavItem) {
        if (item.external) {
            return (
                <a key={item.href} href={item.href} className={navLinkClasses(item)}>
                    {item.label}
                </a>
            );
        }
        return (
            <Link
                key={item.href}
                href={item.href}
                className={navLinkClasses(item)}
                aria-current={item.match(currentPath) ? 'page' : undefined}
            >
                {item.label}
            </Link>
        );
    }

    return (
        <div className="flex min-h-screen flex-col bg-[#FDFDFC] text-[#1b1b18] dark:bg-[#0a0a0a] dark:text-[#EDEDEC]">
            <header className="sticky top-0 z-30 border-t-2 border-b border-t-amber-700/80 border-b-stone-200/90 bg-white/95 backdrop-blur-md dark:border-t-amber-500/70 dark:border-b-zinc-800 dark:bg-[#141413]/95">
                <div className="mx-auto flex h-15 max-w-7xl items-center justify-between gap-4 px-4 sm:px-6">
                    <div className="flex min-w-0 items-center gap-5">
                        <Link
                            href="/"
                            className="flex shrink-0 items-center gap-2.5 text-[#1b1b18] transition-opacity hover:opacity-85 dark:text-[#EDEDEC]"
                        >
                            <MysticoraEmblem className="h-6 w-6 text-amber-700 dark:text-amber-400" />
                            <span className="font-serif text-2xl leading-none tracking-tight">Mysticora</span>
                        </Link>

                        <nav aria-label="Primary" className="hidden items-center gap-1 lg:flex">
                            {publicLinks.map(renderNavItem)}

                            {playerLinks.length > 0 && (
                                <>
                                    <span aria-hidden="true" className="mx-2 h-4 w-px bg-stone-300 dark:bg-zinc-700" />
                                    {playerLinks.map(renderNavItem)}
                                </>
                            )}
                        </nav>
                    </div>

                    <div className="flex shrink-0 items-center gap-2.5">
                        <div
                            role="group"
                            aria-label={t.language}
                            className="inline-flex rounded-md border border-stone-200 bg-stone-100/80 p-0.5 text-xs font-medium dark:border-zinc-800 dark:bg-zinc-900"
                        >
                            <button
                                type="button"
                                onClick={() => switchLocale('en')}
                                aria-pressed={locale === 'en'}
                                className={`rounded px-2 py-1 transition-colors ${
                                    locale === 'en'
                                        ? 'bg-white text-[#1b1b18] shadow-2xs dark:bg-zinc-800 dark:text-[#EDEDEC]'
                                        : 'text-zinc-500 hover:text-[#1b1b18] dark:text-zinc-400 dark:hover:text-[#EDEDEC]'
                                }`}
                            >
                                EN
                            </button>
                            <button
                                type="button"
                                onClick={() => switchLocale('de')}
                                aria-pressed={locale === 'de'}
                                className={`rounded px-2 py-1 transition-colors ${
                                    locale === 'de'
                                        ? 'bg-white text-[#1b1b18] shadow-2xs dark:bg-zinc-800 dark:text-[#EDEDEC]'
                                        : 'text-zinc-500 hover:text-[#1b1b18] dark:text-zinc-400 dark:hover:text-[#EDEDEC]'
                                }`}
                            >
                                DE
                            </button>
                        </div>

                        <div className="hidden items-center gap-2 lg:flex">
                            {user ? (
                                <>
                                    <Link
                                        href="/account"
                                        className="hidden max-w-36 truncate text-sm text-zinc-600 hover:text-[#1b1b18] xl:inline dark:text-zinc-400 dark:hover:text-[#EDEDEC]"
                                        title={user.email}
                                    >
                                        {user.name}
                                    </Link>
                                    <Link
                                        href="/logout"
                                        method="post"
                                        as="button"
                                        className="rounded-md border border-zinc-300 px-3 py-1.5 text-sm font-medium text-zinc-700 hover:bg-zinc-100 dark:border-zinc-700 dark:text-zinc-200 dark:hover:bg-zinc-800"
                                    >
                                        {t.signOut}
                                    </Link>
                                </>
                            ) : (
                                <>
                                    <Link
                                        href="/login"
                                        className="rounded-md px-3 py-1.5 text-sm font-medium text-zinc-700 hover:bg-stone-900/5 hover:text-[#1b1b18] dark:text-zinc-300 dark:hover:bg-white/5 dark:hover:text-[#EDEDEC]"
                                    >
                                        {t.signIn}
                                    </Link>
                                    <Link
                                        href="/register"
                                        className="rounded-md bg-[#1b1b18] px-3 py-1.5 text-sm font-medium text-white hover:opacity-90 dark:bg-[#EDEDEC] dark:text-[#1b1b18]"
                                    >
                                        {t.register}
                                    </Link>
                                </>
                            )}
                        </div>

                        <button
                            type="button"
                            onClick={() => setMobileOpen((open) => !open)}
                            aria-expanded={mobileOpen}
                            aria-label={mobileOpen ? t.closeMenu : t.menu}
                            className="inline-flex items-center justify-center rounded-md border border-stone-200 p-1.5 text-zinc-700 hover:bg-stone-100 lg:hidden dark:border-zinc-800 dark:text-zinc-300 dark:hover:bg-zinc-800"
                        >
                            {mobileOpen ? <CloseIcon className="h-5 w-5" /> : <MenuIcon className="h-5 w-5" />}
                        </button>
                    </div>
                </div>

                {mobileOpen && (
                    <div className="border-t border-stone-200 bg-white px-4 py-4 lg:hidden dark:border-zinc-800 dark:bg-[#141413]">
                        <div className="mx-auto flex max-w-7xl flex-col gap-4">
                            <div className="flex flex-col gap-1">
                                <span className="px-2.5 text-xs font-medium tracking-wider text-zinc-500 uppercase dark:text-zinc-400">
                                    {t.publicNav}
                                </span>
                                <div className="flex flex-wrap gap-1">{publicLinks.map(renderNavItem)}</div>
                            </div>

                            {playerLinks.length > 0 && (
                                <div className="flex flex-col gap-1 border-t border-stone-100 pt-3 dark:border-zinc-800">
                                    <span className="px-2.5 text-xs font-medium tracking-wider text-zinc-500 uppercase dark:text-zinc-400">
                                        {t.playerNav}
                                    </span>
                                    <div className="flex flex-wrap gap-1">{playerLinks.map(renderNavItem)}</div>
                                </div>
                            )}

                            <div className="flex flex-wrap items-center justify-between gap-3 border-t border-stone-100 pt-3 dark:border-zinc-800">
                                {user ? (
                                    <>
                                        <Link
                                            href="/account"
                                            className="text-sm font-medium text-zinc-700 dark:text-zinc-300"
                                        >
                                            {user.name}
                                        </Link>
                                        <Link
                                            href="/logout"
                                            method="post"
                                            as="button"
                                            className="rounded-md border border-zinc-300 px-3 py-1.5 text-sm font-medium text-zinc-700 hover:bg-zinc-100 dark:border-zinc-700 dark:text-zinc-200 dark:hover:bg-zinc-800"
                                        >
                                            {t.signOut}
                                        </Link>
                                    </>
                                ) : (
                                    <div className="flex items-center gap-2">
                                        <Link
                                            href="/login"
                                            className="rounded-md border border-zinc-300 px-3 py-1.5 text-sm font-medium dark:border-zinc-700"
                                        >
                                            {t.signIn}
                                        </Link>
                                        <Link
                                            href="/register"
                                            className="rounded-md bg-[#1b1b18] px-3 py-1.5 text-sm font-medium text-white dark:bg-[#EDEDEC] dark:text-[#1b1b18]"
                                        >
                                            {t.register}
                                        </Link>
                                    </div>
                                )}
                            </div>
                        </div>
                    </div>
                )}
            </header>

            {status && (
                <div className="border-b border-amber-200 bg-amber-50 px-4 py-2.5 text-center text-sm text-amber-950 dark:border-amber-900/60 dark:bg-amber-950/50 dark:text-amber-200">
                    {status}
                </div>
            )}

            <main
                className={
                    centered
                        ? 'flex flex-1 flex-col items-center justify-center px-4 py-10 sm:px-6'
                        : 'flex-1 px-4 py-8 sm:px-6 sm:py-10'
                }
            >
                <div className={`mx-auto w-full ${maxWidthClasses[maxWidth]}`}>{children}</div>
            </main>

            <footer className="border-t border-stone-200/80 bg-white/70 dark:border-zinc-800 dark:bg-[#141413]/70">
                <div className="mx-auto flex max-w-7xl flex-col items-start justify-between gap-4 px-4 py-6 text-xs text-zinc-500 sm:flex-row sm:items-center sm:px-6 dark:text-zinc-400">
                    <div className="flex items-center gap-2">
                        <MysticoraEmblem className="h-4 w-4 text-amber-700/80 dark:text-amber-400/80" />
                        <span>{t.tagline}</span>
                    </div>
                    <div className="flex flex-wrap items-center gap-x-4 gap-y-1">
                        <Link href="/" className="hover:text-[#1b1b18] dark:hover:text-[#EDEDEC]">
                            {t.home}
                        </Link>
                        <Link href="/news" className="hover:text-[#1b1b18] dark:hover:text-[#EDEDEC]">
                            {t.news}
                        </Link>
                        <a href="/docs/" className="hover:text-[#1b1b18] dark:hover:text-[#EDEDEC]">
                            {t.docs}
                        </a>
                        <a href="/feed.xml" className="hover:text-[#1b1b18] dark:hover:text-[#EDEDEC]">
                            {t.rss}
                        </a>
                        <a
                            href="https://github.com/mdhender/shadowcairn"
                            target="_blank"
                            rel="noopener noreferrer"
                            className="hover:text-[#1b1b18] dark:hover:text-[#EDEDEC]"
                        >
                            GitHub
                        </a>
                        {user ? (
                            <>
                                <Link href="/setup" className="hover:text-[#1b1b18] dark:hover:text-[#EDEDEC]">
                                    {t.setup}
                                </Link>
                                <Link href="/moves" className="hover:text-[#1b1b18] dark:hover:text-[#EDEDEC]">
                                    {t.moves}
                                </Link>
                                <Link href="/reports" className="hover:text-[#1b1b18] dark:hover:text-[#EDEDEC]">
                                    {t.reports}
                                </Link>
                                <Link href="/bugs" className="hover:text-[#1b1b18] dark:hover:text-[#EDEDEC]">
                                    {t.bugs}
                                </Link>
                                <Link href="/account" className="hover:text-[#1b1b18] dark:hover:text-[#EDEDEC]">
                                    {t.account}
                                </Link>
                                {user.is_admin && (
                                    <Link href="/gm" className="hover:text-[#1b1b18] dark:hover:text-[#EDEDEC]">
                                        {t.gm}
                                    </Link>
                                )}
                            </>
                        ) : (
                            <>
                                <Link href="/login" className="hover:text-[#1b1b18] dark:hover:text-[#EDEDEC]">
                                    {t.signIn}
                                </Link>
                                <Link href="/register" className="hover:text-[#1b1b18] dark:hover:text-[#EDEDEC]">
                                    {t.register}
                                </Link>
                            </>
                        )}
                    </div>
                </div>
            </footer>
        </div>
    );
}

function MysticoraEmblem({ className }: { className?: string }) {
    return (
        <svg viewBox="0 0 24 24" fill="none" aria-hidden="true" className={className}>
            <path
                d="M12 2L14.6 8.4L21 11L14.6 13.6L12 20L9.4 13.6L3 11L9.4 8.4L12 2Z"
                stroke="currentColor"
                strokeWidth="1.6"
                strokeLinejoin="round"
            />
            <circle cx="12" cy="11" r="2" fill="currentColor" />
            <path d="M7 21.5H17" stroke="currentColor" strokeWidth="1.4" strokeLinecap="round" />
        </svg>
    );
}

function MenuIcon({ className }: { className?: string }) {
    return (
        <svg viewBox="0 0 24 24" fill="none" aria-hidden="true" className={className}>
            <path d="M4 7H20M4 12H20M4 17H20" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" />
        </svg>
    );
}

function CloseIcon({ className }: { className?: string }) {
    return (
        <svg viewBox="0 0 24 24" fill="none" aria-hidden="true" className={className}>
            <path d="M6 6L18 18M18 6L6 18" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" />
        </svg>
    );
}
