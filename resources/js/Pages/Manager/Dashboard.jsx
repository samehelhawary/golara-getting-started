import { Head } from '@golara/bridge-react';
import ManagerLayout from '@/Components/ManagerLayout';
import DayChart from '@/Components/DayChart';

// minutes reads 112 as "1 h 52 min".
export function minutes(m) {
    if (!m) return '–';
    const h = Math.floor(m / 60);
    return h ? `${h} h ${m % 60} min` : `${m} min`;
}

function Number({ label, value, late }) {
    return (
        <div className={`rounded-xl border px-3.5 py-3 md:px-5 md:py-4 ${late ? 'border-late/30 bg-late-light text-late' : 'border-line bg-white'}`}>
            <dt className={`text-sm font-semibold ${late ? 'text-late' : 'text-soft'}`}>{label}</dt>
            <dd className="mt-0.5 text-2xl font-bold tabular-nums md:text-3xl">{value}</dd>
        </div>
    );
}

// CacheHits is how often the cache found what the app asked for.
function CacheHits({ cache }) {
    const reads = cache.hits + cache.misses;
    const rate = reads ? Math.round((cache.hits / reads) * 100) : 0;
    const since = new Date(cache.since).toLocaleTimeString('en-GB', { timeZone: 'UTC', hour: '2-digit', minute: '2-digit' });
    return (
        <div className="mt-6 border-t border-line pt-5">
            <h2 className="text-lg font-bold">Cache</h2>
            <p className="mt-1 text-sm text-soft">Reads since {since}, when the app started.</p>
            <p className="mt-3 text-2xl font-bold tabular-nums">{reads ? `${rate}% found` : 'No reads yet'}</p>
            <div className="mt-2 h-2.5 rounded-full bg-mist" role="img" aria-label={`${cache.hits} hits and ${cache.misses} misses`}>
                <div className="h-full rounded-full bg-go" style={{ width: `${rate}%` }} />
            </div>
            <p className="mt-2 flex justify-between text-sm"><span>{cache.hits.toLocaleString('en-GB')} hits</span><span className="text-soft">{cache.misses.toLocaleString('en-GB')} misses</span></p>
        </div>
    );
}

// The props come from DashboardController.Show: the JSON of desk.Dashboard,
// and cache: the counts of our own cache driver (episode 72), if it is used.
export default function Dashboard({ numbers, cache }) {
    const most = Math.max(1, ...numbers.priorities.map((p) => p.open));
    const total = numbers.days.reduce((n, d) => n + d.new, 0);

    return (
        <>
            <Head title="Dashboard" />
            <h1 className="text-2xl font-bold tracking-tight md:text-3xl">Dashboard</h1>
            <p className="mt-1 text-soft">How the desk is doing, as of now.</p>

            <dl className="mt-6 grid grid-cols-2 gap-3 lg:grid-cols-4">
                <Number label="Open" value={numbers.open} />
                <Number label="Late" value={numbers.late} late={numbers.late > 0} />
                <Number label="Solved in 7 days" value={numbers.solved_week} />
                <Number label="First answer, median" value={minutes(numbers.first_answer_minutes)} />
            </dl>

            <div className="mt-6 grid gap-6 xl:grid-cols-[1fr_320px]">
                <section className="min-w-0 rounded-xl border border-line p-4 md:p-6">
                    <h2 className="text-lg font-bold">New tickets per day</h2>
                    <p className="mb-4 text-sm text-soft">The last four weeks: {total} tickets.</p>
                    <DayChart days={numbers.days} label={`New tickets per day, the last four weeks: ${total} in all`} />
                </section>
                <section className="rounded-xl border border-line p-4 md:p-6">
                    <h2 className="text-lg font-bold">Open, by priority</h2>
                    <ul className="mt-4 space-y-4">
                        {numbers.priorities.map((p) => (
                            <li key={p.name}>
                                <div className="flex justify-between text-sm"><span className="font-semibold">{p.label}</span><b className="tabular-nums">{p.open}</b></div>
                                <div className="mt-1.5 h-2.5 rounded-full bg-mist"><div className="h-full rounded-full bg-go" style={{ width: `${(p.open / most) * 100}%` }} /></div>
                            </li>
                        ))}
                    </ul>
                    {cache && <CacheHits cache={cache} />}
                </section>
            </div>
        </>
    );
}

Dashboard.layout = (page) => <ManagerLayout>{page}</ManagerLayout>;
