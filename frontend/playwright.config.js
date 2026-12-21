import { defineConfig } from '@playwright/test';

// Needs: an empty PostgreSQL database in E2E_DATABASE_URL, `pnpm build`, and the server built to ../backend/bin/server.
const port = 18080;

export default defineConfig({
	testDir: 'e2e',
	workers: 1,
	timeout: 120000,
	use: {
		baseURL: `http://127.0.0.1:${port}`,
		launchOptions: process.env.CHROMIUM_PATH ? { executablePath: process.env.CHROMIUM_PATH } : {},
		screenshot: 'only-on-failure'
	},
	webServer: {
		command: '../backend/bin/server',
		url: `http://127.0.0.1:${port}/api/health`,
		reuseExistingServer: false,
		env: {
			PORT: String(port),
			DATABASE_URL: process.env.E2E_DATABASE_URL ?? '',
			JWT_SECRET: 'e2e-only-secret-0123456789abcdef0123456789',
			STATIC_DIR: '../frontend/build',
			MIGRATIONS_DIR: '../backend/sql/migrations',
			ADMIN_EMAIL: 'admin@e2e.test',
			ADMIN_PASSWORD: 'adminpass123'
		}
	}
});
