<script lang="ts">
	import Pager from '#lib/components/Pager.svelte';
	let examPage = $state(1);
	import { onMount } from 'svelte';
	import { authStore } from '#lib';
	import { getApiUrl } from '#lib/config.js';
	import { goto } from '$app/navigation';
	import { Button } from '#lib/components/shadcn/ui/button/index.ts';
	import { Skeleton } from '#lib/components/shadcn/ui/skeleton/index.ts';

	let exams = $state<any[]>([]);
	let loading = $state(true);
	let errorMsg = $state('');

	let open = $derived(exams.filter((e) => !e.has_submitted));
	let done = $derived(exams.filter((e) => e.has_submitted));

	onMount(async () => {
		try {
			const res = await authStore.authFetch(getApiUrl('/api/v1/exams'));
			if (!res.ok) throw new Error('Gagal memuat daftar ujian');
			const data = await res.json();
			// The server already limits students to their own exams
			exams = data.filter((e: any) => e.is_published);
		} catch (e: any) {
			errorMsg = e.message;
		} finally {
			loading = false;
		}
	});

	function formatDateTime(isoStr?: string): string {
		if (!isoStr) return '-';
		const d = new Date(isoStr);
		if (isNaN(d.getTime())) return '-';
		return d.toLocaleDateString('id-ID', {
			day: 'numeric',
			month: 'short',
			year: 'numeric',
			hour: '2-digit',
			minute: '2-digit'
		});
	}

	function startExam(examId: string, mode?: string) {
		goto(mode ? `/student/exam/${examId}?mode=${mode}` : `/student/exam/${examId}`);
	}
</script>

{#snippet facts(exam: any)}
	<p class="text-sm text-muted-foreground tabular-nums">{exam.duration} menit, {exam.questions?.length || 0} soal, KKM {exam.passing_score}%</p>
{/snippet}

<svelte:head>
	<title>Ujian saya | cuyexam</title>
</svelte:head>

<h1 class="text-2xl font-bold sm:text-3xl">Halo, {authStore.user?.name || 'Siswa'}</h1>

{#if loading}
	<div class="mt-8 space-y-4"><Skeleton class="h-36 w-full rounded-3xl" /><Skeleton class="h-20 w-full rounded-3xl" /></div>
{:else if errorMsg}
	<div role="alert" class="mt-8 rounded-3xl border border-border bg-card p-8 text-center">
		<p class="font-semibold">{errorMsg}</p>
		<p class="mt-1 text-sm text-muted-foreground">Periksa jaringan, lalu coba lagi.</p>
		<Button class="mt-5" onclick={() => window.location.reload()}>Muat ulang</Button>
	</div>
{:else}
	<section class="mt-8" aria-labelledby="open-exams">
		<h2 id="open-exams" class="text-base font-semibold">Siap dikerjakan</h2>
		{#if open.length === 0}
			<p class="mt-3 rounded-3xl border border-dashed border-input p-8 text-center text-sm text-muted-foreground">Belum ada ujian untuk Anda. Kalau seharusnya ada, hubungi guru atau pengawas.</p>
		{:else}
			<div class="mt-3 space-y-3">
				{#each open as exam (exam.id)}
					<article class="flex animate-rise flex-col gap-5 rounded-3xl border border-border bg-card p-6 shadow-sm sm:flex-row sm:items-center sm:justify-between">
						<div class="min-w-0">
							<h3 class="text-xl font-bold">{exam.title}</h3>
							{#if exam.description}<p class="mt-1 line-clamp-2 max-w-[65ch] text-sm text-muted-foreground">{exam.description}</p>{/if}
							<div class="mt-3">{@render facts(exam)}</div>
							{#if exam.start_time || exam.end_time}
								<p class="mt-1 text-sm text-muted-foreground">
									{exam.start_time ? `Dibuka ${formatDateTime(exam.start_time)}` : ''}{exam.start_time && exam.end_time ? ', ' : ''}{exam.end_time ? `ditutup ${formatDateTime(exam.end_time)}` : ''}
								</p>
							{/if}
						</div>
						<div class="shrink-0 sm:text-right">
							<Button size="lg" class="w-full sm:w-auto" onclick={() => startExam(exam.id, 'take')}>Buka ujian</Button>
							{#if exam.requires_token || exam.token}<p class="mt-2 text-center text-xs text-muted-foreground sm:text-right">Siapkan token dari pengawas</p>{/if}
						</div>
					</article>
				{/each}
			</div>
		{/if}
	</section>

	{#if done.length}
		<section class="mt-10" aria-labelledby="done-exams">
			<h2 id="done-exams" class="text-base font-semibold">Sudah selesai</h2>
			<div class="mt-3 divide-y divide-border rounded-3xl border border-border bg-card shadow-sm">
				{#each done.slice((examPage - 1) * 24, examPage * 24) as exam (exam.id)}
					<article class="flex flex-col gap-3 px-6 py-4 sm:flex-row sm:items-center sm:justify-between">
						<div class="min-w-0">
							<h3 class="font-semibold">{exam.title}</h3>
							{@render facts(exam)}
							{#if exam.cheated}<p class="mt-1 text-sm font-semibold text-destructive">Ditutup: terdeteksi curang</p>{/if}
						</div>
						<div class="flex shrink-0 flex-wrap items-center gap-2">
							{#if (exam.attempts_count || 1) < (exam.max_attempts || 1)}
								<Button onclick={() => startExam(exam.id, 'take')}>Ulangi (percobaan {(exam.attempts_count || 1) + 1} dari {exam.max_attempts})</Button>
							{/if}
							{#if exam.show_result_after !== 'never'}
								<Button variant="outline" onclick={() => startExam(exam.id, 'result')}>Lihat hasil</Button>
							{:else}
								<span class="text-sm text-muted-foreground">Nilai tidak ditampilkan</span>
							{/if}
						</div>
					</article>
				{/each}
			</div>
			<Pager total={done.length} bind:page={examPage} size={24} />
		</section>
	{/if}
{/if}
