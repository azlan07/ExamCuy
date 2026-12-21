<script lang="ts">
	import ExamResult from './ExamResult.svelte';
	import ExamConfirm from './ExamConfirm.svelte';
	import { parseStored } from '#lib/utils.ts';
	import { onMount, onDestroy } from 'svelte';
	import { page } from '$app/state';
	import { authStore } from '#lib';
	import { goto, beforeNavigate } from '$app/navigation';
	import { startProctor, enterFullscreen, fullscreenSupported, isFullscreen, type Verdict } from '#lib/lockdown.ts';
	import { Clock, ShieldAlert, Activity, Send, ArrowRight, ArrowLeft } from 'lucide-svelte';
	import * as Alert from '#lib/components/shadcn/ui/alert/index.ts';
	import * as AlertDialog from '#lib/components/shadcn/ui/alert-dialog/index.ts';
	import { Button } from '#lib/components/shadcn/ui/button/index.ts';
	import { getApiUrl } from '#lib/config.js';
	import { toast } from 'svelte-sonner';

	let examId = $derived(page.params.id);

	let exam = $state<any>(null);
	let questions = $state<any[]>([]);
	let durationSec = $state(0);
	
	let currentQuestionIndex = $state(0);
	let q = $derived(questions[currentQuestionIndex] || {});
	let answers = $state<Record<string, any>>({});
	let doubtful = $state<Record<string, boolean>>({});
	let timeSpent = $state<Record<string, number>>({});
	let loading = $state(true);
	let errorMsg = $state('');

	// Confirmation page states
	let isConfirmed = $state(false);
	let examInfo = $state<any>(null);
	let tokenError = $state('');
	let isStartingSession = $state(false);

	let isViewingResult = $state(false);
	let examResult = $state<any>(null);
	let resultQuestions = $state<any[]>([]);
	let resultVisibility = $state<string>('full_review');

	let localSyncStatus = $state<'synced' | 'syncing' | 'offline'>('synced');
	let lockdown = $state(false);
	let fullscreen = $state(true);
	let sessionActive = $state(false);
	// Old browsers may refuse fullscreen; without a way past, their student could never answer.
	let everFullscreen = false;
	let fullscreenRefused = $state(false);
	let fullscreenSkipped = $state(false);
	let needsFullscreen = $derived(sessionActive && lockdown && !fullscreen && !fullscreenSkipped && fullscreenSupported());

	function retryFullscreen() {
		enterFullscreen();
		setTimeout(() => fullscreenRefused = !everFullscreen && !isFullscreen(), 1500);
	}

	function skipFullscreen() {
		fullscreenSkipped = true;
		proctor?.report('fullscreen_unavailable');
	}
	let proctor: ReturnType<typeof startProctor> | null = null;
	let submitting = false;
	let finished = false;
	let deadline = 0;
	const unsubscribe: Array<() => void> = [];

	let timerInterval: any;
	let heartbeatInterval: any;
	const debounceMap = new Map<string, ReturnType<typeof setTimeout>>();
	let wsDisconnectInterval: any;
	let wsDisconnectDurationSec = $state(0);

	// Dialog state
	let alertDialogOpen = $state(false);
	let alertDialogTitle = $state('');
	let alertDialogDesc = $state('');
	let alertDialogConfirmText = $state('OK');
	let alertDialogCancelText = $state('Batal');
	let showCancelButton = $state(true);
	let onConfirmCallback = $state<() => void>(() => {});

	function showDialog(title: string, desc: string, confirmText = 'OK', cancelText = 'Batal', showCancel = true, onConfirm: () => void = () => {}) {
		alertDialogTitle = title;
		alertDialogDesc = desc;
		alertDialogConfirmText = confirmText;
		alertDialogCancelText = cancelText;
		showCancelButton = showCancel;
		onConfirmCallback = onConfirm;
		alertDialogOpen = true;
	}

	let tokenModalOpen = $state(false);
	let inputToken = $state('');

	// Derived evaluation & completion states
	let isLimitReached = $derived(examInfo
		? examInfo.cheated || examInfo.participant_status !== 'started' && (examInfo.attempts_count || 0) >= (examInfo.max_attempts || 1)
		: false);

	let canOpenExplanation = $derived(
		!!examResult &&
		examInfo?.show_result_after !== 'never' &&
		resultVisibility !== 'never'
	);

	// Keys carry the user id: lab computers are shared.
	const storageKey = (suffix: string) => `exam_${examId}_u_${authStore.user?.id}_${suffix}`;
	const answerKey = (qId: string) => storageKey(`q_${qId}`);

	function clearLocal() {
		const prefix = storageKey('');
		Object.keys(localStorage).filter((k) => k.startsWith(prefix)).forEach((k) => localStorage.removeItem(k));
	}

	// The server is the source of truth; only edits it never acknowledged override it.
	function restoreAnswers(saved: Record<string, any>, attempt: number) {
		if (localStorage.getItem(storageKey('attempt')) !== String(attempt)) {
			clearLocal();
			localStorage.setItem(storageKey('attempt'), String(attempt));
		}
		answers = {};
		doubtful = {};
		timeSpent = {};
		for (const item of questions) {
			const server = saved[item.id];
			if (server) {
				answers[item.id] = parseStored(server.answer);
				doubtful[item.id] = server.flagged;
			}
			timeSpent[item.id] = Math.max(server?.time_spent_seconds || 0, Number(localStorage.getItem(`${answerKey(item.id)}_time`)) || 0);
			if (localStorage.getItem(`${answerKey(item.id)}_dirty`)) {
				const local = localStorage.getItem(answerKey(item.id));
				if (local !== null) answers[item.id] = parseStored(local);
				doubtful[item.id] = localStorage.getItem(`${answerKey(item.id)}_doubt`) === 'true';
			}
		}
	}

	async function startExamSession(tokenStr?: string) {
		loading = true;
		errorMsg = '';
		try {
			const res = await authStore.authFetch(getApiUrl(`/api/v1/exams/${examId}/start`), {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: tokenStr ? JSON.stringify({ token: tokenStr }) : undefined
			});
			if (!res.ok) {
				const data = await res.json().catch(() => ({}));
				if (res.status === 401 && data.message === 'TOKEN_REQUIRED') {
					tokenModalOpen = true;
					loading = false;
					throw new Error('Token ujian diperlukan atau tidak valid');
				}
				throw new Error(data.message || 'Gagal memulai ujian');
			}
			const data = await res.json();
			exam = data.exam;
			questions = data.questions ?? [];
			durationSec = data.duration_sec;
			lockdown = !!data.lockdown;
			finished = false;
			restoreAnswers(data.answers ?? {}, data.attempt);
			currentQuestionIndex = 0;

			// Initialize WebSocket for this exam
			authStore.initWebSocket(examId);

			tokenModalOpen = false;
			isConfirmed = true;
			startTimers();
			sessionActive = true;
			setupAntiCheat();
		} catch (e: any) {
			errorMsg = e.message;
			throw e;
		} finally {
			loading = false;
		}
	}

	// The server only asks for the token when an attempt begins, not when it resumes.
	let needsToken = $derived(!!examInfo?.requires_token && examInfo.participant_status !== 'started');

	async function handleConfirmAndStart() {
		tokenError = '';
		if (needsToken && !inputToken.trim()) {
			tokenError = 'Harap masukkan token ujian yang diberikan oleh pengawas!';
			return;
		}

		if (examInfo?.lockdown) enterFullscreen();
		isStartingSession = true;
		try {
			await startExamSession(inputToken.trim().toUpperCase());
			isConfirmed = true;
		} catch (e: any) {
			tokenError = e.message || 'Gagal memulai ujian. Periksa token atau status ujian.';
		} finally {
			isStartingSession = false;
		}
	}

	onMount(async () => {
		unsubscribe.push(authStore.onWs('connect', () => syncPending()), authStore.onWs('answer_ack', (ack) => handleAck(ack)), authStore.onWs('force_submit', (data) => handleForceSubmit(data)));

		const mode = page.url.searchParams.get('mode');

		try {
			// 1. Fetch Exam Overview for confirmation page
			const resInfo = await authStore.authFetch(getApiUrl(`/api/v1/exams/${examId}`));
			if (!resInfo.ok) {
				const err = await resInfo.json().catch(() => ({}));
				throw new Error(err.message || 'Gagal memuat informasi ujian');
			}
			examInfo = await resInfo.json();

			// 2. If student is actively in the middle of a session and resuming during take mode:
			if (examInfo.participant_status === 'started' && mode === 'take') {
				isConfirmed = true;
				await startExamSession();
				return;
			}

			// 3. Pre-load exam results if student already submitted or in result mode
			if (examInfo.has_submitted || examInfo.cheated || examInfo.participant_status !== 'started' && examInfo.attempts_count >= examInfo.max_attempts || mode === 'result') {
				try {
					const resResult = await authStore.authFetch(getApiUrl(`/api/v1/exams/${examId}/result`));
					if (resResult.ok) {
						const resultData = await resResult.json();
						examResult = resultData.result;
						resultQuestions = resultData.questions || [];
						exam = { 
							title: resultData.exam_title || examInfo.title, 
							passing_score: resultData.passing_score ?? examInfo.passing_score, 
							max_grade: resultData.max_grade ?? examInfo.max_grade ?? 100,
							show_explanation: resultData.show_explanation 
						};
						resultVisibility = resultData.result_visibility || 'full_review';
						if (resultData.participant) {
							if (!examInfo.participant_submitted_at && resultData.participant.submitted_at) {
								examInfo.participant_submitted_at = resultData.participant.submitted_at;
							}
							if (!examInfo.participant_started_at && resultData.participant.started_at) {
								examInfo.participant_started_at = resultData.participant.started_at;
							}
						}
					}
				} catch {
					// Fall through: student sees confirmation without detailed result if not yet available
				}
			}

			// Always show confirmation page first!
			isViewingResult = false;
			isConfirmed = false;
			loading = false;
		} catch (e: any) {
			errorMsg = e.message || 'Gagal memuat informasi ujian';
			loading = false;
		}
	});

	function stopSession() {
		clearInterval(timerInterval);
		clearInterval(heartbeatInterval);
		clearInterval(wsDisconnectInterval);
		debounceMap.forEach((timer) => clearTimeout(timer));
		debounceMap.clear();
		sessionActive = false;
		proctor?.stop();
		proctor = null;
		if (typeof window !== 'undefined') window.removeEventListener('keydown', handleKeyDown);
	}

	onDestroy(() => {
		stopSession();
		unsubscribe.forEach((off) => off());
		// Disconnect WS from exam room
		if (authStore.token) {
			authStore.initWebSocket();
		}
	});

	function startTimers() {
		// Count down to a fixed instant: background tabs throttle intervals.
		deadline = Date.now() + durationSec * 1000;
		timerInterval = setInterval(() => {
				const left = Math.max(0, Math.round((deadline - Date.now()) / 1000));
				const elapsed = Math.max(0, durationSec - left);
				durationSec = left;
				if (q && q.id && elapsed > 0) {
					timeSpent[q.id] = (timeSpent[q.id] || 0) + elapsed;
					localStorage.setItem(`${answerKey(q.id)}_time`, String(timeSpent[q.id]));
				}
				if (left === 0) {
					clearInterval(timerInterval);
					autoSubmit();
				}
		}, 1000);

		// Heartbeat every 30 seconds
		heartbeatInterval = setInterval(() => {
			authStore.sendWsEvent('heartbeat', {});
		}, 30000);

		// Monitor WebSocket connection drop duration
		wsDisconnectInterval = setInterval(() => {
				if (!authStore.wsConnected) {
					wsDisconnectDurationSec++;
				if (wsDisconnectDurationSec === 180) { // 3 minutes
					showDialog(
						'Koneksi Terputus!', 
						'Koneksi internet Anda ke server ujian terputus selama 3 menit. Silakan periksa jaringan Anda. Jawaban Anda tetap aman tersimpan secara lokal dan akan disinkronisasikan saat koneksi kembali pulih.', 
						'Tutup', 
						'', 
						false
					);
					}
				} else {
					wsDisconnectDurationSec = 0;
				}
		}, 1000);
	}

	// Everything is written locally on change; "dirty" marks what the server has not confirmed.
	function sendAnswer(qId: string) {
		const sent = authStore.sendWsEvent('sync_answer', {
			q_id: qId,
			answer: JSON.stringify(answers[qId] !== undefined ? answers[qId] : ''),
			flagged: doubtful[qId] || false,
			time_spent_seconds: timeSpent[qId] || 0
		});
		if (!sent) localSyncStatus = 'offline';
	}

	function markDirty(qId: string) {
		localStorage.setItem(`${answerKey(qId)}_dirty`, '1');
		localSyncStatus = 'syncing';
	}

	const dirtyQuestions = () => questions.filter((item) => localStorage.getItem(`${answerKey(item.id)}_dirty`));

	function syncPending() {
		dirtyQuestions().forEach((item) => sendAnswer(item.id));
	}

	function handleAck(ack: { q_id: string; saved: boolean }) {
		if (!ack.saved) {
			localSyncStatus = 'offline';
			return;
		}
		// A newer edit is still waiting for its debounce; keep it marked.
		if (!debounceMap.has(ack.q_id)) localStorage.removeItem(`${answerKey(ack.q_id)}_dirty`);
		if (dirtyQuestions().length === 0) localSyncStatus = 'synced';
	}

	function handleKeyDown(e: KeyboardEvent) {
		const target = e.target as HTMLElement;
		if (target && (target.tagName === 'INPUT' || target.tagName === 'TEXTAREA' || target.isContentEditable)) {
			return;
		}
		if (e.key === 'ArrowRight' || e.key === 'PageDown') {
			if (currentQuestionIndex < questions.length - 1) {
				currentQuestionIndex++;
				e.preventDefault();
			}
		} else if (e.key === 'ArrowLeft' || e.key === 'PageUp') {
			if (currentQuestionIndex > 0) {
				currentQuestionIndex--;
				e.preventDefault();
			}
		}
	}

	function setupAntiCheat() {
		window.addEventListener('keydown', handleKeyDown);
		proctor = startProctor({
			lockdown,
			storageKey: storageKey('violations'),
			send: async (body) => {
				const res = await authStore.authFetch(getApiUrl(`/api/v1/exams/${examId}/violation`), {
					method: 'POST',
					headers: { 'Content-Type': 'application/json' },
					body: JSON.stringify(body),
					keepalive: true,
					signal: AbortSignal.timeout(10000)
				});
				// A rejected report would be rejected forever; only retry server and network errors.
				if (res.status >= 500 || res.status === 429) throw new Error('retry');
				return res.json();
			},
			onVerdict: handleVerdict,
			onFullscreen: (active) => {
				fullscreen = active;
				everFullscreen ||= active;
			}
		});
	}

	function handleVerdict(verdict: Verdict) {
		if (finished) return;
		if (verdict.terminated) return endAsCheating();
		if (verdict.strike && verdict.lockdown) {
			showDialog(
				`Peringatan ${verdict.count} dari ${verdict.max}`,
				`Anda terdeteksi keluar dari halaman ujian dan pengawas sudah diberi tahu. Pada pelanggaran ke-${verdict.max}, ujian ditutup otomatis dan ditandai curang.`,
				'Kembali ke Ujian', '', false, () => enterFullscreen()
			);
		}
	}

	function endAsCheating() {
		finished = true;
		stopSession();
		clearLocal();
		showDialog('Ujian Ditutup: Terdeteksi Curang', 'Anda keluar dari halaman ujian 3 kali. Jawaban yang tersimpan sudah dikumpulkan. Hubungi pengawas bila ini keliru.', 'Ke Dasbor', '', false, () => goto('/student/dashboard'));
	}

	// The browser's back button must not silently leave a locked exam.
	beforeNavigate((navigation) => {
		if (navigation.shallow && navigation.type === 'goto') return;
		if (sessionActive && lockdown && !finished && !navigation.willUnload) navigation.cancel();
	});

	function handleAnswerChange(qId: string, value: any) {
		answers[qId] = value;
		localStorage.setItem(answerKey(qId), JSON.stringify(value));
		markDirty(qId);

		const existingTimer = debounceMap.get(qId);
		if (existingTimer) clearTimeout(existingTimer);
		debounceMap.set(
			qId,
			setTimeout(() => {
				debounceMap.delete(qId);
				sendAnswer(qId);
			}, 1200)
		);
	}

	function handleDoubtChange(qId: string, value: boolean) {
		doubtful[qId] = value;
		localStorage.setItem(`${answerKey(qId)}_doubt`, value ? 'true' : 'false');
		markDirty(qId);
		sendAnswer(qId);
	}

	// Watch question index changes to sync previous question's time spent and state
	let previousQId = $state<string | null>(null);
	$effect(() => {
		const currentQ = questions[currentQuestionIndex];
		const currentQId = currentQ?.id;
		
		if (previousQId && previousQId !== currentQId && (answers[previousQId] !== undefined || doubtful[previousQId])) {
			sendAnswer(previousQId);
		}
		
		previousQId = currentQId || null;
	});

	// The server has already submitted the attempt when this arrives.
	function handleForceSubmit(data: { reason?: string }) {
		finished = true;
		stopSession();
		clearLocal();
		showDialog('Ujian Dikumpulkan Pengawas', data?.reason ?? 'Pengawas telah mengumpulkan ujian Anda.', 'Ke Dasbor', '', false, () => goto('/student/dashboard'));
	}

	async function autoSubmit() {
		// Send at once: the server only accepts late answers for a few seconds.
		await performSubmit();
	}

	function handleSubmit() {
		showDialog(
			'Kumpulkan Ujian', 
			'Apakah Anda yakin ingin menyelesaikan ujian ini? Anda tidak akan dapat mengubah jawaban setelah dikumpulkan.', 
			'Ya, Kumpulkan', 
			'Batal', 
			true, 
			async () => {
				await performSubmit();
			}
		);
	}

	async function performSubmit() {
		if (submitting || finished) return;
		submitting = true;
		try {
			await proctor?.flush();
			if (finished) return;
			const payload = {
				detailed_answers: {} as Record<string, { answer: string; flagged: boolean; time_spent_seconds: number }>
			};
			// Only what was touched: an empty value must not overwrite a saved answer.
			for (const item of questions) {
				if (answers[item.id] === undefined && !doubtful[item.id]) continue;
				payload.detailed_answers[item.id] = {
					answer: JSON.stringify(answers[item.id] !== undefined ? answers[item.id] : ''),
					flagged: doubtful[item.id] || false,
					time_spent_seconds: timeSpent[item.id] || 0
				};
			}
			const res = await authStore.authFetch(getApiUrl(`/api/v1/exams/${examId}/submit`), {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify(payload),
				signal: AbortSignal.timeout(20000)
			});
			const data = await res.json().catch(() => ({}));
			if (!res.ok) throw new Error(data.message || `server menolak (${res.status})`);

			finished = true;
			stopSession();
			clearLocal();
			showDialog(
				'Berhasil',
				data.late ? 'Waktu sudah lewat. Jawaban yang tersimpan sebelum batas waktu telah dikumpulkan.' : 'Ujian berhasil dikirim!',
				'Ke Dasbor', '', false, () => goto('/student/dashboard')
			);
		} catch (e: any) {
			// Nothing is deleted: the answers stay on this device until the server confirms.
			showDialog('Gagal Mengirim', `Ujian BELUM terkirim: ${e.message}. Jawaban Anda masih tersimpan.`, 'Coba Lagi', 'Tutup', true, () => performSubmit());
		} finally {
			submitting = false;
		}
	}

	function formatTime(seconds: number) {
		const h = Math.floor(seconds / 3600);
		const m = Math.floor(seconds % 3600 / 60);
		const s = seconds % 60;
		return `${h.toString().padStart(2, '0')}:${m.toString().padStart(2, '0')}:${s.toString().padStart(2, '0')}`;
	}
