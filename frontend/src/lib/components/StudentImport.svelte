<script lang="ts">
	import { Download } from 'lucide-svelte';
	import { Button, buttonVariants } from '#lib/components/shadcn/ui/button/index.js';
	import { authStore } from '#lib';
	import { getApiUrl } from '#lib/config.js';
	import { parseCsv } from '#lib/csv.js';
	import { apiError } from '#lib/utils.ts';

	let { onDone }: { onDone: () => void } = $props();
	let busy = $state('');
	let summary = $state('');
	let failed = $state<{ row: number; email: string; reason: string }[]>([]);

	const template = 'data:text/csv;charset=utf-8,' + encodeURIComponent('nama,nis,kelas,password\nBudi Santoso,20260001,7A,\nSiti Rahma,20260002,7A,\n');

	// Rows without a password get one nobody knows; the printed login cards replace it.
	const randomPassword = () => Array.from(crypto.getRandomValues(new Uint8Array(12)), (b) => b.toString(16).padStart(2, '0')).join('');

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
			const [name, email, className, password] = [column('nama', 'name'), column('nis', 'nisn', 'email', 'username'), column('kelas', 'class', 'rombel'), column('password', 'kata sandi')];
			if (name < 0 || email < 0 || !rows.length) throw new Error('Kolom wajib: nama dan nis atau email (lihat template)');
			// Small batches: password hashing is slow on a small server.
			for (let start = 0; start < rows.length; start += 50) {
				busy = `Mengimpor ${start} dari ${rows.length}...`;
				const users = rows.slice(start, start + 50).map((r) => ({ name: r[name] ?? '', email: r[email] ?? '', class_name: r[className] ?? '', password: r[password] || randomPassword() }));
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

<section class="rounded-3xl border border-border bg-card px-6 py-4 shadow-sm" aria-label="Impor siswa">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div>
			<h2 class="font-semibold">Impor siswa dari CSV</h2>
			<p role="status" class="text-sm text-muted-foreground">{busy || summary || 'Satu baris per siswa: nama, NIS atau email, dan kelas. Kata sandi boleh kosong, lalu buat kartu loginnya di bawah.'}</p>
		</div>
		<div class="flex flex-wrap gap-2">
			<Button variant="ghost" href={template} download="template_siswa.csv"><Download /> Unduh template</Button>
			<label class={buttonVariants({ variant: 'outline' }) + (busy ? ' pointer-events-none opacity-50' : ' cursor-pointer')}>
				Pilih file
				<input id="student-csv" type="file" accept=".csv,text/csv" disabled={!!busy} onchange={upload} class="sr-only" />
			</label>
		</div>
	</div>
	{#if failed.length}
		<ul class="mt-3 max-h-40 overflow-y-auto border-t border-border pt-3 text-sm text-destructive">
			{#each failed as f}
				<li>Baris {f.row} ({f.email || 'tanpa NIS'}): {f.reason}</li>
			{/each}
		</ul>
	{/if}
</section>
