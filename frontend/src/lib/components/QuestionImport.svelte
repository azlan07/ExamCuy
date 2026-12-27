<script lang="ts">
	import { Check, Download, X } from 'lucide-svelte';
	import { toast } from 'svelte-sonner';
	import { authStore } from '#lib';
	import { getApiUrl } from '#lib/config.js';
	import { parseCsv } from '#lib/csv.js';
	import { parsePasted } from '#lib/paste.js';
	import { answerKeyOptions, csvTemplate, questionsFromCsv } from '#lib/question-csv.js';
	import { apiError, questionTypes } from '#lib/utils.ts';
	import Modal from './Modal.svelte';
	import RichText from './RichText.svelte';
	import { Button, buttonVariants } from './shadcn/ui/button/index.js';

	let { open = $bindable(false), category, onimported }: { open?: boolean; category: { id: string; name: string } | null; onimported: () => unknown } = $props();

	type Row = ReturnType<typeof parsePasted>[number] & { saved?: boolean };

	const example = `1. Ibu kota Provinsi Jawa Barat adalah...
A. Bandung
B. Semarang
C. Surabaya
D. Serang
Kunci: A
Pembahasan: Bandung adalah ibu kota Jawa Barat.

2. Bilangan prima di bawah ini adalah...
A. 2
B. 4
C. 5
D. 9
Kunci: A, C

3. Tentukan benar atau salah.
Air mendidih pada 100 derajat Celcius (B)
Es lebih berat daripada air (S)

4. Lambang kimia air adalah...
Kunci: H2O

5. Jelaskan proses fotosintesis!
Bobot: 10`;

	let source = $state<'paste' | 'csv'>('paste');
	let pasted = $state('');
	let points = $state(1);
	let fileName = $state('');
	let rows = $state<Row[]>([]);
	let progress = $state<number | null>(null);

	let ready = $derived(rows.filter((r) => !r.error && !r.saved));
	let broken = $derived(rows.filter((r) => r.error).length);

	function read() {
		rows = parsePasted(pasted, points);
	}

	function change(next: typeof source) {
		source = next;
		rows = [];
		fileName = '';
		if (next === 'paste') read();
	}

	async function readFile(input: HTMLInputElement) {
		const file = input.files?.[0];
		input.value = '';
		if (!file) return;
		fileName = file.name;
		// Response instead of file.text(), which Chrome before 76 does not have.
		rows = questionsFromCsv(parseCsv(await new Response(file).text()));
		if (!rows.length) toast.error('File ini tidak berisi soal. Baris pertama harus nama kolom.');
	}

	function summary(row: Row) {
		if (row.type === 'multiple_choice' || row.type === 'multiple_response') return `${row.options!.length} pilihan, kunci ${row.options!.filter((o) => o.isCorrect).map((o) => o.label).join(', ') || 'belum ada'}`;
		if (row.type === 'true_false') return `kunci ${row.options!.map((o) => (o.isCorrect ? 'B' : 'S')).join(', ')}`;
		if (row.type === 'matching') return `${row.pairs!.length} pasangan`;
		return row.type === 'short_answer' ? `kunci ${row.answer_key}` : 'dinilai guru';
	}

	async function run() {
		const batch = ready;
		let saved = 0;
		progress = 0;
		for (const [i, row] of batch.entries()) {
			try {
				const { answer_key, error, saved: _, ...question } = $state.snapshot(row) as Row;
				const res = await authStore.authFetch(getApiUrl('/api/v1/questions'), {
					method: 'POST',
					headers: { 'Content-Type': 'application/json' },
					body: JSON.stringify({ ...question, category_id: category?.id, ...(row.type === 'short_answer' && { options: answerKeyOptions(answer_key ?? '') }) })
				});
				if (!res.ok) throw await apiError(res, 'Gagal menyimpan');
				row.saved = true;
				saved++;
			} catch (err: any) {
				row.error = err.message;
			}
			progress = Math.round(((i + 1) / batch.length) * 100);
		}
		progress = null;
		await onimported();
		const failed = rows.filter((r) => !r.saved).length;
		toast[saved ? 'success' : 'error'](`${saved} soal diimpor, ${failed} gagal.`);
		if (!failed) close();
	}

	function close() {
		open = false;
		rows = [];
		pasted = '';
		fileName = '';
	}
</script>

