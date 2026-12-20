import { defineConfig } from 'vite';
import tailwindcss from '@tailwindcss/vite';
import manifestSRI from 'vite-plugin-manifest-sri';
import golara from './vite.golara.js';

export default defineConfig({
    plugins: [
        golara({ input: ['resources/css/app.css', 'resources/js/app.js'] }),
        tailwindcss(),
        // Writes a hash of each file into the manifest, so the browser
        // refuses a file that was changed on its way.
        manifestSRI(),
    ],
});
