import adapter from '@sveltejs/adapter-static';
import { vitePreprocess } from '@sveltejs/vite-plugin-svelte';
import tailwindcss from '@tailwindcss/vite';
import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig } from 'vite';

export default defineConfig({
	plugins: [
		tailwindcss(),
		sveltekit({
			// Consult https://svelte.dev/docs/kit/integrations
			// for more information about preprocessors
			preprocess: vitePreprocess(),

			compilerOptions: {
				// Force runes mode for the project, except for libraries. Can be removed in svelte 6.
				runes: ({ filename }) => filename.split(/[/\\]/).includes('node_modules') ? undefined : true
			},
			adapter: adapter({ fallback: 'index.html' })
		})
	],
	// In development the API runs on its own port, but questions hold same-origin media paths.
	server: { proxy: { '/api/media': process.env.VITE_API_BASE_URL || 'http://localhost:8080' } },
	// Old school computers: see scripts/legacy-css.js for the CSS half of this.
	build: { target: ['chrome80', 'firefox78', 'safari13'], cssTarget: ['chrome88', 'firefox78', 'safari14'] }
});
