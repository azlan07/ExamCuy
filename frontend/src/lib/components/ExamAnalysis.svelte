<script lang="ts">
	import { ChevronDown, Download } from 'lucide-svelte';
	import { toast } from 'svelte-sonner';
	import { authStore, exportToExcel } from '#lib';
	import { getApiUrl } from '#lib/config.js';
	import { plainText } from '#lib/richtext.js';
	import { difficultyLabel, discriminationLabel, itemAdvice, summarize } from '#lib/stats.js';
	import { apiError, questionTypes } from '#lib/utils.ts';
	import RichText from './RichText.svelte';
	import { Button } from './shadcn/ui/button/index.js';
	import { Skeleton } from './shadcn/ui/skeleton/index.ts';

	let { examId, title, passing, submissions }: { examId: string; title: string; passing: number; submissions: any[] } = $props();

	type Item = {
		question_id: string; number: number; type: string; content: string; graded: number; blank: number;
		difficulty: number | null; discrimination: number | null;
		options: { id: string; label: string; text: string; is_correct: boolean; picked: number; upper: number; lower: number }[];
	};
	let report = $state<{ students: number; reliability: number | null; items: Item[] } | null>(null);
	let error = $state('');

	// Cheated and half-graded attempts would distort the class average.
	let counted = $derived(submissions.filter((s) => s.percentage != null && !s.cheated && !s.ungraded_essays && ['submitted', 'graded'].includes(s.status)));
	let score = $derived(summarize(counted.map((s) => s.percentage), passing));
	let tallest = $derived(Math.max(1, ...score.bins));
	let classes = $derived(
		[...new Set(counted.map((s) => s.class_name || ''))].sort((a, b) => a.localeCompare(b, 'id', { numeric: true }))
			.map((name) => ({ name: name || 'Tanpa kelas', ...summarize(counted.filter((s) => (s.class_name || '') === name).map((s) => s.percentage), passing) }))
	);

	$effect(() => {
		load(examId);
	});

	async function load(id: string) {
		error = '';
		try {
			const res = await authStore.authFetch(getApiUrl(`/api/v1/exams/${id}/analysis`));
			if (!res.ok) throw await apiError(res, 'Analisis gagal dimuat');
			report = await res.json();
		} catch (err: any) {
			error = err.message;
		}
	}

	const tones: Record<string, string> = { good: 'text-emerald-600', half: 'text-amber-600', bad: 'text-destructive', none: 'text-muted-foreground' };
	const number = (n: number, digits = 1) => n.toLocaleString('id-ID', { maximumFractionDigits: digits });
	const percent = (p: number) => `${Math.round(p * 100)}%`;
	const reliability = (a: number) => (a >= 0.7 ? { label: 'Baik', tone: 'good' } : a >= 0.6 ? { label: 'Cukup', tone: 'half' } : { label: 'Rendah', tone: 'bad' });

	async function exportItems() {
		if (!report) return;
		await exportToExcel(
			report.items.map((it) => ({
				no: it.number,
				soal: plainText(it.content),
				jenis: questionTypes[it.type],
				p: it.difficulty,
				pl: difficultyLabel(it.difficulty).label,
				d: it.discrimination,
				dl: discriminationLabel(it.discrimination).label,
				kosong: it.blank,
				saran: itemAdvice(it),
				pilihan: it.options.map((o) => `${o.label}${o.is_correct ? ' (kunci)' : ''}: ${o.picked}`).join(', ')
			})),
			[
				{ header: 'No', key: 'no', width: 6 }, { header: 'Soal', key: 'soal', width: 60 }, { header: 'Jenis', key: 'jenis', width: 22 },
				{ header: 'Tingkat kesukaran', key: 'p', width: 18 }, { header: 'Kategori kesukaran', key: 'pl', width: 18 },
				{ header: 'Daya pembeda', key: 'd', width: 14 }, { header: 'Kategori pembeda', key: 'dl', width: 18 },
				{ header: 'Tidak dijawab', key: 'kosong', width: 14 }, { header: 'Saran', key: 'saran', width: 56 }, { header: 'Dipilih siswa', key: 'pilihan', width: 40 }
			],
			`analisis_soal_${title.replace(/\s+/g, '_')}.xlsx`
		);
		toast.success('Analisis soal diunduh.');
	}
</script>

