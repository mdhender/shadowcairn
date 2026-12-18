import { Head, Link } from '@inertiajs/react';

import SiteLayout, { useLocale } from '../layouts/SiteLayout';

interface Props {
    error: {
        status: number;
        message: string;
    };
}

export default function Error({ error }: Props) {
    const locale = useLocale();
    const isGerman = locale === 'de';

    return (
        <SiteLayout maxWidth="md" centered>
            <Head title={`${error.status} ${error.message}`} />
            <div className="flex flex-col items-center gap-5 rounded-xl border border-zinc-200 bg-white p-8 text-center shadow-xs dark:border-zinc-800 dark:bg-[#161615]">
                <div className="flex items-center gap-4 text-[#706f6c] dark:text-zinc-400">
                    <span className="border-r border-[#1b1b18]/15 pr-4 font-serif text-2xl font-medium text-[#1b1b18] dark:border-white/15 dark:text-[#EDEDEC]">
                        {error.status}
                    </span>
                    <p className="text-sm">{error.message}</p>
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
