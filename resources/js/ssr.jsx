// The server-side rendering bundle (episode 65): "npm run build" writes it
// to bootstrap/ssr, and the ssr service of golara dock runs it. It renders
// the first visit of a page, which the browser then hydrates.
import { renderToString } from 'react-dom/server';
import { createBridgeApp, resolvePageComponent } from '@golara/bridge-react';
import { createServer } from '@golara/bridge-react/server';

createServer((page) =>
    createBridgeApp({
        page,
        render: renderToString,
        title: (title) => (title ? `${title} - Porter` : 'Porter'),
        resolve: (name) => resolvePageComponent(`./Pages/${name}.jsx`, import.meta.glob('./Pages/**/*.jsx', { eager: true })),
        setup: ({ App, props }) => <App {...props} />,
    }),
);
