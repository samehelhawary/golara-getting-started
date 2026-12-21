import { useEffect, useRef, useState } from 'react';

// DayChart is one count per day as columns, with a tooltip on hover and
// keyboard focus, and the same numbers as a table under it.
// It is drawn at its real width, so the text keeps its size on a phone.
const H = 220, top = 12, bottom = 28, left = 34, right = 16;

function niceMax(n) {
    const step = n <= 10 ? 2 : n <= 25 ? 5 : n <= 60 ? 10 : 20;
    return { max: Math.max(step, Math.ceil(n / step) * step), step };
}

const day = (date, opts) => new Date(`${date}T12:00:00Z`).toLocaleDateString('en-GB', { timeZone: 'UTC', ...opts });

export default function DayChart({ days, label }) {
    const [hover, setHover] = useState(null);
    const box = useRef(null);
    const [W, setW] = useState(0); // 0 until measured
    useEffect(() => {
        const ro = new ResizeObserver(([e]) => setW(Math.round(e.contentRect.width)));
        ro.observe(box.current);
        return () => ro.disconnect();
    }, []);
    const { max, step } = niceMax(Math.max(...days.map((d) => d.new)));
    const plotW = W - left - right, plotH = H - top - bottom;
    const slot = plotW / days.length;
    const bar = Math.max(2, Math.min(18, slot - 4));
    const y = (v) => top + plotH - (v / max) * plotH;
    const ticks = [];
    for (let v = 0; v <= max; v += step) ticks.push(v);

    return (
        <figure>
            <div className="relative" ref={box}>
                <svg width={W} height={H} className="block" role="img" aria-label={label}>
                    {W > 0 && <>
                    {ticks.map((v) => (
                        <g key={v}>
                            <line x1={left} x2={W - right} y1={y(v)} y2={y(v)} stroke="#d7e1dc" strokeWidth={v === 0 ? 1.5 : 1} />
                            <text x={left - 8} y={y(v)} dy="0.32em" textAnchor="end" className="fill-soft text-[11px] tabular-nums">{v}</text>
                        </g>
                    ))}
                    {days.map((d, i) => {
                        const x = left + i * slot + (slot - bar) / 2;
                        const h = Math.max(0, y(0) - y(d.new));
                        const r = Math.min(4, h);
                        const monday = new Date(`${d.date}T12:00:00Z`).getUTCDay() === 1;
                        return (
                            <g key={d.date} tabIndex={0} onPointerEnter={() => setHover(i)} onPointerLeave={() => setHover(null)} onFocus={() => setHover(i)} onBlur={() => setHover(null)} className="outline-none" aria-label={`${day(d.date, { weekday: 'long', day: 'numeric', month: 'long' })}: ${d.new} new`}>
                                <rect x={left + i * slot} y={top} width={slot} height={plotH} fill="transparent" />
                                {h > 0 && <path d={`M${x},${y(0)} V${y(0) - h + r} q0,-${r} ${r},-${r} H${x + bar - r} q${r},0 ${r},${r} V${y(0)} Z`} className={hover === i ? 'fill-pine' : 'fill-go'} />}
                                {monday && <text x={x + bar / 2} y={H - 8} textAnchor="middle" className="fill-soft text-[11px]">{day(d.date, { day: 'numeric', month: 'short' })}</text>}
                            </g>
                        );
                    })}
                    </>}
                </svg>
                {hover !== null && (
                    <div className="pointer-events-none absolute top-0 rounded-lg border border-line bg-white px-3 py-2 text-sm shadow-lg" style={{ left: Math.min(Math.max(0, left + (hover + 0.5) * slot - 70), W - 140) }}>
                        <b className="text-lg tabular-nums">{days[hover].new}</b> new
                        <div className="text-soft">{day(days[hover].date, { weekday: 'short', day: 'numeric', month: 'short' })}{hover === days.length - 1 ? ', so far' : ''}</div>
                    </div>
                )}
            </div>
            <details className="mt-2 text-sm">
                <summary className="cursor-pointer font-semibold text-go">As a table</summary>
                <table className="mt-2 w-full max-w-sm">
                    <thead><tr className="border-b-2 border-pine text-left"><th className="py-1.5">Day</th><th className="py-1.5 text-right">New tickets</th></tr></thead>
                    <tbody>
                        {days.map((d) => (
                            <tr key={d.date} className="border-b border-line"><td className="py-1.5">{day(d.date, { weekday: 'short', day: 'numeric', month: 'short' })}</td><td className="py-1.5 text-right tabular-nums">{d.new}</td></tr>
                        ))}
                    </tbody>
                </table>
            </details>
        </figure>
    );
}
