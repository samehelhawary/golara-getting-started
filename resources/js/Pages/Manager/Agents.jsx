import { Head } from '@golara/bridge-react';
import ManagerLayout from '@/Components/ManagerLayout';

// The props come from DashboardController.Agents: desk.AgentRows.
export default function Agents({ agents }) {
    const most = Math.max(1, ...agents.map((a) => a.open));

    return (
        <>
            <Head title="Agents" />
            <h1 className="text-2xl font-bold tracking-tight md:text-3xl">Agents</h1>
            <p className="mt-1 text-soft">Who has how much, the busiest first.</p>

            <table className="mt-6 w-full border-collapse">
                <thead>
                    <tr className="border-b-2 border-pine text-left text-sm">
                        <th className="py-2 pe-3">Agent</th>
                        <th className="py-2 pe-3">Open</th>
                        <th className="py-2 pe-3 text-right">Late</th>
                        <th className="py-2 text-right">Solved in 7 days</th>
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
                            <td className="py-3 text-right tabular-nums">{a.solved_week}</td>
                        </tr>
                    ))}
                </tbody>
            </table>
        </>
    );
}

Agents.layout = (page) => <ManagerLayout>{page}</ManagerLayout>;
