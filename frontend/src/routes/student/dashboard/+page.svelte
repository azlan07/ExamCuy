<script lang="ts">
	import Pager from '#lib/components/Pager.svelte';
	let examPage = $state(1);
	import { onMount } from 'svelte';
	import { authStore } from '#lib';
	import { getApiUrl } from '#lib/config.js';
	import { goto } from '$app/navigation';
	import { 
		BookOpen, 
		Clock, 
		CheckCircle2, 
		Award, 
		Key, 
		Play, 
		ArrowRight, 
		RotateCcw, 
		FileCheck,
		AlertCircle,
		Sparkles,
		ShieldCheck
	} from 'lucide-svelte';

	let exams = $state<any[]>([]);
	let loading = $state(true);
	let errorMsg = $state('');

	// Reactive summary stats
	let totalExams = $derived(exams.length);
	let completedExams = $derived(exams.filter(e => e.has_submitted).length);
	let pendingExams = $derived(exams.filter(e => !e.has_submitted).length);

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

<svelte:head>
	<title>Dasbor Siswa - Examify CBT</title>
</svelte:head>

<div class="space-y-6 w-full py-2">
	<!-- Hero Greeting & Information Banner -->
	<div class="bg-card border border-border rounded-3xl p-6 sm:p-8 shadow-sm relative overflow-hidden flex flex-col md:flex-row md:items-center justify-between gap-6">
		<div class="space-y-2 relative z-10">
			<div class="flex items-center gap-2">
				<span class="px-3 py-1 rounded-full text-xs font-bold tracking-wider uppercase bg-primary/10 text-primary border border-primary/20 flex items-center gap-1.5">
					<Sparkles class="w-3.5 h-3.5" />
					Portal Ujian Siswa
				</span>
			</div>
			<h1 class="text-2xl sm:text-3xl font-black text-foreground tracking-tight">
				Selamat Datang, {authStore.user?.name || 'Siswa'}!
			</h1>
			<p class="text-xs sm:text-sm text-muted-foreground max-w-xl leading-relaxed">
				Pantau jadwal ujian, kerjakan lembar soal yang ditugaskan, dan lihat lembar ulasan nilai secara terpadu di sini.
			</p>
		</div>

		<!-- Quick Metric Badges -->
		<div class="flex items-center gap-3 relative z-10 shrink-0">
			<div class="bg-muted/40 border border-border rounded-2xl px-4 py-3 text-center min-w-[90px]">
				<span class="text-xs font-bold uppercase tracking-wider text-muted-foreground block">Ditugaskan</span>
				<span class="text-xl font-extrabold text-foreground">{totalExams}</span>
			</div>
			<div class="bg-amber-500/10 border border-amber-500/20 rounded-2xl px-4 py-3 text-center min-w-[90px]">
				<span class="text-xs font-bold uppercase tracking-wider text-amber-600 dark:text-amber-400 block">Tersedia</span>
				<span class="text-xl font-extrabold text-amber-600 dark:text-amber-400">{pendingExams}</span>
			</div>
			<div class="bg-emerald-500/10 border border-emerald-500/20 rounded-2xl px-4 py-3 text-center min-w-[90px]">
				<span class="text-xs font-bold uppercase tracking-wider text-emerald-600 dark:text-emerald-400 block">Selesai</span>
				<span class="text-xl font-extrabold text-emerald-600 dark:text-emerald-400">{completedExams}</span>
			</div>
		</div>

		<!-- Subtle decorative background blob -->
		<div class="absolute -right-12 -bottom-12 w-48 h-48 bg-primary/5 rounded-full blur-3xl pointer-events-none"></div>
	</div>

	<!-- Content Area -->
	{#if loading}
		<div class="bg-card border border-border rounded-3xl p-16 text-center space-y-3">
			<div class="w-8 h-8 border-3 border-primary border-t-transparent rounded-full animate-spin mx-auto"></div>
			<p class="text-sm font-semibold text-muted-foreground">Memuat jadwal dan lembar ujian Anda...</p>
		</div>
	{:else if errorMsg}
		<div class="bg-destructive/10 border border-destructive/20 text-destructive rounded-3xl p-8 text-center space-y-3">
			<AlertCircle class="w-10 h-10 mx-auto" />
			<p class="text-sm font-bold">{errorMsg}</p>
			<button 
				onclick={() => window.location.reload()}
				class="px-4 py-2 bg-destructive text-destructive-foreground text-xs font-bold rounded-xl shadow transition-all cursor-pointer">
				Coba Muat Ulang
			</button>
		</div>
	{:else if exams.length === 0}
		<div class="bg-card border border-border rounded-3xl p-16 text-center space-y-4 shadow-sm">
			<div class="w-16 h-16 rounded-2xl bg-muted/60 text-muted-foreground flex items-center justify-center mx-auto border border-border">
				<BookOpen class="h-8 w-8" />
			</div>
			<div class="space-y-1">
				<h3 class="text-lg font-bold text-foreground">Belum Ada Ujian yang Ditugaskan</h3>
				<p class="text-xs text-muted-foreground max-w-sm mx-auto leading-relaxed">
					Saat ini guru atau pengawas belum menugaskan sesi ujian aktif untuk akun Anda. Silakan hubungi pengawas jika Anda dijadwalkan ujian.
				</p>
			</div>
		</div>
	{:else}
		<!-- Exam Cards Grid -->
		<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
			{#each exams.slice((examPage - 1) * 24, examPage * 24) as exam}
				<div class="bg-card border border-border rounded-2xl p-6 shadow-sm hover:shadow-md transition-all duration-300 flex flex-col justify-between gap-5 relative group">
					
					<div class="space-y-3.5">
						<!-- Top Badges Row -->
						<div class="flex items-center justify-between gap-2 flex-wrap">
							<!-- Token requirement badge -->
							{#if exam.requires_token || exam.token}
								<span class="px-2.5 py-1 rounded-lg text-xs font-extrabold uppercase tracking-wider bg-amber-500/10 text-amber-600 dark:text-amber-400 border border-amber-500/20 flex items-center gap-1 shrink-0">
									<Key class="w-3 h-3" /> Wajib Token
								</span>
							{:else}
								<span class="px-2.5 py-1 rounded-lg text-xs font-extrabold uppercase tracking-wider bg-muted text-muted-foreground border border-border flex items-center gap-1 shrink-0">
									<span>Terbuka</span>
								</span>
							{/if}

							<!-- Exam Participation Status Badge -->
							{#if exam.has_submitted}
								<span class="px-2.5 py-1 rounded-full text-xs font-extrabold uppercase tracking-wider bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 border border-emerald-500/20 flex items-center gap-1 shrink-0">
									<CheckCircle2 class="w-3 h-3" /> {exam.cheated ? 'Ditutup: Curang' : 'Sudah Selesai'}
								</span>
							{:else}
								<span class="px-2.5 py-1 rounded-full text-xs font-extrabold uppercase tracking-wider bg-blue-500/10 text-blue-600 dark:text-blue-400 border border-blue-500/20 flex items-center gap-1 shrink-0">
									<Play class="w-2.5 h-2.5 fill-current" /> Siap Dikerjakan
								</span>
							{/if}
						</div>

						<!-- Exam Title and Description -->
						<div>
							<h2 class="text-base font-bold text-foreground line-clamp-2 leading-snug group-hover:text-primary transition-colors">
								{exam.title}
							</h2>
							<p class="text-xs text-muted-foreground line-clamp-2 mt-1.5 leading-relaxed">
								{exam.description || 'Tidak ada petunjuk khusus untuk ujian ini.'}
							</p>
						</div>

						<!-- Exam Parameters Table / Grid -->
						<div class="grid grid-cols-2 gap-2 text-xs py-3 border-y border-border/80 bg-muted/20 rounded-xl px-3">
							<div class="flex items-center gap-2 text-muted-foreground">
								<Clock class="h-3.5 w-3.5 text-primary shrink-0" />
								<span class="font-medium text-foreground">{exam.duration} Menit</span>
							</div>
							<div class="flex items-center gap-2 text-muted-foreground">
								<Award class="h-3.5 w-3.5 text-emerald-600 shrink-0" />
								<span class="font-medium text-foreground">KKM: {exam.passing_score}%</span>
							</div>
							<div class="flex items-center gap-2 text-muted-foreground col-span-2 pt-1 border-t border-border/40 text-xs">
								<BookOpen class="h-3.5 w-3.5 text-indigo-500 shrink-0" />
								<span class="text-foreground">{exam.questions?.length || 0} Butir Soal</span>
								{#if exam.max_attempts && exam.max_attempts > 1}
									<span class="text-muted-foreground/40">•</span>
									<span class="text-muted-foreground">Batas {exam.max_attempts}x Ujian</span>
								{/if}
							</div>
						</div>

						<!-- Schedule Times if provided -->
						{#if exam.start_time || exam.end_time}
							<div class="text-xs text-muted-foreground space-y-1">
								{#if exam.start_time}
									<div class="flex items-center justify-between">
										<span>Mulai:</span>
										<span class="font-medium text-foreground">{formatDateTime(exam.start_time)}</span>
									</div>
								{/if}
								{#if exam.end_time}
									<div class="flex items-center justify-between">
										<span>Berakhir:</span>
										<span class="font-medium text-primary">{formatDateTime(exam.end_time)}</span>
									</div>
								{/if}
							</div>
						{/if}
					</div>

					<!-- Action Buttons Panel with high contrast & explicit colors -->
					<div class="pt-2 border-t border-border">
						{#if exam.has_submitted}
							<div class="flex flex-col gap-2.5 w-full">
								<!-- Retake button if attempts remaining -->
								{#if (exam.attempts_count || 1) < (exam.max_attempts || 1)}
									<button 
										onclick={() => startExam(exam.id, 'take')}
										class="w-full py-2.5 px-4 rounded-xl bg-primary hover:bg-primary/90 text-primary-foreground font-bold text-xs transition-all shadow shadow-primary/20 flex items-center justify-center gap-2 cursor-pointer">
										<RotateCcw class="w-3.5 h-3.5" />
										<span>Ulangi Ujian (Percobaan {(exam.attempts_count || 1) + 1}/{exam.max_attempts})</span>
									</button>
								{/if}
								
								<!-- View Result Button (High Contrast on both Light & Dark modes) -->
								{#if exam.show_result_after !== 'never'}
									<button 
										onclick={() => startExam(exam.id, 'result')}
										class="w-full py-2.5 px-4 rounded-xl bg-indigo-600 hover:bg-indigo-700 active:bg-indigo-800 dark:bg-indigo-600 dark:hover:bg-indigo-500 text-white font-bold text-xs transition-all shadow shadow-indigo-600/25 flex items-center justify-center gap-2 cursor-pointer">
										<FileCheck class="w-3.5 h-3.5" />
										<span>Lihat Hasil & Pembahasan</span>
									</button>
								{:else}
									<div class="w-full py-2.5 px-3 rounded-xl bg-muted/80 border border-border text-muted-foreground font-semibold text-xs text-center select-none">
										Hasil Belum Dipublikasikan
									</div>
								{/if}
							</div>
						{:else}
							<!-- Fresh or in-progress exam start button -->
							<button 
								onclick={() => startExam(exam.id, 'take')}
								class="w-full py-2.5 px-4 rounded-xl bg-primary hover:bg-primary/90 text-primary-foreground font-bold text-xs transition-all shadow shadow-primary/20 flex items-center justify-center gap-2 cursor-pointer">
								<span>Masuk ke Lembar Ujian</span>
								<ArrowRight class="w-3.5 h-3.5" />
							</button>
						{/if}
					</div>

				</div>
			{/each}
		</div>
			<Pager total={exams.length} bind:page={examPage} size={24} />
	{/if}
</div>
