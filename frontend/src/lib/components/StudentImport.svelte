<script lang="ts">
	import { authStore } from '#lib';
	import { getApiUrl } from '#lib/config.js';
	import { apiError, parseCsv } from '#lib/utils.ts';

	let { onDone }: { onDone: () => void } = $props();
	let busy = $state('');
	let summary = $state('');
	let failed = $state<{ row: number; email: string; reason: string }[]>([]);

	const template = 'data:text/csv;charset=utf-8,' + encodeURIComponent('nama,email,password\nBudi Santoso,budi@sekolah.sch.id,ganti-password-1\n');

	async function upload(event: Event) {
		const input = event.target as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;
		summary = '';
		failed = [];
		let created = 0;
		try {
			const [header, ...rows] = parseCsv(await new Response(file).text());
			const column = (...names: string[]) => header.findIndex((h) => names.includes(h.toLowerCase()));
			const [name, email, password] = [column('nama', 'name'), column('email'), column('password', 'kata sandi')];
			if (name < 0 || email < 0 || password < 0 || !rows.length) throw new Error('Kolom wajib: nama, email, password (lihat template)');
			// Small batches: password hashing is slow on a small server.
			for (let start = 0; start < rows.length; start += 50) {
				busy = `Mengimpor ${start} dari ${rows.length}...`;
				const users = rows.slice(start, start + 50).map((r) => ({ name: r[name] ?? '', email: r[email] ?? '', password: r[password] ?? '' }));
				const res = await authStore.authFetch(getApiUrl('/api/v1/users/import'), {
					method: 'POST',
					headers: { 'Content-Type': 'application/json' },
					body: JSON.stringify({ users })
				});
				if (!res.ok) throw await apiError(res, 'Impor gagal');
				const data = await res.json();
				created += data.created;
				// +1 for the header line, so the number matches the spreadsheet.
				failed = [...failed, ...data.failed.map((f: { row: number; email: string; reason: string }) => ({ ...f, row: f.row + start + 1 }))];
			}
			summary = `${created} siswa dibuat, ${failed.length} baris ditolak.`;
		} catch (e: any) {
			summary = `${e.message}. ${created} siswa sudah dibuat.`;
		} finally {
			busy = '';
			input.value = '';
			onDone();
		}
	}
</script>

<div class="bg-card border border-border rounded-2xl p-4 space-y-2 text-sm">
	<div class="flex flex-wrap items-center gap-3">
		<label class="font-bold" for="student-csv">Impor siswa dari CSV</label>
		<input id="student-csv" type="file" accept=".csv,text/csv" disabled={!!busy} onchange={upload} class="text-xs max-w-full" />
		<a href={template} download="template_siswa.csv" class="text-xs font-bold text-primary underline">Unduh template</a>
	</div>
	<p role="status" class="text-xs text-muted-foreground">{busy || summary}</p>
	{#if failed.length}
		<ul class="text-xs text-destructive max-h-40 overflow-y-auto">
			{#each failed as f}
				<li>Baris {f.row} ({f.email || 'tanpa email'}): {f.reason}</li>
			{/each}
		</ul>
	{/if}
</div>
