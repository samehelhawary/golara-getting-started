import { Link, usePage } from '@golara/bridge-react';

// The pages of the managers' area. Bridge keeps a layout mounted from page
// to page: only the page inside it changes.
const links = [
    { href: '/manager', label: 'Dashboard', icon: 'M4 13h6V4H4zm0 7h6v-5H4zm10 0h6v-9h-6zm0-16v5h6V4z' },
    { href: '/manager/agents', label: 'Agents', icon: 'M9 11a4 4 0 1 0 0-8 4 4 0 0 0 0 8m-7 9a7 7 0 0 1 14 0M16 3.5a4 4 0 0 1 0 7.5M22 20a7 7 0 0 0-4-6.3' },
    { href: '/manager/rules', label: 'Rules', icon: 'M12 22a10 10 0 1 0 0-20 10 10 0 0 0 0 20M12 6v6l4 2' },
    { href: '/manager/replies', label: 'Replies', icon: 'M4 5h16v11H8l-4 4zM8 9h8M8 12h5' },
];

function Icon({ d }) {
    return (
        <svg viewBox="0 0 24 24" className="size-5 shrink-0" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
            <path d={d} />
        </svg>
    );
}

// Avatar is the user's photo or, without one, their initials in their
// colours: the same face as on the Katana pages.
function Avatar({ user }) {
    const ring = 'inline-grid size-8 shrink-0 place-items-center rounded-full text-xs font-bold ring-2 ring-white/25';
    if (user.photo) return <img src={user.photo} alt="" className={`${ring} object-cover`} />;
    return <span className={ring} style={{ background: user.colours[0], color: user.colours[1] }}>{user.initials}</span>;
}

export default function ManagerLayout({ children }) {
    const { url, props } = usePage();
    const user = props.auth.user;
    const on = (href) => (href === '/manager' ? url === '/manager' : url.startsWith(href));

    return (
        <div className="md:grid md:min-h-screen md:grid-cols-[232px_1fr]">
            <aside className="hidden flex-col gap-1 bg-pine px-3.5 py-5 text-mint md:sticky md:top-0 md:flex md:h-screen">
                <div className="flex items-baseline gap-2 px-2.5 pb-5 text-white">
                    <span className="text-xl font-bold tracking-tight">Porter</span>
                    <span className="rounded bg-brass px-1.5 py-0.5 text-xs font-bold text-deep">Managers</span>
                </div>
                {links.map((l) => (
                    <Link key={l.href} href={l.href} className={`flex h-11 items-center gap-3 rounded-lg px-3 font-medium ${on(l.href) ? 'bg-white font-bold text-pine' : 'hover:bg-white/10'}`}>
                        <Icon d={l.icon} />
                        {l.label}
                    </Link>
                ))}
                {/* A Katana page: a plain link, a full page load. */}
                <a href="/tickets" className="flex h-11 items-center gap-3 rounded-lg px-3 font-medium hover:bg-white/10">
                    <Icon d="M15 18l-6-6 6-6" />
                    Back to tickets
                </a>
                {user && (
                    <div className="mt-auto flex items-center gap-2.5 border-t border-white/15 px-2.5 pt-4 text-sm font-bold text-white">
                        <Avatar user={user} />
                        {user.name}
                    </div>
                )}
            </aside>
            <main className="min-w-0 px-5 pt-5 pb-24 md:px-8 md:pt-6 md:pb-10">
                {/* The message a redirect flashed, such as "Saved." (episode 64). */}
                {props.status && <p role="status" className="mb-4 rounded-lg bg-mint px-4 py-3 font-semibold text-pine">{props.status}</p>}
                {children}
            </main>
            <nav className="fixed inset-x-0 bottom-0 flex h-16 items-center justify-around bg-pine text-xs font-semibold text-mint md:hidden">
                {links.map((l) => (
                    <Link key={l.href} href={l.href} className={`grid justify-items-center gap-1 rounded-lg px-3 py-1.5 ${on(l.href) ? 'bg-white text-pine' : ''}`}>
                        <Icon d={l.icon} />
                        {l.label}
                    </Link>
                ))}
                <a href="/tickets" className="grid justify-items-center gap-1 rounded-lg px-3 py-1.5">
                    <Icon d="M15 18l-6-6 6-6" />
                    Tickets
                </a>
            </nav>
        </div>
    );
}
