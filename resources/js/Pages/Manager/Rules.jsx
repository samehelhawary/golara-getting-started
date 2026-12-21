import { useEffect } from 'react';
import { Head, Link, router, useForm } from '@golara/bridge-react';
import ManagerLayout from '@/Components/ManagerLayout';

const priorities = [
    { name: 'urgent', label: 'Urgent' },
    { name: 'high', label: 'High' },
    { name: 'normal', label: 'Normal' },
    { name: 'low', label: 'Low' },
];

// when reads a time as "Mon 21 Dec, 14:26", in the shop's time (UTC).
const when = (iso) => {
    const d = new Date(iso);
    const date = d.toLocaleDateString('en-GB', { timeZone: 'UTC', weekday: 'short', day: 'numeric', month: 'short' });
    return `${date}, ${d.toISOString().slice(11, 16)}`;
};
const dayOf = (iso) => new Date(iso).toLocaleDateString('en-GB', { timeZone: 'UTC', weekday: 'long', day: 'numeric', month: 'long', year: 'numeric' });
const field = (bad) => `mt-1.5 block w-full rounded-lg font-normal focus:ring-3 ${bad ? 'border-late focus:border-late focus:ring-late/20' : 'border-[#b9c8c1] focus:border-go focus:ring-go/20'}`;

function Err({ message }) {
    return message ? <p className="mt-1.5 text-sm font-semibold text-late">{message}</p> : null;
}

function Hours({ form, name, label, suffix = 'hours' }) {
    return (
        <label className="block font-semibold">
            {label}
            <span className="relative block">
                <input type="number" inputMode="numeric" value={form.data[name]} onChange={(e) => form.setData(name, e.target.value)} className={`${field(form.errors[name])} pe-16 tabular-nums`} />
                <span className="pointer-events-none absolute inset-y-0 end-3 grid place-items-center text-sm font-normal text-soft">{suffix}</span>
            </span>
            <Err message={form.errors[name]} />
        </label>
    );
}

