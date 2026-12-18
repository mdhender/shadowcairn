import { Head, Link } from '@inertiajs/react';

import SiteLayout, { useLocale } from '../layouts/SiteLayout';

const germanReasons: Record<number, string> = {
    400: 'Ungültige Anfrage',
    401: 'Nicht angemeldet',
    403: 'Zugriff verweigert',
    404: 'Seite nicht gefunden',
    405: 'Methode nicht erlaubt',
    408: 'Zeitüberschreitung der Anfrage',
    409: 'Konflikt',
    410: 'Nicht mehr verfügbar',
    413: 'Inhalt zu groß',
    419: 'Seite abgelaufen',
    422: 'Inhalt nicht verarbeitbar',
    429: 'Zu viele Anfragen',
    500: 'Serverfehler',
    502: 'Ungültige Antwort vom Gateway',
    503: 'Dienst nicht verfügbar',
    504: 'Zeitüberschreitung des Gateways',
};

interface Props {
    error: {
        status: number;
        message: string;
    };
}

export default function Error({ error }: Props) {
    const locale = useLocale();
    const isGerman = locale === 'de';
    // The server sends English HTTP reason phrases, except that a 403 may explain the refusal in its own words.
    const message =
        isGerman && (error.status !== 403 || error.message === 'Forbidden')
            ? (germanReasons[error.status] ?? error.message)
            : error.message;

    return (
        <SiteLayout maxWidth="md" centered>
            <Head title={`${error.status} ${message}`} />
            <div className="flex flex-col items-center gap-5 rounded-xl border border-zinc-200 bg-white p-8 text-center shadow-xs dark:border-zinc-800 dark:bg-[#161615]">
                <div className="flex items-center gap-4 text-[#706f6c] dark:text-zinc-400">
                    <span className="border-r border-[#1b1b18]/15 pr-4 font-serif text-2xl font-medium text-[#1b1b18] dark:border-white/15 dark:text-[#EDEDEC]">
                        {error.status}
                    </span>
                    <p className="text-sm">{message}</p>
                </div>
                <Link
                    href="/"
                    className="rounded-md border border-zinc-300 px-4 py-1.5 text-sm font-medium text-[#1b1b18] hover:bg-zinc-100 dark:border-zinc-700 dark:text-[#EDEDEC] dark:hover:bg-zinc-800"
                >
                    {isGerman ? 'Zur Startseite' : 'Return home'}
                </Link>
            </div>
        </SiteLayout>
    );
}
