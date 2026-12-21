import { useEffect, useState } from 'react';
import { Head, Link, useForm } from '@golara/bridge-react';
import ManagerLayout from '@/Components/ManagerLayout';

// What a saved reply may use: the data of desk.ReplyData.
const fields = [
    ['{{ customer.first_name }}', 'Ada'],
    ['{{ customer.name }}', 'Ada Lovelace'],
    ['{{ ticket.number }}', '1048'],
    ['{{ ticket.subject }}', 'Front wheel arrived bent'],
    ['{{ ticket.due }}', 'when it is due'],
    ['@if(ticket.late) … @endif', 'only when it is late'],
    ['{{ agent.first_name }}', 'the agent who sends it'],
    ['{{ shop }}', 'the shop'],
];

const field = (bad) => `mt-1.5 block w-full rounded-lg font-normal focus:ring-3 ${bad ? 'border-late focus:border-late focus:ring-late/20' : 'border-[#b9c8c1] focus:border-go focus:ring-go/20'}`;

function Err({ message }) {
    return message ? <p className="mt-1.5 text-sm font-semibold text-late">{message}</p> : null;
}

// xsrf is the token the CSRF middleware sets in a cookie, for fetch.
const xsrf = () => decodeURIComponent(document.cookie.split('; ').find((c) => c.startsWith('XSRF-TOKEN='))?.slice(11) ?? '');

// usePreview renders the body for the sample ticket on the server, a moment
// after the typing stops: the same engine and limits as on the tickets.
function usePreview(body) {
    const [preview, setPreview] = useState({});
    useEffect(() => {
        if (!body.trim()) return setPreview({});
        const ctrl = new AbortController();
        const timer = setTimeout(async () => {
            try {
                const res = await fetch('/manager/replies/preview', {
                    method: 'POST', signal: ctrl.signal,
                    headers: { 'Content-Type': 'application/json', Accept: 'application/json', 'X-XSRF-TOKEN': xsrf() },
                    body: JSON.stringify({ body }),
                });
                setPreview(await res.json());
            } catch (e) {
                if (e.name !== 'AbortError') setPreview({ error: 'The preview is not available.' });
            }
        }, 300);
        return () => { clearTimeout(timer); ctrl.abort(); };
    }, [body]);
    return preview;
}

function Editor({ reply, onCreated }) {
    const form = useForm({ name: reply?.name ?? '', body: reply?.body ?? '' });
    const preview = usePreview(form.data.body);

    function save(e) {
        e.preventDefault();
        if (reply) return form.put(`/manager/replies/${reply.id}`, { preserveScroll: true, onSuccess: () => form.setDefaults() });
        // A new reply: show it, the newest in the list, once it is saved.
        form.post('/manager/replies', { preserveScroll: true, onSuccess: (page) => onCreated(Math.max(...page.props.replies.map((r) => r.id))) });
    }

    return (
        <form onSubmit={save} className="rounded-xl border border-line p-4 md:p-6">
            <h2 className="text-lg font-bold">{reply ? reply.name : 'New saved reply'}</h2>
            <label className="mt-4 block font-semibold">
                Name
                <input value={form.data.name} onChange={(e) => form.setData('name', e.target.value)} placeholder="Photos, please" maxLength={60} className={field(form.errors.name)} />
                <Err message={form.errors.name} />
            </label>
            <label className="mt-4 block font-semibold">
                Reply
                <textarea value={form.data.body} onChange={(e) => form.setData('body', e.target.value)} rows={8} spellCheck
                    placeholder={'Hello {{ customer.first_name }},\n\n…'} className={`${field(form.errors.body)} font-mono text-sm leading-relaxed`} />
                <Err message={form.errors.body} />
            </label>

            <div className="mt-4 rounded-lg border border-line bg-mist p-4" aria-live="polite">
                <p className="text-sm font-semibold text-soft">Preview, for a sample ticket</p>
                {preview.error
                    ? <p className="mt-2 font-mono text-sm font-semibold text-late">{preview.error}</p>
                    : <p className="mt-2 whitespace-pre-line">{preview.text ?? <span className="text-soft">Write the reply to see it here.</span>}</p>}
            </div>

            <div className="mt-6 flex flex-wrap items-center gap-4">
                <button disabled={form.processing || !form.isDirty} className="inline-flex h-11 items-center rounded-lg bg-go px-5 font-semibold text-white hover:bg-pine disabled:opacity-50">Save the reply</button>
                {form.isDirty && <span className="text-sm text-soft">Not saved yet</span>}
                {reply && <Link href={`/manager/replies/${reply.id}`} method="delete" as="button" preserveScroll className="ms-auto text-sm font-semibold text-late underline underline-offset-4">Delete</Link>}
            </div>
        </form>
    );
}

// The props come from SavedRepliesController.Index: the shop's replies.
export default function Replies({ replies }) {
    const [chosen, setChosen] = useState(replies[0]?.id ?? null);
    const reply = replies.find((r) => r.id === chosen);

    return (
        <>
            <Head title="Saved replies" />
            <h1 className="text-2xl font-bold tracking-tight md:text-3xl">Saved replies</h1>
            <p className="mt-1 max-w-2xl text-soft">Replies the agents use on any ticket, with the customer's name and the ticket filled in.</p>

            <div className="mt-6 grid gap-6 xl:grid-cols-[260px_1fr_300px]">
                <nav aria-label="Saved replies">
                    <ul className="space-y-1">
                        {replies.map((r) => (
                            <li key={r.id}>
                                <button type="button" onClick={() => setChosen(r.id)} aria-current={r.id === chosen}
                                    className={`block w-full rounded-lg px-3 py-2.5 text-start ${r.id === chosen ? 'bg-mint font-bold text-pine' : 'hover:bg-mist'}`}>
                                    {r.name}
                                </button>
                            </li>
                        ))}
                    </ul>
                    <button type="button" onClick={() => setChosen(null)} className="mt-3 inline-flex h-11 w-full items-center justify-center rounded-lg border border-line px-4 font-semibold hover:border-go">New saved reply</button>
                </nav>

                <Editor key={chosen ?? 'new'} reply={reply} onCreated={setChosen} />

                <aside className="h-fit rounded-xl border border-line p-4 md:p-6">
                    <h2 className="font-bold">What you can use</h2>
                    <ul className="mt-3 space-y-2.5 text-sm">
                        {fields.map(([code, means]) => (
                            <li key={code}><code className="rounded bg-mist px-1.5 py-0.5 font-mono text-[13px]">{code}</code><span className="block text-soft">{means}</span></li>
                        ))}
                    </ul>
                </aside>
            </div>
        </>
    );
}

Replies.layout = (page) => <ManagerLayout>{page}</ManagerLayout>;
