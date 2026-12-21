// The React pages: the managers' (episode 63) and the status page
// (episode 65). Golara Bridge reads the first page from the root view,
// resources/views/app.katana.html, and from then on fetches each page as
// JSON when a Link is clicked.
import { createRoot, hydrateRoot } from 'react-dom/client';
import { createBridgeApp, resolvePageComponent } from '@golara/bridge-react';

createBridgeApp({
    resolve: (name) => resolvePageComponent(`./Pages/${name}.jsx`, import.meta.glob('./Pages/**/*.jsx')),
    title: (title) => (title ? `${title} - Porter` : 'Porter'),
    // The SSR server rendered the page when the element isn't empty: React
    // takes over its HTML instead of drawing it again.
    setup: ({ el, App, props }) => (el.hasChildNodes() ? hydrateRoot(el, <App {...props} />) : createRoot(el).render(<App {...props} />)),
    progress: { color: '#f0c35a' },
});