{#if counted.length === 0}
	<section class="rounded-3xl border border-dashed border-input p-6">
		<h2 class="font-semibold">Belum ada nilai untuk dianalisis</h2>
		<p class="mt-1 text-sm text-muted-foreground">Statistik muncul setelah siswa mengumpulkan ujian dan semua esainya dinilai. Peserta bertanda curang tidak dihitung.</p>
	</section>
{:else}
	<section class="grid gap-x-10 gap-y-8 rounded-3xl border border-border bg-card p-6 shadow-sm sm:p-8 lg:grid-cols-[14rem_minmax(0,1fr)]" aria-label="Statistik nilai">
		<div>
			<p class="text-sm text-muted-foreground">Rata-rata</p>
			<p class="mt-1 text-5xl font-bold tracking-tight">{number(score.average)}</p>
			<dl class="mt-5 grid grid-cols-2 gap-x-4 gap-y-3 text-sm lg:grid-cols-1">
				{#each [['Lulus KKM', `${score.passed} dari ${score.count} (${percent(score.passed / score.count)})`], ['Tertinggi', number(score.highest)], ['Nilai tengah', number(score.median)], ['Terendah', number(score.lowest)]] as [label, value]}
					<div class="lg:flex lg:justify-between"><dt class="text-muted-foreground">{label}</dt><dd class="font-semibold tabular-nums">{value}</dd></div>
				{/each}
			</dl>
		</div>

		<figure>
			<figcaption class="text-sm font-semibold">Sebaran nilai <span class="font-normal text-muted-foreground">jumlah siswa per rentang nilai</span></figcaption>
			<div class="relative mt-10">
				<!-- The pass mark sits on the same 0 to 100 scale as the bars. -->
				<div class="pointer-events-none absolute -top-6 bottom-0 z-10 border-l border-dashed border-foreground/60" style="left: {passing}%" aria-hidden="true">
					<span class="absolute -top-1 text-xs font-semibold whitespace-nowrap {passing > 80 ? 'right-1.5' : 'left-1.5'}">KKM {passing}</span>
				</div>
				<ol class="grid h-44 grid-cols-10 border-b border-input">
					{#each score.bins as count, i}
						{@const range = `${i * 10} sampai ${i === 9 ? 100 : i * 10 + 9}`}
						<li class="group flex flex-col justify-end px-px sm:px-1" title="{count} siswa bernilai {range}">
							<span class="sr-only">Nilai {range}: {count} siswa</span>
							{#if count}
								<span class="mb-1 text-center text-xs font-semibold tabular-nums" aria-hidden="true">{count}</span>
								<span class="rounded-t bg-primary transition-ui group-hover:opacity-80" style="height: {(count / tallest) * 78}%" aria-hidden="true"></span>
							{/if}
						</li>
					{/each}
				</ol>
			</div>
			<div class="mt-1.5 flex justify-between text-xs text-muted-foreground tabular-nums" aria-hidden="true">{#each [0, 20, 40, 60, 80, 100] as tick}<span class="w-0"><span class="block w-max {tick === 100 ? '-translate-x-full' : tick ? '-translate-x-1/2' : ''}">{tick}</span></span>{/each}</div>
		</figure>

		{#if classes.length > 1}
			<div class="overflow-x-auto lg:col-span-2">
				<table class="w-full text-left text-sm">
					<thead class="border-b border-border text-xs text-muted-foreground"><tr><th class="py-2 pr-4 font-semibold">Kelas</th><th class="px-4 py-2 text-right font-semibold">Siswa</th><th class="px-4 py-2 text-right font-semibold">Rata-rata</th><th class="py-2 pl-4 text-right font-semibold">Lulus KKM</th></tr></thead>
					<tbody class="divide-y divide-border tabular-nums">
						{#each classes as c}<tr><td class="py-2.5 pr-4 font-semibold">{c.name}</td><td class="px-4 py-2.5 text-right">{c.count}</td><td class="px-4 py-2.5 text-right font-semibold">{number(c.average)}</td><td class="py-2.5 pl-4 text-right">{percent(c.passed / c.count)}</td></tr>{/each}
					</tbody>
				</table>
			</div>
		{/if}
	</section>
{/if}

{#if error}
	<p class="rounded-2xl bg-red-500/10 px-5 py-4 text-sm text-destructive">{error} <button class="font-semibold underline" onclick={() => load(examId)}>Coba lagi</button></p>
{:else if !report}
	<Skeleton class="h-64 w-full rounded-3xl" />
{:else if report.students > 0}
	<section class="overflow-hidden rounded-3xl border border-border bg-card shadow-sm" aria-labelledby="items-title">
		<div class="flex flex-wrap items-start justify-between gap-x-6 gap-y-3 border-b border-border py-4 pr-4 pl-6">
			<div class="max-w-[62ch]">
				<h2 id="items-title" class="font-semibold">Analisis butir soal</h2>
				<p class="mt-1 text-sm text-muted-foreground">
					{#if report.reliability != null}
						{@const r = reliability(report.reliability)}
						Keandalan ujian <span class="font-semibold {tones[r.tone]}">{number(report.reliability, 2)} ({r.label.toLowerCase()})</span>.
					{/if}
					{#if report.students < 30}Baru {report.students} siswa, jadi anggap angka ini perkiraan. Hasilnya makin bisa dipercaya mulai sekitar 30 siswa.{:else}Dihitung dari {report.students} siswa.{/if}
				</p>
			</div>
			<Button variant="outline" size="sm" onclick={exportItems}><Download /> Ekspor analisis</Button>
		</div>

		<div class="hidden grid-cols-[2rem_minmax(0,1fr)_7.5rem_7.5rem_14rem_1rem] gap-x-5 border-b border-border px-6 py-3 text-xs font-semibold text-muted-foreground lg:grid">
			<span>No</span><span>Soal</span><span title="Bagian poin yang diperoleh siswa. Makin besar, makin mudah.">Kesukaran</span><span title="Selisih hasil 27% siswa teratas dan terbawah. Makin besar, makin baik.">Daya pembeda</span><span>Saran</span>
		</div>
		<ol class="divide-y divide-border">
			{#each report.items as item (item.question_id)}
				{@const p = difficultyLabel(item.difficulty)}
				{@const d = discriminationLabel(item.discrimination)}
				<li>
					<details class="group">
						<summary class="grid cursor-pointer grid-cols-[2rem_minmax(0,1fr)_1rem] items-start gap-x-5 gap-y-2 px-6 py-3.5 text-sm transition-ui hover:bg-muted/40 lg:grid-cols-[2rem_minmax(0,1fr)_7.5rem_7.5rem_14rem_1rem]">
							<span class="font-semibold text-muted-foreground tabular-nums">{item.number}</span>
							<span class="min-w-0"><RichText as="span" compact html={item.content} class="line-clamp-2 font-medium" /><span class="block text-xs text-muted-foreground">{questionTypes[item.type]}{item.blank ? `, ${item.blank} siswa tidak menjawab` : ''}</span></span>
							<span class="col-start-2 lg:col-start-auto"><span class="mr-1.5 text-xs text-muted-foreground lg:hidden">Kesukaran</span><span class="font-semibold tabular-nums">{item.difficulty == null ? '' : percent(item.difficulty)}</span> <span class="text-xs font-semibold lg:block {tones[p.tone]}">{p.label}</span></span>
							<span class="col-start-2 lg:col-start-auto"><span class="mr-1.5 text-xs text-muted-foreground lg:hidden">Daya pembeda</span><span class="font-semibold tabular-nums">{item.discrimination == null ? '' : number(item.discrimination, 2)}</span> <span class="text-xs font-semibold lg:block {tones[d.tone]}">{d.label}</span></span>
							<span class="col-start-2 text-xs text-muted-foreground lg:col-start-auto lg:pt-px">{itemAdvice(item)}</span>
							<ChevronDown class="col-start-3 row-start-1 h-4 w-4 self-center text-muted-foreground transition-ui group-open:rotate-180 lg:col-start-6" />
						</summary>
						<div class="px-6 pb-6 lg:pl-[4.75rem]">
							{#if /<(img|audio)/.test(item.content) || plainText(item.content).length > 100}<RichText html={item.content} class="prose max-w-[70ch] dark:prose-invert" />{/if}
							{#if item.options.length}
								<ul class="mt-3 max-w-3xl space-y-2.5 text-sm">
									{#each item.options as option}
										{@const share = option.picked / report.students}
										<li class="grid grid-cols-[2rem_minmax(0,1fr)_auto] items-center gap-x-3">
											<span class="bubble h-7 w-7 text-xs" data-filled={option.is_correct}>{option.label}</span>
											<div class="min-w-0">
												<RichText as="span" html={option.text} class="line-clamp-2" />
												<div class="mt-1 h-1.5 rounded-full bg-muted"><div class="h-full rounded-full {option.is_correct ? 'bg-primary' : 'bg-muted-foreground/60'}" style="width: {share * 100}%"></div></div>
											</div>
											<p class="w-28 text-right sm:w-44 text-xs text-muted-foreground tabular-nums"><span class="font-semibold text-foreground">{option.picked} siswa</span>{#if option.picked}<span class="block">{option.upper} teratas, {option.lower} terbawah</span>{:else if item.type === 'multiple_choice' && !option.is_correct}<span class="block">pengecoh tidak dipilih</span>{/if}</p>
										</li>
									{/each}
								</ul>
								<p class="mt-3 text-xs text-muted-foreground">{item.type === 'true_false' ? 'Jumlah siswa yang menjawab "Benar" untuk tiap pernyataan.' : 'Huruf berisi adalah kunci.'} Teratas dan terbawah adalah 27% siswa dengan nilai tertinggi dan terendah.</p>
							{/if}
						</div>
					</details>
				</li>
			{/each}
		</ol>
	</section>
{/if}
