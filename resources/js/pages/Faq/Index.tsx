import { Head, Link } from '@inertiajs/react';

interface FaqItem {
    id: number;
    category: string;
    question: string;
    question_german: string;
    answer: string;
    answer_german: string;
}

interface Props {
    entries: FaqItem[];
}

export default function Index({ entries }: Props) {
    return (
        <>
            <Head title="Mysticora FAQ" />
            <div className="min-h-screen bg-[#FDFDFC] px-6 py-10 text-[#1b1b18] dark:bg-[#0a0a0a] dark:text-[#EDEDEC]">
                <main className="mx-auto flex max-w-4xl flex-col gap-8">
                    <header className="flex flex-wrap items-center justify-between gap-4 border-b border-zinc-200 pb-4 dark:border-zinc-800">
                        <div>
                            <h1 className="text-2xl font-semibold tracking-tight">Frequently Asked Questions</h1>
                            <p className="text-sm text-zinc-600 dark:text-zinc-400">
                                Answers on getting started, order syntax, billing, and game rules.
                            </p>
                        </div>
                        <div className="flex items-center gap-2 text-sm">
                            <Link
                                href="/news"
                                className="rounded-md border border-zinc-300 px-3 py-1.5 font-medium dark:border-zinc-700"
                            >
                                News
                            </Link>
                            <Link
                                href="/login"
                                className="rounded-md bg-[#1b1b18] px-3 py-1.5 font-medium text-white dark:bg-[#EDEDEC] dark:text-[#1b1b18]"
                            >
                                Sign in
                            </Link>
                        </div>
                    </header>

                    <div className="flex flex-col gap-4">
                        {entries.map((item) => (
                            <article
                                key={item.id}
                                className="rounded-lg border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-[#161615]"
                            >
                                <span className="text-xs uppercase tracking-wide text-zinc-500">{item.category}</span>
                                <h2 className="mt-1 text-base font-semibold">{item.question}</h2>
                                <p className="mt-2 text-sm text-zinc-700 dark:text-zinc-300">{item.answer}</p>
                                {item.question_german && (
                                    <div className="mt-3 border-t border-zinc-100 pt-3 text-sm dark:border-zinc-800">
                                        <h3 className="font-medium text-zinc-600 dark:text-zinc-400">
                                            {item.question_german}
                                        </h3>
                                        <p className="mt-1 text-zinc-600 dark:text-zinc-400">{item.answer_german}</p>
                                    </div>
                                )}
                            </article>
                        ))}
                    </div>
                </main>
            </div>
        </>
    );
}
