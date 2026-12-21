import { useEffect } from 'react';
import { Head, router } from '@golara/bridge-react';
import { minutes } from '@/Pages/Manager/Dashboard';

// The public status page (episode 65). The SSR server renders it, so its
// HTML is there before any JavaScript runs. Dates are written the same way
// on the server and in the browser: the shop's time is UTC.
const time = (iso) => iso.slice(11, 16);
const day = (iso, opts) => new Date(iso).toLocaleDateString('en-GB', { timeZone: 'UTC', ...opts });

function Logo({ shop }) {
    return (
        <a href="/" className="flex items-center gap-3 text-xl font-bold tracking-tight whitespace-nowrap text-pine">
            <svg viewBox="0 0 32 32" className="size-8" aria-hidden="true"><rect x="3" y="24" width="26" height="4.5" rx="2.2" fill="currentColor" /><path d="M6 21.5a10 10 0 0 1 20 0z" fill="#f0c35a" /><rect x="14.2" y="5" width="3.6" height="7.5" rx="1.8" fill="currentColor" /></svg>
            Porter
            <small className="hidden border-s ps-3 text-base font-medium tracking-normal opacity-80 sm:inline">{shop}</small>
        </a>
    );
}

export default function Status({ status, shop }) {
    // A partial reload each minute: open or closed, and the numbers.
    useEffect(() => {
        const timer = setInterval(() => router.reload({ only: ['status'] }), 60000);
        return () => clearInterval(timer);
    }, []);
    const sameDay = (a, b) => a.slice(0, 10) === b.slice(0, 10);
    const back = status.open_now ? null : sameDay(status.opens, status.at) ? `today at ${time(status.opens)}` : `${day(status.opens, { weekday: 'long', day: 'numeric', month: 'long' })} at ${time(status.opens)}`;

    return (
        <>
            <Head title="How we're doing" />
            {/* The site's header, as on the Katana pages: plain links, full page loads. */}
            <header className="flex h-16 items-center justify-between border-b border-line px-5 md:h-[72px] md:px-12">
                <Logo shop={shop} />
                <nav className="flex items-center gap-6 font-semibold">
                    <a href="/" className="hidden sm:inline">Help centre</a>
                    <a href="/status" className="hidden md:inline" aria-current="page">Status</a>
                    <a href="/tickets/create">Send a ticket</a>
                </nav>
            </header>
            <main className="mx-auto max-w-2xl px-5 py-8 md:py-10">
                <h1 className="text-3xl font-bold tracking-tight">How we're doing</h1>
                <p className="mt-1 text-soft">The {shop} support team, right now. This page updates itself every minute you have it open.</p>

                <section className="mt-6 flex items-center gap-4 rounded-xl bg-pine px-5 py-5 text-white">
                    <span className={`size-3.5 shrink-0 rounded-full ring-4 ${status.open_now ? 'bg-[#5fd3a6] ring-[#5fd3a6]/25' : 'bg-brass ring-brass/25'}`} aria-hidden="true" />
                    <div>
                        <p className="text-xl font-bold">{status.open_now ? "We're open" : "We're closed"}</p>
                        <p className="text-mint">{status.open_now ? `Answering tickets until ${time(status.closes)}.` : `Back ${back}. Send a ticket now, and it's first in line.`}</p>
                    </div>
                </section>

                <h2 className="mt-8 text-xl font-bold">How fast we answer</h2>
                <p className="text-soft">Counted in working hours, Monday to Friday.</p>
                <ul className="mt-3 divide-y divide-line border-y border-line">
                    {status.promises.map((p) => (
                        <li key={p.priority} className="flex justify-between gap-4 py-3"><span className="font-semibold">{p.priority}</span><span>within {p.within}</span></li>
                    ))}
                </ul>

                <dl className="mt-6 grid grid-cols-2 gap-3">
                    <div className="rounded-xl border border-line px-4 py-3"><dt className="text-sm font-semibold text-soft">First answer this week</dt><dd className="text-2xl font-bold tabular-nums">{minutes(status.first_answer_minutes)}</dd><dd className="text-sm text-soft">half of them sooner</dd></div>
                    <div className="rounded-xl border border-line px-4 py-3"><dt className="text-sm font-semibold text-soft">Solved this week</dt><dd className="text-2xl font-bold tabular-nums">{status.solved_week}</dd><dd className="text-sm text-soft">tickets</dd></div>
                </dl>

                {status.holidays.length > 0 && (
                    <>
                        <h2 className="mt-8 text-xl font-bold">Closed on</h2>
                        <ul className="mt-3 divide-y divide-line border-y border-line">
                            {status.holidays.map((h) => (
                                <li key={h.date} className="flex justify-between gap-4 py-3"><span className="font-semibold">{h.name}</span><span>{day(h.date, { weekday: 'long', day: 'numeric', month: 'long' })}</span></li>
                            ))}
                        </ul>
                    </>
                )}

                <a href="/tickets/create" className="mt-8 inline-flex h-11 items-center rounded-lg bg-go px-5 font-semibold text-white hover:bg-pine">Send a ticket</a>
                <p className="mt-6 text-sm text-soft">Updated {day(status.at, { day: 'numeric', month: 'long' })} at {time(status.at)} (UTC).</p>
            </main>
        </>
    );
}
