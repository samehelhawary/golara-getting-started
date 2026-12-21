import { fileURLToPath } from 'node:url';
import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';
import tailwindcss from '@tailwindcss/vite';
import manifestSRI from 'vite-plugin-manifest-sri';
import golara from './vite.golara.js';

export default defineConfig({
    plugins: [
        // The Katana pages, and the managers' React pages (episode 63): each
        // loads only its own CSS and JavaScript.
        // ssr: the bundle the SSR server runs (episode 65).
        golara({ input: ['resources/css/app.css', 'resources/js/app.js', 'resources/css/manager.css', 'resources/js/manager.jsx'], ssr: 'resources/js/ssr.jsx' }),
        react(),
        tailwindcss(),
        // Writes a hash of each file into the manifest, so the browser
        // refuses a file that was changed on its way.
        manifestSRI(),
    ],
    // The SSR bundle holds React and the Bridge client itself, so the
    // production image needs only node to run it, no node_modules
    // (episode 77).
    ssr: { noExternal: true },
    resolve: {
        // import ManagerLayout from '@/Components/ManagerLayout'
        alias: { '@': fileURLToPath(new URL('./resources/js', import.meta.url)) },
    },
});