<Modal bind:open wide title="Impor soal" description={category ? `Soal masuk ke kategori ${category.name}.` : ''}>
	<div class="-mx-6 -mt-6 mb-6 flex gap-1 overflow-x-auto border-b border-border px-5" role="tablist" aria-label="Sumber soal">
		{#each [['paste', 'Tempel dari Word'], ['csv', 'File CSV']] as [id, label]}
			<button type="button" role="tab" aria-selected={source === id} onclick={() => change(id as typeof source)}
				class="border-b-2 px-3 py-3.5 text-sm font-semibold whitespace-nowrap transition-ui {source === id ? 'border-primary text-foreground' : 'border-transparent text-muted-foreground hover:text-foreground'}">{label}</button>
		{/each}
	</div>

	<div class="space-y-6">
		{#if source === 'paste'}
			<div>
				<div class="mb-1.5 flex flex-wrap items-end justify-between gap-3">
					<label for="paste-text" class="text-sm font-semibold">Teks soal</label>
					<label class="flex items-center gap-2 text-sm text-muted-foreground">Bobot tiap soal <input type="number" min="1" max="100" bind:value={points} oninput={read} class="field w-20 text-foreground" /></label>
				</div>
				<textarea id="paste-text" bind:value={pasted} oninput={read} rows="12" spellcheck="false" placeholder={example} class="field font-mono text-[13px] leading-relaxed"></textarea>
				<div class="mt-2 flex flex-wrap items-center justify-between gap-2 text-xs text-muted-foreground">
					<p class="max-w-prose">Salin semua soal di Word lalu tempel di sini. Nomor soal, huruf pilihan, dan baris "Kunci:" dikenali otomatis. Gambar tidak ikut tersalin, tambahkan setelah impor.</p>
					{#if !pasted}<Button variant="link" size="sm" onclick={() => { pasted = example; read(); }}>Isi dengan contoh</Button>{/if}
				</div>
			</div>
		{:else}
			<div class="flex flex-wrap items-center justify-between gap-3 rounded-2xl border-2 border-dashed border-input px-5 py-4">
				<p class="min-w-0 truncate text-sm font-semibold">{fileName || 'Belum ada file dipilih'}</p>
				<div class="flex flex-wrap gap-2">
					<Button variant="ghost" href={'data:text/csv;charset=utf-8,' + encodeURIComponent(csvTemplate)} download="template_soal.csv"><Download /> Unduh template</Button>
					<label class={buttonVariants({ variant: 'outline' }) + ' cursor-pointer'}>
						Pilih file
						<input type="file" accept=".csv,text/csv" class="sr-only" onchange={(e) => readFile(e.currentTarget)} />
					</label>
				</div>
			</div>
		{/if}

		{#if rows.length > 0}
			<div>
				<h3 class="text-sm font-semibold">Pratinjau {rows.length} soal{#if broken}<span class="ml-2 text-destructive">{broken} perlu diperbaiki</span>{/if}</h3>
				<ol class="mt-2 divide-y divide-border rounded-2xl border border-border">
					{#each rows as row, i}
						<li class="flex items-start gap-4 px-4 py-3 text-sm">
							<span class="w-6 shrink-0 pt-px font-semibold tabular-nums {row.saved ? 'text-emerald-600' : row.error ? 'text-destructive' : 'text-muted-foreground'}">
								{#if row.saved}<Check class="h-4 w-4" aria-label="Berhasil" />{:else if row.error}<X class="h-4 w-4" aria-label="Gagal" />{:else}{i + 1}{/if}
							</span>
							<div class="min-w-0">
								<RichText compact html={row.content} class="line-clamp-2" />
								<p class="mt-0.5 text-xs text-muted-foreground">{questionTypes[row.type]}, {row.points} poin, {summary(row)}</p>
								{#if row.error}<p class="mt-0.5 text-xs font-semibold text-destructive">{row.error}</p>{/if}
							</div>
						</li>
					{/each}
				</ol>
			</div>
		{:else if source === 'csv'}
			<div class="text-sm">
				<h3 class="font-semibold">Kolom untuk tiap jenis soal</h3>
				<p class="mt-1 text-muted-foreground">Semua jenis memakai <code>type</code>, <code>content</code>, <code>points</code>, dan <code>explanation</code>, ditambah:</p>
				<dl class="mt-3 divide-y divide-border rounded-2xl border border-border">
					{#each [['multiple_choice', 'option_a sampai option_e, dan correct_option berisi satu huruf, misalnya B'], ['multiple_response', 'option_a sampai option_e, dan correct_option berisi beberapa huruf, misalnya A,C'], ['true_false', 'pernyataan di option_a sampai option_e, dan correct_option berisi B atau S berurutan, misalnya B,S,B'], ['short_answer', 'answer_key berisi kunci jawaban, beberapa jawaban dipisah tanda |'], ['matching', 'pairs berisi Kiri 1|Kanan 1;Kiri 2|Kanan 2'], ['essay', 'tidak ada kolom tambahan']] as [type, columns]}
						<div class="grid gap-x-6 px-4 py-3 sm:grid-cols-[13rem_minmax(0,1fr)]">
							<dt class="font-semibold">{questionTypes[type]} <code class="block text-xs font-normal text-muted-foreground">{type}</code></dt>
							<dd class="text-muted-foreground">{columns}</dd>
						</div>
					{/each}
				</dl>
			</div>
		{/if}
	</div>

	{#snippet footer()}
		<Button variant="outline" disabled={progress !== null} onclick={close}>Batal</Button>
		<Button disabled={progress !== null || !ready.length} onclick={run}>{progress !== null ? `Mengimpor ${progress}%` : `Impor ${ready.length || ''} soal`}</Button>
	{/snippet}
</Modal>
