import Alpine from 'alpinejs';

window.Alpine = Alpine;

Alpine.start();

// A file field says which files are chosen: <input data-file-list> and
// <span data-file-names> in the same block (components/file-field).
document.addEventListener('change', (e) => {
    const input = e.target.closest('[data-file-list]');
    if (!input) return;
    const out = input.closest('div').querySelector('[data-file-names]');
    out.textContent = [...input.files].map((f) => f.name).join(', ') || out.dataset.empty;
});