</script>

<svelte:head>
	<title>Mengerjakan Ujian - Examify</title>
</svelte:head>

<AlertDialog.Root bind:open={alertDialogOpen}>
	<AlertDialog.Content class="max-w-md">
		<AlertDialog.Header>
			<AlertDialog.Title>{alertDialogTitle}</AlertDialog.Title>
			<AlertDialog.Description>{alertDialogDesc}</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			{#if showCancelButton}
				<AlertDialog.Cancel>{alertDialogCancelText}</AlertDialog.Cancel>
			{/if}
			<AlertDialog.Action onclick={() => { alertDialogOpen = false; onConfirmCallback(); }}>{alertDialogConfirmText}</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>

<div class="space-y-6 w-full py-2">
	{#if loading}
		<div class="text-center py-20 text-muted-foreground">Mempersiapkan lembar ujian...</div>
	{:else if isViewingResult}
		<ExamResult {exam} {examResult} {resultQuestions} {resultVisibility} onBack={() => { isViewingResult = false; isConfirmed = false; }} />
	{:else if errorMsg}
		<div class="flex items-center justify-center p-6">
			<Alert.Root variant="destructive" class="max-w-2xl bg-destructive/5">
				<ShieldAlert class="h-5 w-5" />
				<Alert.Title>Akses Ditolak</Alert.Title>
				<Alert.Description class="space-y-4 mt-2">
					<p>{errorMsg}</p>
					<Button variant="destructive" size="sm" onclick={() => goto('/student/dashboard')} class="mt-4">
						Kembali ke Dasbor
					</Button>
				</Alert.Description>
			</Alert.Root>
		</div>
	{:else if !isConfirmed}
		<ExamConfirm {examId} {examInfo} {examResult} {resultQuestions} {isLimitReached} {needsToken} {canOpenExplanation} {tokenError} {isStartingSession} bind:inputToken
			onStart={handleConfirmAndStart} onExplain={() => { isViewingResult = true; isConfirmed = true; }} />
	{:else}
		{#if !authStore.wsConnected || !authStore.backendConnected}
			<div class="bg-amber-500/15 border border-amber-500/30 text-amber-900 dark:text-amber-200 px-4 py-3 rounded-2xl text-xs flex items-center justify-between shadow-sm animate-pulse">
				<div class="flex items-center space-x-2.5">
					<Activity class="h-4 w-4 text-amber-600 dark:text-amber-400 shrink-0" />
					<span><strong>Koneksi Jaringan Terputus:</strong> Jawaban Anda tetap tersimpan otomatis di perangkat dan akan disinkronkan ke server saat jaringan kembali pulih.</span>
				</div>
				<span class="text-xs font-mono font-bold bg-amber-500/20 px-2.5 py-1 rounded-lg">Terputus</span>
			</div>
		{/if}

		<!-- Header Banner -->
		<div class="bg-card border border-border rounded-2xl p-6 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 shadow-sm sticky top-4 z-10">
			<div>
				<h1 class="text-xl font-bold text-foreground">{exam.title}</h1>
				<div class="text-xs text-muted-foreground flex items-center space-x-4 mt-2">
					<div class="flex items-center space-x-1">
						<Clock class="h-3.5 w-3.5" />

						<span
							class="font-mono text-sm font-bold {durationSec < 300 ? 'text-red-500 animate-pulse' : 'text-primary'}"
						>{formatTime(durationSec)}</span>
					</div>

					<div
						role="status"
						class="flex items-center space-x-1.5 bg-muted/40 px-3 py-1.5 rounded-lg border border-border"
					>
						<span
							class="h-2 w-2 rounded-full {localSyncStatus === 'synced'
								? 'bg-emerald-500'
								: localSyncStatus === 'offline' ? 'bg-red-500' : 'bg-amber-500 animate-pulse'}"
						></span>

						<span>
							{localSyncStatus === 'synced'
								? 'Tersimpan di server'
								: localSyncStatus === 'offline' ? 'Hanya di perangkat ini' : 'Menyimpan...'}
						</span>
					</div>
				</div>
			</div>
			
			<div class="flex items-center space-x-3">
				<!-- Backend Connection status -->
				<div class="flex items-center space-x-1.5 px-3 py-2 rounded-xl text-xs font-bold bg-muted/65 border border-border">
					<span class="relative flex h-2 w-2">
						{#if authStore.backendConnected}
							<span class="animate-ping absolute inline-flex h-full w-full rounded-full bg-emerald-400 opacity-75"></span>
							<span class="relative inline-flex rounded-full h-2 w-2 bg-emerald-500"></span>
						{:else}
							<span class="relative inline-flex rounded-full h-2 w-2 bg-rose-500"></span>
						{/if}
					</span>
					<span class={authStore.backendConnected ? 'text-emerald-600 dark:text-emerald-400' : 'text-rose-500'}>
						{authStore.backendConnected ? 'Connected' : 'Disconnected'}
					</span>
				</div>

				<button onclick={handleSubmit} class="px-6 py-2.5 rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white font-semibold text-sm transition-all shadow-lg flex items-center space-x-2">
					<Send class="h-4 w-4" />
					<span>Kumpulkan Ujian</span>
				</button>
			</div>
		</div>

		<div class="grid grid-cols-1 lg:grid-cols-4 gap-6">
			<!-- Main Content -->
			<div class="lg:col-span-3">
				<div class="bg-card border border-border rounded-2xl p-6 shadow-sm space-y-6">
					
					<div class="flex items-center justify-between border-b border-border pb-4">
						<span class="text-xs font-bold text-primary uppercase tracking-wider">Pertanyaan {currentQuestionIndex + 1} dari {questions.length}</span>
						<span class="text-xs text-muted-foreground">{q.points} Poin</span>
					</div>

					<div class="bg-muted/40 p-5 rounded-xl border border-border space-y-4">
						{#if q.title}
							<h3 class="font-bold text-sm text-foreground">{q.title}</h3>
						{/if}
						<div class="text-sm text-foreground html-content prose prose-sm dark:prose-invert">
							{@html q.content}
										{#if q.explanation}
											<div class="mt-2 text-xs text-muted-foreground border-l-4 border-primary pl-3 html-content"><strong>Pembahasan:</strong> {@html q.explanation}</div>
										{/if}
						</div>
					</div>

					<!-- Question Types -->
					<div class="space-y-4">
						{#if q.type === 'multiple_choice'}
							{#if q.options && q.options.length > 0}
								<div class="grid grid-cols-1 gap-3">
									{#each q.options as option, optIdx}
										<button 
											onclick={() => handleAnswerChange(q.id, option.id)}
											aria-pressed={answers[q.id] === option.id}
											class="w-full p-4 border rounded-2xl text-left text-sm transition-all duration-200 cursor-pointer flex items-center justify-between
												{answers[q.id] === option.id 
													? 'bg-primary/10 border-primary text-primary shadow-sm ring-2 ring-primary/20' 
													: 'bg-card border-border hover:bg-muted/40 text-foreground'}">
											<div class="flex items-center space-x-3.5">
												<span class="font-bold border border-current rounded-xl h-7 w-7 flex items-center justify-center text-xs shrink-0
													{answers[q.id] === option.id ? 'bg-primary text-primary-foreground border-primary' : 'bg-muted/50'}">
													{String.fromCharCode(65 + optIdx)}
												</span>
												<span class="html-content prose prose-sm dark:prose-invert">{@html option.text}</span>
											</div>
											{#if answers[q.id] === option.id}
												<span class="h-3 w-3 rounded-full bg-primary ring-4 ring-primary/20 shrink-0"></span>
											{/if}
										</button>
									{/each}
								</div>
							{:else}
								<div class="p-5 rounded-2xl border border-dashed border-amber-500/40 bg-amber-500/10 text-amber-700 dark:text-amber-300 text-xs flex items-center gap-3">
									<ShieldAlert class="h-5 w-5 shrink-0 text-amber-600" />
									<span>Pilihan jawaban (ABCD) untuk butir soal ini belum tersedia atau sedang disiapkan oleh pengawas.</span>
								</div>
							{/if}
						
						{:else if q.type === 'essay' || q.type === 'short_answer'}
							<textarea 
								class="w-full min-h-[200px] p-4 rounded-xl border border-border bg-muted/20 text-foreground text-sm focus:ring-2 focus:ring-primary focus:outline-none" 
								placeholder="Ketik jawaban Anda di sini..."
								value={answers[q.id] || ''}
								oninput={(e) => handleAnswerChange(q.id, e.currentTarget.value)}
							></textarea>
						
						{:else if q.type === 'matching'}
							<div class="space-y-4">
								<p class="text-xs text-muted-foreground">Pilih pasangan yang tepat untuk setiap item di bawah ini:</p>
								{#each q.match_pairs as pair}
									<div class="flex items-center justify-between bg-muted/20 p-3 rounded-lg border border-border gap-4">
										<span class="text-sm font-medium w-1/2 break-words">{@html pair.left_text}</span>
										<select 
											aria-label="Pasangan untuk {pair.left_text}"
											class="w-1/2 min-w-0 p-2 rounded border border-border bg-card text-sm"
											value={answers[q.id]?.[pair.left_text] || ''}
											onchange={(e) => {
												const val = e.currentTarget.value;
												const current = answers[q.id] || {};
												current[pair.left_text] = val;
												handleAnswerChange(q.id, current);
											}}
										>
											<option value="" disabled selected>-- Pilih Pasangan --</option>
											<!-- Use the shuffled match pairs' right text -->
											{#each q.match_pairs as optPair}
												<option value={optPair.right_text}>{optPair.right_text}</option>
											{/each}
										</select>
									</div>
								{/each}
							</div>
						{/if}
					</div>

					<!-- Navigation buttons -->
					<div class="flex flex-wrap justify-between items-center gap-3 pt-6 border-t border-border mt-8">
						<button 
							onclick={() => currentQuestionIndex = Math.max(0, currentQuestionIndex - 1)}
							disabled={currentQuestionIndex === 0}
							class="px-5 py-2.5 rounded-xl bg-muted border border-border hover:bg-muted/80 text-foreground text-sm font-semibold disabled:opacity-40 transition-all cursor-pointer">
							Sebelumnya
						</button>

						<label class="flex items-center space-x-2 cursor-pointer bg-amber-500/10 hover:bg-amber-500/20 text-amber-600 dark:text-amber-400 border border-amber-500/30 px-4 py-2 rounded-xl font-bold text-sm transition-all">
							<input type="checkbox" 
								checked={doubtful[q.id] || false}
								onchange={(e) => handleDoubtChange(q.id, e.currentTarget.checked)}
								class="accent-amber-500 h-4 w-4 rounded border-amber-500 focus:ring-amber-500 cursor-pointer" />
							<span>Ragu-ragu</span>
						</label>

						<button 
							onclick={() => currentQuestionIndex = Math.min(questions.length - 1, currentQuestionIndex + 1)}
							disabled={currentQuestionIndex === questions.length - 1}
							class="px-5 py-2.5 rounded-xl bg-muted border border-border hover:bg-muted/80 text-foreground text-sm font-semibold disabled:opacity-40 transition-all cursor-pointer">
							Selanjutnya
						</button>
					</div>

				</div>
			</div>

			<!-- Sidebar -->
			<div class="lg:col-span-1 space-y-6">
				<div class="bg-card border border-border rounded-2xl p-5 shadow-sm space-y-4">
					<h3 class="text-xs font-bold uppercase tracking-wider border-b border-border pb-3">Navigasi Soal</h3>
					<div class="grid grid-cols-5 gap-2">
						{#each questions as q, i}
							<button 
								onclick={() => currentQuestionIndex = i}
								class="aspect-square text-xs font-bold rounded-lg flex items-center justify-center transition-all border relative overflow-hidden
									{currentQuestionIndex === i 
										? 'bg-primary text-primary-foreground border-primary shadow-md' 
										: answers[q.id] && (typeof answers[q.id] === 'string' ? answers[q.id].length > 0 : Object.keys(answers[q.id]).length > 0)
											? 'bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 border-emerald-500/30' 
											: 'bg-muted/40 text-foreground border-border hover:bg-muted/80'}">
								{#if doubtful[q.id]}
									<div class="absolute top-0 right-0 w-0 h-0 border-t-[14px] border-l-[14px] border-t-amber-500 border-l-transparent"></div>
								{/if}
								{i + 1}
							</button>
						{/each}
					</div>

					<div
						class="pt-4 border-t border-border space-y-2 text-xs"
					>
						<div class="flex items-center space-x-2">
							<span
								class="w-3 h-3 rounded bg-emerald-500/10 border border-emerald-500/30"
							></span><span>Sudah Dijawab</span>
						</div>

						<div class="flex items-center space-x-2">
							<div
								class="w-3 h-3 border border-border rounded relative overflow-hidden bg-muted/30"
							>
								<div
									class="absolute top-0 right-0 w-0 h-0 border-t-[8px] border-l-[8px] border-t-amber-500 border-l-transparent"
								></div>
							</div>

							<span>Ragu-ragu</span>
						</div>
						<div class="flex items-center space-x-2"><span class="w-3 h-3 rounded bg-muted/30 border border-border"></span><span>Belum Dijawab</span></div>
						<div class="flex items-center space-x-2"><span class="w-3 h-3 rounded bg-primary border border-primary"></span><span>Posisi Saat Ini</span></div>
					</div>
				</div>

				<div class="bg-card border border-border rounded-2xl p-5 shadow-sm space-y-3">
					<h3 class="text-xs font-bold uppercase tracking-wider text-primary flex items-center">
						<ShieldAlert class="h-4 w-4 mr-1.5" />
						<span>Pengawasan Aktif</span>
					</h3>
					<p class="text-xs text-muted-foreground">
						{lockdown
							? 'Mode terkunci: keluar dari layar ujian 3 kali menutup ujian dan menandai Anda curang.'
							: 'Perpindahan tab dan aplikasi dicatat serta dilaporkan ke pengawas.'}
					</p>
				</div>
			</div>
		</div>
	{/if}
</div>

{#if needsFullscreen && !alertDialogOpen}
	<div class="fixed inset-0 z-40 flex items-center justify-center bg-background p-6" role="alertdialog" aria-modal="true" aria-label="Kembali ke layar penuh">
		<div class="max-w-sm text-center space-y-4">
			<ShieldAlert class="w-10 h-10 text-destructive mx-auto" />
			<h2 class="text-lg font-bold">Ujian harus layar penuh</h2>
			<p class="text-sm text-muted-foreground">Soal disembunyikan sampai Anda kembali ke layar penuh.</p>
			<button onclick={retryFullscreen} class="w-full py-3 rounded-xl bg-primary text-primary-foreground font-semibold cursor-pointer">Masuk Layar Penuh</button>
			{#if fullscreenRefused}
				<p class="text-sm text-muted-foreground">Browser ini menolak layar penuh. Anda boleh lanjut; pengawas diberi tahu.</p>
				<button onclick={skipFullscreen} class="w-full py-3 rounded-xl border border-border font-semibold cursor-pointer">Lanjutkan Tanpa Layar Penuh</button>
			{/if}
		</div>
	</div>
{/if}

{#if tokenModalOpen}
	<div class="fixed inset-0 z-50 flex items-center justify-center bg-black/60 backdrop-blur-sm p-4">
		<div class="bg-card rounded-2xl p-8 max-w-md w-full shadow-2xl border border-border">
			<h2 class="text-xl font-bold text-foreground mb-2 flex items-center gap-2">
				<ShieldAlert class="w-5 h-5 text-primary" /> Token Diperlukan
			</h2>
			<p class="text-sm text-muted-foreground mb-6">Ujian ini dilindungi. Silakan masukkan token akses yang diberikan oleh guru Anda untuk memulai.</p>
			
			<div class="space-y-4">
				<div>
					<label for="token-input" class="block text-xs font-bold uppercase tracking-wider text-muted-foreground mb-1.5">Token Ujian</label>
					<input 
						id="token-input"
						type="text" 
						bind:value={inputToken} 
						placeholder="Contoh: AB12CD" 
						class="w-full px-4 py-3 rounded-xl border border-input bg-background text-foreground tracking-widest uppercase font-mono text-center focus:outline-none focus:ring-2 focus:ring-primary/50 transition-shadow"
						autocomplete="off"
					/>
				</div>
				<button 
					onclick={() => { if (examInfo?.lockdown) enterFullscreen(); startExamSession(inputToken.toUpperCase()); }}
					disabled={loading || !inputToken}
					class="w-full py-3 rounded-xl bg-primary hover:bg-primary/90 text-primary-foreground font-semibold shadow-md transition-all disabled:opacity-50 disabled:cursor-not-allowed">
					{loading ? 'Memverifikasi...' : 'Mulai Ujian'}
				</button>
				<button 
					type="button"
					onclick={() => { tokenModalOpen = false; goto('/student/dashboard'); }}
					class="w-full py-2.5 rounded-xl bg-muted border border-border hover:bg-muted/80 text-foreground font-semibold text-xs transition-all cursor-pointer">
					Batal & Kembali ke Dasbor
				</button>
			</div>
		</div>
	</div>
{/if}
