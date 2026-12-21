<script lang="ts">
	import { Clock, ShieldAlert, CheckCircle, Activity, BookOpen, ArrowRight, ArrowLeft, Award, Calendar, Check } from 'lucide-svelte';
	import { goto } from '$app/navigation';

	let { examId, examInfo, examResult, resultQuestions, isLimitReached, needsToken, canOpenExplanation, tokenError, isStartingSession, inputToken = $bindable(), onStart, onExplain }: {
		examId?: string;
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

	function formatDateTime(dateStr?: string): string {
		if (!dateStr) return 'Tidak ditentukan';
		try {
			const d = new Date(dateStr);
			if (isNaN(d.getTime())) return dateStr;
			return d.toLocaleDateString('id-ID', {
				weekday: 'long',
				day: 'numeric',
				month: 'long',
				year: 'numeric',
				hour: '2-digit',
				minute: '2-digit'
			}) + ' WIB';
		} catch {
			return dateStr || '-';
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

	function formatSubmissionTimestamp(dateVal?: string | Date | null): string {
		if (!dateVal) return '-';
		try {
			const d = new Date(dateVal);
			if (isNaN(d.getTime())) return '-';
			const day = d.getDate();
			const month = d.getMonth() + 1;
			const year = d.getFullYear();
			const hours = String(d.getHours()).padStart(2, '0');
			const mins = String(d.getMinutes()).padStart(2, '0');
			const secs = String(d.getSeconds()).padStart(2, '0');
			return `${day}/${month}/${year}, ${hours}.${mins}.${secs}`;
		} catch {
			return '-';
		}
	}
</script>

<!-- Halaman Konfirmasi Mulai Ujian (Ringkasan Soal & Verifikasi) -->
<div class="max-w-4xl mx-auto space-y-6 py-4">
	<!-- Header Banner Card -->

	<div
		class="bg-card border border-border rounded-3xl p-6 sm:p-8 shadow-sm space-y-4 relative overflow-hidden"
	>
		<div
			class="absolute -right-10 -top-10 w-48 h-48 bg-primary/5 rounded-full blur-3xl pointer-events-none"
		></div>

		<div
			class="flex flex-wrap items-center justify-between gap-3"
		>
			<div class="flex items-center gap-2">
				<span class="px-3 py-1 rounded-full text-xs font-bold tracking-wider uppercase bg-primary/10 text-primary border border-primary/20 flex items-center gap-1.5">
					<BookOpen class="w-3.5 h-3.5" />
					Konfirmasi Lembar Ujian
				</span>
				{#if examInfo?.participant_status === 'started'}
					<span class="px-3 py-1 rounded-full text-xs font-bold bg-amber-500/10 text-amber-600 dark:text-amber-400 border border-amber-500/20 flex items-center gap-1">
						<Activity class="w-3 h-3 animate-pulse" /> Sedang Berlangsung
					</span>
				{:else if isLimitReached}
					<span class="px-3 py-1 rounded-full text-xs font-bold bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 border border-emerald-500/20 flex items-center gap-1">
						<CheckCircle class="w-3 h-3" /> Ujian Telah Selesai
					</span>
				{:else}
					<span class="px-3 py-1 rounded-full text-xs font-bold bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 border border-emerald-500/20 flex items-center gap-1">
						<Check class="w-3 h-3" /> Siap Dikerjakan
					</span>
				{/if}
			</div>
			<span class="text-xs text-muted-foreground font-mono bg-muted/40 px-2.5 py-1 rounded-lg">ID: {examId}</span>
		</div>

		<div class="space-y-2">
			<h1 class="text-2xl sm:text-3xl font-black text-foreground tracking-tight">
				{examInfo?.title || 'Lembar Ujian'}
			</h1>
			<p class="text-sm text-muted-foreground leading-relaxed">
				{examInfo?.description || 'Tidak ada petunjuk khusus untuk ujian ini. Pastikan Anda membaca setiap instruksi dan regulasi dengan seksama sebelum memulai.'}
			</p>
		</div>
	</div>

	<!-- Grid 4 Ringkasan Informasi Utama -->
	<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
		<div class="bg-card border border-border rounded-2xl p-5 shadow-sm space-y-2">
			<div class="flex items-center justify-between text-muted-foreground">
				<span class="text-xs font-bold uppercase tracking-wider">Durasi Waktu</span>
				<Clock class="w-4 h-4 text-primary" />
			</div>
			<div class="text-2xl font-black text-foreground">
				{examInfo?.duration || 0} <span class="text-xs font-normal text-muted-foreground">Menit</span>
			</div>
			<p class="text-xs text-muted-foreground">Waktu pengerjaan lembar ujian</p>
		</div>

		<div class="bg-card border border-border rounded-2xl p-5 shadow-sm space-y-2">
			<div class="flex items-center justify-between text-muted-foreground">
				<span class="text-xs font-bold uppercase tracking-wider">Jumlah Soal</span>
				<BookOpen class="w-4 h-4 text-indigo-500" />
			</div>
			<div class="text-2xl font-black text-foreground">
				{examInfo?.questions?.length || 0} <span class="text-xs font-normal text-muted-foreground">Butir</span>
			</div>
			<p class="text-xs text-muted-foreground">Pilihan ganda, isian & uraian</p>
		</div>

		<div class="bg-card border border-border rounded-2xl p-5 shadow-sm space-y-2">
			<div class="flex items-center justify-between text-muted-foreground">
				<span class="text-xs font-bold uppercase tracking-wider">Standar KKM</span>
				<Award class="w-4 h-4 text-emerald-600" />
			</div>
			<div class="text-2xl font-black text-foreground">
				{examInfo?.passing_score || 0} <span class="text-xs font-normal text-muted-foreground">Poin</span>
			</div>
			<p class="text-xs text-muted-foreground">Batas minimal kelulusan</p>
		</div>

		<div class="bg-card border border-border rounded-2xl p-5 shadow-sm space-y-2">
			<div class="flex items-center justify-between text-muted-foreground">
				<span class="text-xs font-bold uppercase tracking-wider">Percobaan</span>
				<Activity class="w-4 h-4 text-amber-600" />
			</div>
			<div class="text-2xl font-black text-foreground">
				{#if isLimitReached}
					{examInfo?.attempts_count || 1} <span class="text-xs font-normal text-muted-foreground">/ {examInfo?.max_attempts || 1}x</span>
				{:else}
					{(examInfo?.attempts_count || 0) + (examInfo?.participant_status === 'started' ? 0 : 1)} <span class="text-xs font-normal text-muted-foreground">/ {examInfo?.max_attempts || 1}x</span>
				{/if}
			</div>
			<p class="text-xs {isLimitReached ? 'text-emerald-600 dark:text-emerald-400 font-semibold' : 'text-muted-foreground'}">
				{isLimitReached ? 'Ujian telah diselesaikan' : 'Maksimal kesempatan ujian'}
			</p>
		</div>
	</div>

	<!-- Jadwal Pelaksanaan & Kapan Ujian Berakhir -->
	<div class="bg-card border border-border rounded-2xl p-6 shadow-sm space-y-4">
		<h3 class="text-xs font-bold uppercase tracking-wider text-muted-foreground flex items-center gap-2">
			<Calendar class="w-4 h-4 text-primary" /> Jadwal Pelaksanaan & Batas Waktu Ujian
		</h3>
		<div class="grid grid-cols-1 sm:grid-cols-2 gap-4 text-xs">
			<div class="bg-muted/30 border border-border rounded-xl p-4 space-y-1.5">
				<span class="text-muted-foreground font-semibold uppercase text-xs tracking-wider">Waktu Mulai:</span>
				<p class="text-foreground font-bold text-sm">{formatDateTime(examInfo?.start_time)}</p>
			</div>
			<div class="bg-muted/30 border border-border rounded-xl p-4 space-y-1.5">
				<span class="text-muted-foreground font-semibold uppercase text-xs tracking-wider">Kapan Ujian Berakhir:</span>
				<p class="text-foreground font-bold text-sm text-primary">{formatDateTime(examInfo?.end_time)}</p>
			</div>
		</div>
	</div>

	<!-- Tata Tertib & Ketentuan Ujian -->
	<div class="bg-card border border-border rounded-2xl p-6 shadow-sm space-y-4">
		<h3 class="text-xs font-bold uppercase tracking-wider text-muted-foreground flex items-center gap-2">
			<ShieldAlert class="w-4 h-4 text-primary" /> Tata Tertib & Petunjuk Pengerjaan
		</h3>
		<ul class="space-y-3 text-xs text-muted-foreground leading-relaxed">
			<li class="flex items-start gap-3">
				<span class="h-5 w-5 rounded-full bg-primary/10 text-primary flex items-center justify-center font-bold shrink-0 text-xs">1</span>
				<span>Waktu pengerjaan akan mulai dihitung mundur begitu tombol <strong>Mulai Kerjakan Ujian</strong> ditekan.</span>
			</li>
			<li class="flex items-start gap-3">
				<span class="h-5 w-5 rounded-full bg-primary/10 text-primary flex items-center justify-center font-bold shrink-0 text-xs">2</span>
				<span>Seluruh jawaban Anda akan tersimpan otomatis (autosave) secara berkala ke server dan perangkat lokal Anda.</span>
			</li>
			<li class="flex items-start gap-3">
				<span class="h-5 w-5 rounded-full bg-primary/10 text-primary flex items-center justify-center font-bold shrink-0 text-xs">3</span>
				<span>Anda bebas berpindah dan meninjau butir soal menggunakan navigasi nomor soal sebelum menekan tombol Selesai.</span>
			</li>
			<li class="flex items-start gap-3">
				<span class="h-5 w-5 rounded-full bg-amber-500/10 text-amber-600 dark:text-amber-400 flex items-center justify-center font-bold shrink-0 text-xs">4</span>
				<span><strong>Sistem Pengawasan Aktif{examInfo?.lockdown ? ' (mode terkunci: 3 kali keluar, ujian ditutup)' : ''}:</strong> Dilarang berpindah tab, membuka jendela aplikasi lain, atau membuka DevTools. Setiap aktivitas mencurigakan dilaporkan langsung kepada guru/pengawas.</span>
			</li>
		</ul>
	</div>

	{#if isLimitReached}
		<!-- Card Ringkasan Evaluasi Hasil & Status Ujian Selesai -->
		<div class="bg-card border border-border rounded-2xl p-6 sm:p-8 shadow-sm space-y-6">
			<div class="flex flex-wrap items-center justify-between gap-3 border-b border-border pb-4">
				<div class="flex items-center gap-3">
					<span class="p-2.5 rounded-2xl bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 border border-emerald-500/20">
						<CheckCircle class="w-6 h-6" />
					</span>
					<div>
						<h3 class="text-lg font-black text-foreground tracking-tight">{examInfo?.cheated ? 'Ujian Ditutup: Terdeteksi Curang' : 'Ujian Ini Telah Selesai Dikerjakan'}</h3>
						<p class="text-xs text-muted-foreground">Lembar jawaban Anda telah berhasil tersimpan dan tercatat di server ujian.</p>
					</div>
				</div>
				<span class="px-3.5 py-1.5 rounded-full text-xs font-bold bg-muted text-muted-foreground border border-border">
					Batas Percobaan Tercapai ({examInfo?.attempts_count || 1}/{examInfo?.max_attempts || 1}x)
				</span>
			</div>

			<!-- Preview Singkat Nilai dan Keterangan Kelulusan -->
			{#if examResult}
				<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
					<div class="bg-muted/30 border border-border rounded-2xl p-5 space-y-1.5">
						<span class="text-xs font-bold text-muted-foreground uppercase tracking-wider">Total Skor Anda</span>
						<div class="text-2xl sm:text-3xl font-black text-foreground">
							{examResult.total_score} <span class="text-xs font-normal text-muted-foreground">Poin ({examResult.percentage}%)</span>
						</div>
						<p class="text-xs text-muted-foreground">Standar KKM: &gt;= {examInfo?.passing_score || 0}%</p>
					</div>

					<div class="bg-muted/30 border border-border rounded-2xl p-5 space-y-2 sm:col-span-1 lg:col-span-2 flex flex-col justify-center">
						<span class="text-xs font-bold text-muted-foreground uppercase tracking-wider">Keterangan Status Kelulusan</span>
						<div class="flex flex-wrap items-center gap-3">
							<span class="px-4 py-2 rounded-xl text-xs font-black uppercase tracking-wider border {examResult.is_passed ? 'bg-emerald-500/15 text-emerald-600 dark:text-emerald-400 border-emerald-500/30' : 'bg-red-500/15 text-red-600 dark:text-red-400 border-red-500/30'}">
								{examResult.is_passed ? 'LULUS (PASS)' : 'TIDAK LULUS (FAIL)'}
							</span>
							<span class="text-xs text-muted-foreground font-medium">
								{examResult.is_passed ? 'Selamat! Perolehan nilai Anda memenuhi kriteria minimal kelulusan KKM.' : 'Mohon maaf, perolehan nilai Anda belum memenuhi standar minimal kelulusan KKM.'}
							</span>
						</div>
					</div>
				</div>
			{:else if examInfo?.show_result_after === 'never'}
				<div class="bg-muted/30 border border-border rounded-2xl p-5 text-xs text-muted-foreground leading-relaxed">
					Pengumuman hasil dan rincian nilai akhir untuk ujian ini diatur tertutup oleh guru/pengawas.
				</div>
			{:else}
				<div class="bg-muted/30 border border-border rounded-2xl p-5 text-xs text-muted-foreground leading-relaxed">
					Hasil evaluasi dan nilai ujian sedang diproses atau menunggu publikasi resmi dari pengawas/guru.
				</div>
			{/if}

			<!-- Informasi Rincian Pengerjaan (Durasi, Ragu-ragu, Terakhir dijawab) -->
			<div class="bg-muted/20 border border-border/80 rounded-2xl p-5 space-y-3">
				<h4 class="text-xs font-bold uppercase tracking-wider text-muted-foreground">
					Informasi Rincian Pengerjaan
				</h4>
				<div class="grid grid-cols-1 sm:grid-cols-3 gap-4 text-xs">
					<div class="bg-card/50 border border-border/60 rounded-xl p-3.5 space-y-1">
						<div class="text-muted-foreground font-medium flex items-center gap-1.5">
							<span>⏱️</span> <span>Durasi pengerjaan:</span>
						</div>
						<div class="text-sm font-bold text-foreground">
							{formatDurationIndo(computedDurationSeconds)}
						</div>
					</div>

					<div class="bg-card/50 border border-border/60 rounded-xl p-3.5 space-y-1">
						<div class="text-muted-foreground font-medium flex items-center gap-1.5">
							<span>• 🚩</span> <span>Ragu-ragu:</span>
						</div>
						<div class="text-sm font-bold text-foreground">
							{computedDoubtCount > 0 ? `Ya (${computedDoubtCount} butir)` : 'Tidak'}
						</div>
					</div>

					<div class="bg-card/50 border border-border/60 rounded-xl p-3.5 space-y-1">
						<div class="text-muted-foreground font-medium flex items-center gap-1.5">
							<span>• 📅</span> <span>Terakhir dijawab:</span>
						</div>
						<div class="text-sm font-bold text-foreground">
							{formatSubmissionTimestamp(computedLastAnsweredAt)}
						</div>
					</div>
				</div>
			</div>

			<!-- Tombol Aksi: Buka Pembahasan (jika ada) & Kembali ke Dasbor -->
			<div class="flex flex-col sm:flex-row items-center gap-3 pt-3 border-t border-border">
				{#if canOpenExplanation}
					<button 
						onclick={onExplain}
						class="w-full sm:w-auto px-7 py-3.5 rounded-xl bg-indigo-600 hover:bg-indigo-700 active:bg-indigo-800 dark:bg-indigo-600 dark:hover:bg-indigo-500 text-white font-bold text-sm transition-all shadow shadow-indigo-600/25 flex items-center justify-center gap-2 cursor-pointer">
						<BookOpen class="w-4 h-4" />
						<span>Buka Pembahasan & Lembar Jawaban Lengkap</span>
					</button>
				{/if}

				<button 
					onclick={() => goto('/student/dashboard')}
					class="w-full sm:w-auto px-6 py-3.5 rounded-xl bg-muted border border-border hover:bg-muted/80 text-foreground font-bold text-sm transition-all cursor-pointer flex items-center justify-center gap-2">
					<ArrowLeft class="w-4 h-4" />
					<span>Kembali ke Dasbor</span>
				</button>
			</div>
		</div>
	{:else}
		<!-- Token Input & Tombol Konfirmasi (Hanya jika kesempatan pengerjaan masih tersedia) -->
		<div class="bg-card border border-border rounded-2xl p-6 shadow-sm space-y-5">
			{#if tokenError}
				<div class="p-4 rounded-xl bg-destructive/10 border border-destructive/20 text-destructive text-xs font-semibold flex items-center gap-2.5 animate-shake">
					<ShieldAlert class="w-4 h-4 shrink-0" />
					<span>{tokenError}</span>
				</div>
			{/if}

			{#if needsToken}
				<div class="space-y-2 max-w-md">
					<label for="confirmation-token-input" class="block text-xs font-bold uppercase tracking-wider text-foreground">
						Token Ujian <span class="text-primary">* (Wajib Diisi)</span>
					</label>
					<p class="text-xs text-muted-foreground">
						Masukkan 6 karakter kode token yang diumumkan oleh guru/pengawas di ruangan ujian:
					</p>
					<input 
						id="confirmation-token-input"
						type="text" 
						bind:value={inputToken} 
						placeholder="CONTOH: AB12CD" 
						class="w-full px-4 py-3.5 rounded-xl border border-input bg-background text-foreground tracking-widest uppercase font-mono text-center text-lg font-extrabold focus:outline-none focus:ring-2 focus:ring-primary/50 transition-shadow"
						autocomplete="off"
						maxlength="10"
					/>
				</div>
			{/if}

			<div class="flex flex-col sm:flex-row items-center gap-3 pt-2 border-t border-border">
				<button 
					onclick={onStart}
					disabled={isStartingSession || needsToken && !inputToken.trim()}
					class="w-full sm:w-auto px-8 py-3.5 rounded-xl bg-primary hover:bg-primary/90 text-primary-foreground font-bold text-sm transition-all shadow-md flex items-center justify-center gap-2 cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed"
				>
					{#if isStartingSession}
						<div class="w-4 h-4 border-2 border-current border-t-transparent rounded-full animate-spin"></div>
						<span>Mempersiapkan Lembar Ujian...</span>
					{:else}
						<span>{examInfo?.participant_status === 'started' ? 'Lanjutkan Mengerjakan Ujian' : 'Mulai Kerjakan Ujian Sekarang'}</span>
						<ArrowRight class="w-4 h-4" />
					{/if}
				</button>

				<button 
					onclick={() => goto('/student/dashboard')}
					class="w-full sm:w-auto px-6 py-3.5 rounded-xl bg-muted border border-border hover:bg-muted/80 text-foreground font-semibold text-sm transition-all cursor-pointer">
					Kembali ke Dasbor
				</button>
			</div>
		</div>
	{/if}
</div>
