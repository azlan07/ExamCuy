<script lang="ts">
	import { ArrowLeft, Check, LoaderCircle, TriangleAlert } from 'lucide-svelte';
	import { Button } from '#lib/components/shadcn/ui/button/index.ts';
	import { fullscreenSupported, keyboardLockSupported, multipleScreens } from '#lib/lockdown.ts';
	import { goto } from '$app/navigation';

	let { examInfo, examResult, resultQuestions, isLimitReached, needsToken, canOpenExplanation, tokenError, isStartingSession, inputToken = $bindable(), onStart, onExplain }: {
		examInfo: any;
		examResult: any;
		resultQuestions: any[];
		isLimitReached: boolean;
		needsToken: boolean;
		canOpenExplanation: boolean;
		tokenError: string;
		isStartingSession: boolean;
		inputToken: string;
		onStart: () => void;
		onExplain: () => void;
	} = $props();

	function formatDateTime(dateStr?: string | Date | null): string {
		if (!dateStr) return 'Tidak dibatasi';
		try {
			const d = new Date(dateStr);
			if (isNaN(d.getTime())) return '-';
			return d.toLocaleDateString('id-ID', {
				weekday: 'short',
				day: 'numeric',
				month: 'short',
				year: 'numeric',
				hour: '2-digit',
				minute: '2-digit',
				timeZoneName: 'short'
			});
		} catch {
			return '-';
		}
	}

	let computedDurationSeconds = $derived.by(() => {
		if (examResult?.participant?.duration_seconds != null && examResult.participant.duration_seconds > 0) {
			return examResult.participant.duration_seconds;
		}
		if (examInfo?.participant_started_at && examInfo?.participant_submitted_at) {
			const start = new Date(examInfo.participant_started_at).getTime();
			const end = new Date(examInfo.participant_submitted_at).getTime();
			const sec = Math.floor((end - start) / 1000);
			if (sec > 0) return sec;
		}
		if (resultQuestions && resultQuestions.length > 0) {
			const total = resultQuestions.reduce((acc, cur) => acc + (cur.student_time_spent_seconds || 0), 0);
			if (total > 0) return total;
		}
		return 0;
	});

	let computedDoubtCount = $derived.by(() => {
		if (!resultQuestions || resultQuestions.length === 0) return 0;
		return resultQuestions.filter((item) => item.student_flagged).length;
	});

	let computedLastAnsweredAt = $derived.by(() => {
		if (examInfo?.participant_submitted_at) {
			return examInfo.participant_submitted_at;
		}
		if (examResult?.participant?.submitted_at) {
			return examResult.participant.submitted_at;
		}
		if (resultQuestions && resultQuestions.length > 0) {
			let latest: Date | null = null;
			for (const item of resultQuestions) {
				if (item.student_answered_at) {
					const d = new Date(item.student_answered_at);
					if (!latest || d > latest) {
						latest = d;
					}
				}
			}
			if (latest) return latest;
		}
		return null;
	});

	function formatDurationIndo(sec: number): string {
		if (!sec || sec <= 0) return '0 detik';
		const m = Math.floor(sec / 60);
		const s = sec % 60;
		if (m === 0) return `${s} detik`;
		if (s === 0) return `${m} menit`;
		return `${m} menit ${s} detik`;
	}

</script>

