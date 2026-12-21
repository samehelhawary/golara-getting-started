// The managers' React pages (episode 63). Golara Bridge reads the first
// page from the root view, resources/views/app.katana.html, and from then
// on fetches each page as JSON when a Link is clicked.
import { createRoot } from 'react-dom/client';
import { createBridgeApp, resolvePageComponent } from '@golara/bridge-react';

createBridgeApp({
    resolve: (name) => resolvePageComponent(`./Pages/${name}.jsx`, import.meta.glob('./Pages/**/*.jsx')),
    title: (title) => (title ? `${title} - Porter` : 'Porter'),
    setup: ({ el, App, props }) => createRoot(el).render(<App {...props} />),
    progress: { color: '#f0c35a' },
});
