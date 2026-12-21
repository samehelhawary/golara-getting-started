import Alpine from 'alpinejs';
import Echo from 'laravel-echo';
import Pusher from 'pusher-js';

window.Alpine = Alpine;

// One import on the customer import page: asks where it is twice a
// second until it is done (resources/views/imports.go has the words).
window.importRow = (s, url) => ({
    s,
    init() {
        if (this.s.finished || this.s.stopped) return;
        const timer = setInterval(async () => {
            const r = await fetch(url, { headers: { Accept: 'application/json' } });
            if (!r.ok) return;
            this.s = await r.json();
            if (this.s.finished || this.s.stopped) clearInterval(timer);
        }, 500);
    },
    label() {
        const n = (x) => x.toLocaleString('en-US');
        const s = this.s;
        if (s.stopped) return `Stopped after ${n(s.saved)} of ${n(s.rows)} customers`;
        if (s.finished && s.failed > 0) return `Done, but ${s.failed} part(s) failed: ${n(s.saved)} of ${n(s.rows)} customers saved`;
        if (s.finished && s.skipped > 0) return `Done: ${n(s.saved)} customers saved, ${n(s.skipped)} rows left out`;
        if (s.finished) return `Done: ${n(s.saved)} customers saved`;
        return `${n(s.saved + s.skipped)} of ${n(s.rows)} customers`;
    },
});

// The desk's three numbers, kept up to date by the server: one
// server-sent event each time they change (episode 53). EventSource
// reconnects by itself after a lost connection.
//
// Each stream holds one of the six connections a browser opens to a site
// over HTTP/1.1, as long as it is open: with six tabs streaming, the next
// page of the help desk doesn't load at all. So only a tab you can see
// streams: a hidden one closes its stream, and opens a new one (with the
// numbers of that moment) when it is shown again.
window.liveNumbers = (n, url) => ({
    n,
    state: '',
    source: null,
    init() {
        this.toggle();
        document.addEventListener('visibilitychange', () => this.toggle());
    },
    toggle() {
        if (document.hidden) {
            this.source?.close();
            this.source = null;
            this.state = '';
            return;
        }
        if (this.source) return;
        this.source = new EventSource(url);
        this.source.addEventListener('numbers', (e) => {
            this.n = JSON.parse(e.data);
            this.state = 'live';
        });
        this.source.onerror = () => { this.state = 'reconnecting'; };
    },
});

// The connection to the WebSocket server (episode 54), made the first
// time a page needs it, so the customers' pages never open one.
let echo;
const live = () => {
    echo ??= new Echo({
        broadcaster: 'pusher',
        Pusher,
        key: import.meta.env.VITE_PUSHER_APP_KEY,
        wsHost: import.meta.env.VITE_PUSHER_HOST,
        wsPort: import.meta.env.VITE_PUSHER_PORT,
        wssPort: import.meta.env.VITE_PUSHER_PORT,
        forceTLS: false,
        enabledTransports: ['ws', 'wss'],
        cluster: '',
    });
    return echo;
};

// The ticket list: when a ticket comes in, anywhere, the page asks for its
// list again (with its own search and filters, and the agent's session).
// The list is sorted by deadline, so a new ticket is often on a later page:
// then it goes under "Just in", at the top. The event itself carries only
// the number; the rest comes with the agent's session.
window.liveList = (shop) => ({
    justIn: false,
    init() {
        // The shop's own channel (episode 69): desk.1, desk.2.
        live().channel(`desk.${shop}`).listen('.ticket.opened', (e) => this.arrived(e.ticket_id));
    },
    async arrived(id) {
        const url = new URL(location.href);
        url.searchParams.set('part', 'list');
        const list = await fetch(url);
        if (!list.ok) return;
        this.$refs.list.innerHTML = await list.text();
        let row = this.$refs.list.querySelector(`a.ticket[href$="/tickets/${id}"]`);
        if (!row) {
            const one = await fetch(`/tickets/${id}/row`);
            if (!one.ok) return;
            this.$refs.justIn.insertAdjacentHTML('afterbegin', await one.text());
            row = this.$refs.justIn.firstElementChild;
            this.justIn = true;
        }
        row?.classList.add('ticket-new');
    },
});

// One ticket's conversation, for its customer and the team: the ticket's
// private channel says a message was added, and the page fetches the
// messages after the last one it has, with its session (episode 55). It
// does the same each time the connection comes back, so nothing written
// while it was away is missed.
window.liveConversation = (ticket) => ({
    busy: Promise.resolve(),
    init() {
        live().private(`tickets.${ticket}`).listen('.reply.posted', () => this.catchUp());
        live().connector.pusher.connection.bind('connected', () => this.catchUp());
    },
    catchUp() {
        // One fetch at a time: an event and a reconnection can come
        // together.
        this.busy = this.busy.then(() => this.fetchNew()).catch(() => {});
        return this.busy;
    },
    async fetchNew() {
        const ids = [...this.$el.querySelectorAll('[data-reply]')].map((a) => +a.dataset.reply);
        const after = Math.max(0, ...ids);
        const r = await fetch(`/tickets/${ticket}?part=messages&after=${after}`);
        if (!r.ok) return;
        const html = (await r.text()).trim();
        if (html === '') return;
        this.$el.insertAdjacentHTML('beforeend', html);
        document.querySelector('[data-empty]')?.remove();
        this.$el.lastElementChild.scrollIntoView({ behavior: 'smooth', block: 'nearest' });
    },
});

// Who else has this ticket open: a presence channel for the team, and
// "is typing" sent from browser to browser as a client event, without the
// app (episode 56).
window.lookers = (ticket, me, myName) => ({
    others: [],
    typing: '',
    init() {
        const channel = live().join(`looking.${ticket}`)
            .here((members) => { this.others = members.filter((m) => m.id !== me); })
            .joining((m) => { if (m.id !== me && !this.others.some((o) => o.id === m.id)) this.others.push(m); })
            .leaving((m) => { this.others = this.others.filter((o) => o.id !== m.id); if (this.typing === m.name) this.typing = ''; })
            .listenForWhisper('typing', (e) => {
                this.typing = e.name;
                clearTimeout(this.quiet);
                this.quiet = setTimeout(() => { this.typing = ''; }, 3000);
            });
        // At most one "typing" a second, while this agent types an answer.
        let last = 0;
        document.querySelector('textarea[name=message]')?.addEventListener('input', () => {
            if (Date.now() - last < 1000) return;
            last = Date.now();
            channel.whisper('typing', { name: myName });
        });
    },
    names() {
        const n = this.others.map((m) => m.name.split(' ')[0]);
        return n.length <= 2 ? n.join(' and ') : `${n.slice(0, -1).join(', ')} and ${n.at(-1)}`;
    },
});

Alpine.start();

// A file field says which files are chosen: <input data-file-list> and
// <span data-file-names> in the same block (components/file-field).
document.addEventListener('change', (e) => {
    const input = e.target.closest('[data-file-list]');
    if (!input) return;
    const out = input.closest('div').querySelector('[data-file-names]');
    out.textContent = [...input.files].map((f) => f.name).join(', ') || out.dataset.empty;
});

// A suggested reply goes into the reply box, to read and change before
// sending (episode 68): <button data-suggest="...">.
document.addEventListener('click', (e) => {
    const button = e.target.closest('[data-suggest]');
    if (!button) return;
    const box = document.getElementById('reply-message');
    box.value = button.dataset.suggest;
    box.focus();
    box.dispatchEvent(new Event('input')); // the others see "typing"
});
