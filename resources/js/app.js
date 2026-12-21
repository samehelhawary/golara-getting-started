import Alpine from 'alpinejs';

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

Alpine.start();

// A file field says which files are chosen: <input data-file-list> and
// <span data-file-names> in the same block (components/file-field).
document.addEventListener('change', (e) => {
    const input = e.target.closest('[data-file-list]');
    if (!input) return;
    const out = input.closest('div').querySelector('[data-file-names]');
    out.textContent = [...input.files].map((f) => f.name).join(', ') || out.dataset.empty;
});