// The props come from RulesController.Edit: rules, holidays, numbers.
export default function Rules({ rules, holidays, numbers }) {
    const form = useForm({ urgent: rules.urgent, high: rules.high, normal: rules.normal, low: rules.low, opens: rules.opens, closes: rules.closes });
    const holiday = useForm({ date: '', name: '' });

    // Every 15 seconds, only the numbers come again: a partial reload.
    // The forms keep what is typed in them.
    useEffect(() => {
        const timer = setInterval(() => router.reload({ only: ['numbers'] }), 15000);
        return () => clearInterval(timer);
    }, []);

    function save(e) {
        e.preventDefault();
        // Saved: what is in the form is the rules now, so it isn't "not saved".
        form.put('/manager/rules', { preserveScroll: true, onSuccess: () => form.setDefaults() });
    }

    function addHoliday(e) {
        e.preventDefault();
        holiday.post('/manager/holidays', { errorBag: 'holiday', preserveScroll: true, onSuccess: () => holiday.reset() });
    }

    return (
        <>
            <Head title="Deadline rules" />
            <h1 className="text-2xl font-bold tracking-tight md:text-3xl">Deadline rules</h1>
            <p className="mt-1 max-w-2xl text-soft">How long the team has to answer, in working hours. New tickets get the rules you save; tickets that have a deadline keep theirs.</p>

            <div className="mt-6 grid gap-6 xl:grid-cols-[1fr_340px]">
                <div className="space-y-6">
                    <form onSubmit={save} className="rounded-xl border border-line p-4 md:p-6">
                        <h2 className="text-lg font-bold">Time to answer</h2>
                        <div className="mt-4 grid gap-4 sm:grid-cols-2">
                            {priorities.map((p) => <Hours key={p.name} form={form} name={p.name} label={p.label} />)}
                        </div>
                        <h2 className="mt-8 text-lg font-bold">Working hours</h2>
                        <p className="text-sm text-soft">Monday to Friday, except the holidays below.</p>
                        <div className="mt-4 grid gap-4 sm:grid-cols-2">
                            <Hours form={form} name="opens" label="Opens at" suffix=":00" />
                            <Hours form={form} name="closes" label="Closes at" suffix=":00" />
                        </div>
                        <div className="mt-6 flex items-center gap-4">
                            <button disabled={form.processing || !form.isDirty} className="inline-flex h-11 items-center rounded-lg bg-go px-5 font-semibold text-white hover:bg-pine disabled:opacity-50">Save the rules</button>
                            {form.isDirty && <span className="text-sm text-soft">Not saved yet</span>}
                        </div>
                    </form>

                    <section className="rounded-xl border border-line p-4 md:p-6">
                        <h2 className="text-lg font-bold">Holidays</h2>
                        <p className="text-sm text-soft">Days the shop is closed: no working hours count on them.</p>
                        <ul className="mt-3 divide-y divide-line border-y border-line">
                            {holidays.map((h) => (
                                <li key={h.id} className="flex items-center justify-between gap-3 py-3">
                                    <span><b>{h.name}</b><span className="block text-sm text-soft">{dayOf(h.date)}</span></span>
                                    <Link href={`/manager/holidays/${h.id}`} method="delete" preserveScroll className="text-sm font-semibold text-late underline underline-offset-4">Remove</Link>
                                </li>
                            ))}
                            {holidays.length === 0 && <li className="py-3 text-soft">No holidays ahead.</li>}
                        </ul>
                        <form onSubmit={addHoliday} className="mt-4 grid gap-4 sm:grid-cols-[180px_1fr_auto] sm:items-start">
                            <label className="block font-semibold">
                                Day
                                <input type="date" value={holiday.data.date} onChange={(e) => holiday.setData('date', e.target.value)} className={field(holiday.errors.date)} />
                                <Err message={holiday.errors.date} />
                            </label>
                            <label className="block font-semibold">
                                Name
                                <input value={holiday.data.name} onChange={(e) => holiday.setData('name', e.target.value)} placeholder="Boxing Day" className={field(holiday.errors.name)} />
                                <Err message={holiday.errors.name} />
                            </label>
                            <button disabled={holiday.processing} className="inline-flex h-11 items-center rounded-lg border border-line px-5 font-semibold hover:border-go sm:mt-7">Add</button>
                        </form>
                    </section>
                </div>

                <aside className="h-fit rounded-xl border border-line bg-mist p-4 md:p-6 xl:sticky xl:top-6" aria-live="polite">
                    <h2 className="text-lg font-bold">Right now</h2>
                    <p className="text-sm text-soft">Counted at {new Date(numbers.at).toLocaleTimeString('en-GB', { timeZone: 'UTC' })}, again every 15 seconds.</p>
                    <dl className="mt-4 grid grid-cols-2 gap-3">
                        <div className="rounded-xl border border-line bg-white px-3.5 py-3"><dt className="text-sm font-semibold text-soft">Open</dt><dd className="text-2xl font-bold tabular-nums">{numbers.open}</dd></div>
                        <div className={`rounded-xl border px-3.5 py-3 ${numbers.late ? 'border-late/30 bg-late-light text-late' : 'border-line bg-white'}`}><dt className="text-sm font-semibold">Late</dt><dd className="text-2xl font-bold tabular-nums">{numbers.late}</dd></div>
                    </dl>
                    <h3 className="mt-5 font-bold">A ticket that comes in now is due</h3>
                    <ul className="mt-2 space-y-1.5 text-sm">
                        {priorities.map((p) => (
                            <li key={p.name} className="flex justify-between gap-3"><span>{p.label}</span><b>{when(numbers.due[p.name])}</b></li>
                        ))}
                    </ul>
                </aside>
            </div>
        </>
    );
}

Rules.layout = (page) => <ManagerLayout>{page}</ManagerLayout>;