{#snippet fact(label: string, value: string | number, unit = '')}
	<div>
		<dt class="text-xs text-muted-foreground">{label}</dt>
		<dd class="mt-0.5 text-xl font-bold tabular-nums">{value}{#if unit}<span class="ml-1 text-sm font-medium text-muted-foreground">{unit}</span>{/if}</dd>
	</div>
{/snippet}

{#snippet check(ok: boolean, label: string, note = '')}
	<li class="flex items-start gap-2.5">
		{#if ok}<Check class="mt-0.5 h-4 w-4 shrink-0 text-emerald-600" />{:else}<TriangleAlert class="mt-0.5 h-4 w-4 shrink-0 text-amber-600" />{/if}
		<span>{label}{#if !ok && note}<span class="block text-xs text-muted-foreground">{note}</span>{/if}</span>
	</li>
{/snippet}

<div class="mx-auto w-full max-w-5xl px-4 py-6 sm:px-6 lg:py-12">
	<button onclick={() => goto('/student/dashboard')} class="-ml-1 mb-5 inline-flex items-center gap-1.5 rounded-md px-1 py-0.5 text-sm font-semibold text-muted-foreground transition-ui hover:text-foreground">
		<ArrowLeft class="h-4 w-4" /> Dasbor
	</button>

	<div class="grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_22rem] lg:gap-10">
		<div>
			<h1 class="text-3xl font-bold">{examInfo?.title || 'Lembar ujian'}</h1>
			{#if examInfo?.description}<p class="mt-2 max-w-[65ch] leading-relaxed text-muted-foreground">{examInfo.description}</p>{/if}

			<dl class="mt-6 grid grid-cols-2 gap-x-6 gap-y-5 border-y border-border py-5 sm:grid-cols-4">
				{@render fact('Durasi', examInfo?.duration || 0, 'menit')}
				{@render fact('Soal', examInfo?.questions?.length || 0, 'butir')}
				{@render fact('KKM', examInfo?.passing_score || 0, '%')}
				{@render fact('Kesempatan', isLimitReached ? examInfo?.attempts_count || 1 : (examInfo?.attempts_count || 0) + (examInfo?.participant_status === 'started' ? 0 : 1), `dari ${examInfo?.max_attempts || 1}`)}
			</dl>

			{#if examInfo?.start_time || examInfo?.end_time}
				<dl class="grid gap-x-6 gap-y-3 border-b border-border py-5 text-sm sm:grid-cols-2">
					<div><dt class="text-xs text-muted-foreground">Dibuka</dt><dd class="mt-0.5 font-semibold">{formatDateTime(examInfo?.start_time)}</dd></div>
					<div><dt class="text-xs text-muted-foreground">Ditutup</dt><dd class="mt-0.5 font-semibold">{formatDateTime(examInfo?.end_time)}</dd></div>
				</dl>
			{/if}

			{#if !isLimitReached}
				<h2 class="mt-7 text-base font-semibold">Sebelum mulai</h2>
				<ul class="mt-3 max-w-[65ch] list-disc space-y-2 pl-5 text-sm leading-relaxed text-muted-foreground marker:text-primary">
					<li>Waktu berjalan begitu Anda menekan <strong class="font-semibold text-foreground">Mulai ujian</strong>.</li>
					<li>Jawaban tersimpan otomatis. Kalau komputer mati atau jaringan putus, masuk lagi dan lanjutkan.</li>
					<li>Soal boleh dikerjakan tidak berurutan. Tandai <strong class="font-semibold text-foreground">Ragu-ragu</strong> untuk diperiksa lagi.</li>
					{#if examInfo?.lockdown}
						<li><strong class="font-semibold text-foreground">Ujian ini terkunci.</strong> Jangan pindah tab, membuka aplikasi lain, atau keluar dari layar penuh. Setiap kali keluar dihitung satu pelanggaran, dan bertambah satu setiap 20 detik di luar. Pada pelanggaran ke-3 ujian ditutup dan Anda ditandai curang.</li>
						<li>Nama Anda tercetak samar di lembar soal. Foto soal yang tersebar bisa dilacak.</li>
					{:else}
						<li>Perpindahan tab dan aplikasi dicatat dan terlihat oleh pengawas.</li>
					{/if}
				</ul>
			{/if}
		</div>

		<div class="rounded-3xl border border-border bg-card p-6 shadow-sm lg:sticky lg:top-6">
			{#if isLimitReached}
				<h2 class="text-lg font-bold">{examInfo?.cheated ? 'Ujian ditutup: terdeteksi curang' : 'Ujian sudah selesai'}</h2>
				<p class="mt-1 text-sm text-muted-foreground">{examInfo?.cheated ? 'Jawaban yang tersimpan sudah dikumpulkan. Hubungi pengawas bila ini keliru.' : 'Jawaban Anda sudah diterima server.'}</p>

				{#if examResult}
					<div class="mt-5 rounded-2xl bg-muted p-5">
						<p class="text-xs text-muted-foreground">Skor Anda</p>
						<p class="mt-1 text-4xl font-bold tabular-nums">{examResult.total_score}</p>
						<p class="mt-2 text-sm font-semibold {examResult.is_passed ? 'text-emerald-600' : 'text-destructive'}">
							{examResult.is_passed ? 'Lulus' : 'Belum lulus'} <span class="font-normal text-muted-foreground">({examResult.percentage.toLocaleString('id-ID')}%, KKM {examInfo?.passing_score || 0}%)</span>
						</p>
					</div>
				{:else}
					<p class="mt-5 rounded-2xl bg-muted p-4 text-sm text-muted-foreground">
						{examInfo?.show_result_after === 'never' ? 'Nilai ujian ini tidak ditampilkan ke siswa.' : 'Nilai belum diumumkan guru.'}
					</p>
				{/if}

				<dl class="mt-5 space-y-2 text-sm">
					<div class="flex justify-between gap-3"><dt class="text-muted-foreground">Lama mengerjakan</dt><dd class="font-semibold">{formatDurationIndo(computedDurationSeconds)}</dd></div>
					<div class="flex justify-between gap-3"><dt class="text-muted-foreground">Dikumpulkan</dt><dd class="font-semibold">{formatDateTime(computedLastAnsweredAt)}</dd></div>
					{#if computedDoubtCount}<div class="flex justify-between gap-3"><dt class="text-muted-foreground">Ragu-ragu</dt><dd class="font-semibold">{computedDoubtCount} soal</dd></div>{/if}
				</dl>

				{#if canOpenExplanation}<Button size="lg" class="mt-6 w-full" onclick={onExplain}>Buka pembahasan</Button>{/if}
			{:else}
				<form onsubmit={(e) => { e.preventDefault(); onStart(); }}>
					{#if needsToken}
						<label for="confirmation-token-input" class="block text-sm font-semibold">Token ujian</label>
						<p class="mt-0.5 text-sm text-muted-foreground">Kode dari pengawas di ruangan.</p>
						<input id="confirmation-token-input" type="text" bind:value={inputToken} placeholder="AB12CD" maxlength="10" autocomplete="off" autocapitalize="characters" spellcheck="false"
							aria-invalid={!!tokenError} aria-describedby={tokenError ? 'token-error' : undefined}
							class="mt-3 h-14 w-full rounded-xl border bg-background text-center font-mono text-2xl font-bold tracking-[0.3em] uppercase transition-ui placeholder:text-muted-foreground/35 focus:border-primary {tokenError ? 'border-destructive' : 'border-input'}" />
					{:else if examInfo?.participant_status === 'started'}
						<p class="text-sm text-muted-foreground">Ujian Anda masih berjalan. Jawaban terakhir akan dibuka lagi.</p>
					{:else}
						<p class="text-sm text-muted-foreground">Ujian ini tidak memakai token.</p>
					{/if}
					{#if tokenError}<p id="token-error" role="alert" class="mt-3 animate-shake text-sm font-semibold text-destructive">{tokenError}</p>{/if}

					<Button type="submit" size="lg" class="mt-5 w-full" disabled={isStartingSession || (needsToken && !inputToken.trim())}>
						{#if isStartingSession}<LoaderCircle class="animate-spin" /> Menyiapkan...{:else}{examInfo?.participant_status === 'started' ? 'Lanjutkan ujian' : 'Mulai ujian'}{/if}
					</Button>
				</form>

				{#if examInfo?.lockdown}
					<div class="mt-6 border-t border-border pt-5">
						<h2 class="text-sm font-semibold">Pemeriksaan perangkat</h2>
						<ul class="mt-3 space-y-2.5 text-sm">
							{@render check(fullscreenSupported(), 'Layar penuh', 'Tidak didukung browser ini. Perpindahan halaman tetap dicatat.')}
							{@render check(keyboardLockSupported(), 'Tombol Windows dan Alt+Tab dikunci', 'Belum terkunci. Jangan ditekan: tetap dihitung keluar.')}
							{#if multipleScreens() !== undefined}{@render check(!multipleScreens(), 'Satu layar', 'Cabut layar kedua. Pengawas diberi tahu bila masih terpasang.')}{/if}
						</ul>
					</div>
				{/if}
			{/if}
		</div>
	</div>
</div>
