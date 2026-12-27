import { getApiUrl } from '#lib/config.js';
import type { School } from '#lib/types/index.js';

/** School identity for the login page and everything that is printed. Empty until an admin fills it in. */
export const school = $state<School>({ name: '', address: '', city: '', headmaster: '', headmaster_nip: '', logo_url: '' });

export async function loadSchool() {
	try {
		const res = await fetch(getApiUrl('/api/v1/school'));
		if (res.ok) Object.assign(school, await res.json());
	} catch {
		// The app works without it; the connection badge already shows that the server is away.
	}
}
