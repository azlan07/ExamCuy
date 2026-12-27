<script lang="ts">
	import { ArrowLeft } from 'lucide-svelte';
	import QuestionReview from '#lib/components/QuestionReview.svelte';
	import { durationText, questionTypes } from '#lib/utils.ts';

	let { exam, examResult, resultQuestions, resultVisibility, onBack }: {
		exam: any;
		examResult: any;
		resultQuestions: any[];
		resultVisibility: string;
		onBack: () => void;
	} = $props();

	let reviewed = $derived(resultVisibility === 'full_review');
	let maxGrade = $derived(examResult.max_grade || exam?.max_grade || 100);

	const tones = {
		good: 'bg-emerald-500/12 text-emerald-600',
		half: 'bg-amber-500/12 text-amber-600',
		bad: 'bg-red-500/12 text-destructive',
		none: 'bg-muted text-muted-foreground'
	};
	function verdict(q: any): { label: string; tone: keyof typeof tones } {
		if (q.student_score == null) return { label: q.type === 'essay' ? 'Menunggu nilai guru' : 'Belum dinilai', tone: 'none' };
		if (q.student_score >= q.points) return { label: 'Benar', tone: 'good' };
		if (q.student_score > 0) return { label: 'Sebagian benar', tone: 'half' };
		return { label: 'Salah', tone: 'bad' };
	}
</script>

<div>
	<button onclick={onBack} class="-ml-1 mb-4 inline-flex items-center gap-1.5 rounded-md px-1 py-0.5 text-sm font-semibold text-muted-foreground transition-ui hover:text-foreground">
		<ArrowLeft class="h-4 w-4" /> Ringkasan ujian
	</button>
	<h1 class="text-2xl font-bold sm:text-3xl">{exam.title}</h1>
	<p class="mt-1 text-sm text-muted-foreground">Hasil dan pembahasan</p>
</div>

<section class="flex flex-col gap-6 rounded-3xl border border-border bg-card p-6 shadow-sm sm:flex-row sm:items-center sm:gap-10 sm:p-8">
	<div class="shrink-0">
		<p class="text-sm text-muted-foreground">Skor</p>
		<p class="mt-1 text-5xl font-bold tracking-tight tabular-nums">{examResult.total_score}<span class="text-xl font-semibold text-muted-foreground"> / {maxGrade}</span></p>
		<p class="mt-2 text-sm font-semibold {examResult.is_passed ? 'text-emerald-600' : 'text-destructive'}">
			{examResult.is_passed ? 'Lulus' : 'Belum lulus'} <span class="font-normal text-muted-foreground">({examResult.percentage.toLocaleString('id-ID')}%, KKM {exam.passing_score}%)</span>
		</p>
	</div>
	{#if resultVisibility !== 'score_only' && resultQuestions?.length}
		<nav class="flex min-w-0 flex-wrap gap-2 sm:border-l sm:border-border sm:pl-10" aria-label="Lompat ke soal">
			{#each resultQuestions as q, i}
				<a href="#soal-{i + 1}" class="flex h-9 min-w-9 items-center justify-center rounded-full px-1 text-xs font-semibold tabular-nums transition-ui hover:ring-2 hover:ring-primary {reviewed ? tones[verdict(q).tone] : tones.none}" title={reviewed ? verdict(q).label : undefined}>{i + 1}</a>
			{/each}
		</nav>
	{/if}
</section>

{#if resultVisibility !== 'score_only' && resultQuestions?.length}
	<div class="space-y-4">
		{#each resultQuestions as q, i}
			<article id="soal-{i + 1}" class="scroll-mt-6 rounded-3xl border border-border bg-card p-5 shadow-sm sm:p-7">
				<header class="flex flex-wrap items-center justify-between gap-x-4 gap-y-2">
					<h2 class="text-sm font-semibold">Soal {i + 1} <span class="font-normal text-muted-foreground">{questionTypes[q.type] ?? q.type}</span></h2>
					{#if reviewed}
						<p class="flex items-center gap-3 text-sm">
							<span class="text-muted-foreground tabular-nums">{q.student_score ?? '-'} dari {q.points} poin</span>
							<span class="rounded-full px-3 py-1 text-xs font-semibold {tones[verdict(q).tone]}">{verdict(q).label}</span>
						</p>
					{/if}
				</header>

				<QuestionReview {q} {reviewed} owner="Jawaban Anda" />

				<p class="mt-4 text-xs text-muted-foreground">Dikerjakan {durationText(q.student_time_spent_seconds || 0)}{q.student_flagged ? ', ditandai ragu-ragu' : ''}</p>
			</article>
		{/each}
	</div>
{/if}
