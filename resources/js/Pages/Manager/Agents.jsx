import { Head, router } from '@golara/bridge-react';
import ManagerLayout from '@/Components/ManagerLayout';

// The props come from DashboardController.Agents: desk.AgentRows.
export default function Agents({ agents }) {
    const most = Math.max(1, ...agents.map((a) => a.open));
    // Suggested replies (episode 68): the feature flag of each agent.
    const using = agents.filter((a) => a.suggestions).length;
    const turn = (a) => router.put(`/manager/agents/${a.id}/suggestions`, { on: !a.suggestions }, { preserveScroll: true });
    const everyone = () => router.post('/manager/agents/suggestions', {}, { preserveScroll: true });

    return (
        <>
            <Head title="Agents" />
            <h1 className="text-2xl font-bold tracking-tight md:text-3xl">Agents</h1>
            <p className="mt-1 text-soft">Who has how much, the busiest first.</p>

            <section className="mt-6 flex flex-wrap items-center justify-between gap-3 rounded-xl border border-line px-4 py-3">
                <div>
                    <p className="font-semibold">Suggested replies <span className="ms-1 rounded-md bg-mist px-2 py-0.5 text-sm">New</span></p>
                    <p className="text-sm text-soft">{using === agents.length ? 'On for the whole desk.' : `On for ${using} of ${agents.length}. Agents who have it see three replies above the reply box.`}</p>
                </div>
                {using < agents.length && <button type="button" onClick={everyone} className="inline-flex h-11 items-center rounded-lg bg-go px-5 font-semibold text-white hover:bg-pine">Turn on for the whole desk</button>}
            </section>

            <table className="mt-6 w-full border-collapse">
                <thead>
                    <tr className="border-b-2 border-pine text-left text-sm">
                        <th className="py-2 pe-3">Agent</th>
                        <th className="py-2 pe-3">Open</th>
                        <th className="py-2 pe-3 text-right">Late</th>
                        <th className="py-2 pe-3 text-right">Solved in 7 days</th>
                        <th className="py-2 text-right"><span className="sr-only sm:not-sr-only">Suggestions</span></th>
                    </tr>
                </thead>
                <tbody>
                    {agents.map((a) => (
                        <tr key={a.id} className="border-b border-line">
                            <td className="py-3 pe-3"><b>{a.name}</b><div className="text-sm text-soft">{a.role}</div></td>
                            <td className="w-2/5 py-3 pe-3">
                                <div className="flex items-center gap-3">
                                    <b className="w-8 tabular-nums">{a.open}</b>
                                    <div className="hidden h-2.5 flex-1 rounded-full bg-mist sm:block"><div className="h-full rounded-full bg-go" style={{ width: `${(a.open / most) * 100}%` }} /></div>
                                </div>
                            </td>
                            <td className={`py-3 pe-3 text-right tabular-nums ${a.late ? 'font-bold text-late' : 'text-soft'}`}>{a.late}</td>
                            <td className="py-3 pe-3 text-right tabular-nums">{a.solved_week}</td>
                            <td className="py-3 text-right">
                                <button type="button" role="switch" aria-checked={a.suggestions} aria-label={`Suggested replies for ${a.name}`} onClick={() => turn(a)}
                                    className={`relative inline-flex h-6 w-11 shrink-0 rounded-full transition-colors ${a.suggestions ? 'bg-go' : 'bg-[#c4d0ca]'}`}>
                                    <span className={`absolute top-0.5 size-5 rounded-full bg-white shadow transition-transform ${a.suggestions ? 'translate-x-5.5' : 'translate-x-0.5'}`} />
                                </button>
                            </td>
                        </tr>
                    ))}
                </tbody>
            </table>
        </>
    );
}

Agents.layout = (page) => <ManagerLayout>{page}</ManagerLayout>;
