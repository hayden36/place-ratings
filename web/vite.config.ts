// import tailwindcss from '@tailwindcss/vite';
import {sveltekit} from '@sveltejs/kit/vite';
import {defineConfig} from 'vite';
import adapter from '@sveltejs/adapter-node';

export default defineConfig({
    server: {
        allowedHosts: ["dev-01.hc.internal"],
    },
    ssr: {noExternal: ['maplibre-gl']},
    plugins: [sveltekit({
        adapter: adapter()
    })]
});
