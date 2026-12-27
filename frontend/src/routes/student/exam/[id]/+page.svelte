<script lang="ts">
	import ExamResult from './ExamResult.svelte';
	import ExamConfirm from './ExamConfirm.svelte';
	import RichText from '#lib/components/RichText.svelte';
	import { parseStored } from '#lib/utils.ts';
	import { onMount, onDestroy } from 'svelte';
	import { page } from '$app/state';
	import { authStore } from '#lib';
	import { goto, beforeNavigate } from '$app/navigation';
	import { startProctor, enterFullscreen, exitFullscreen, fullscreenSupported, isFullscreen, type Verdict } from '#lib/lockdown.ts';
	import { Clock, Megaphone, X, ShieldAlert, ArrowRight, ArrowLeft, Eye, EyeOff, LoaderCircle, Maximize } from 'lucide-svelte';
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
	let strikeCount = $state(0);

	const fontSizes = [1, 1.15, 1.35];
	let fontSize = $state(Number(localStorage.getItem('cuyexam_font')) || 0);
	function setFontSize(size: number) {
		fontSize = size;
		localStorage.setItem('cuyexam_font', String(size));
	}

	// Hiding the clock calms some students; the last five minutes are always shown.
	let timerHidden = $state(false);
	let lastMinutes = $derived(durationSec <= 300);

	// A half-filled table counts as unanswered, so the student is warned before submitting.
	const isAnswered = (item: any) => {
		const value = answers[item.id];
		if (typeof value === 'string') return value.trim().length > 0;
		const needed = item.type === 'true_false' ? item.options.length : item.type === 'matching' ? item.match_pairs.length : 1;
		return !!value && Object.keys(value).length >= needed;
	};
	let answeredCount = $derived(questions.filter(isAnswered).length);

	/** What the student would see on paper: the letter, or a tick for written answers. */
	function answerMark(item: any): string {
		if (!isAnswered(item)) return '';
		const index = item.type === 'multiple_choice' ? (item.options ?? []).findIndex((o: any) => o.id === answers[item.id]) : -1;
		return index >= 0 ? String.fromCharCode(65 + index) : '✓';
	}

	const escapeXml = (text: string) => text.replace(/[<>&'"]/g, (c) => `&#${c.charCodeAt(0)};`);
	let watermark = $derived.by(() => {
		const text = escapeXml(`${authStore.user?.name ?? ''} · ${authStore.user?.email ?? ''}`);
		const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="420" height="170"><text x="0" y="120" transform="rotate(-16 210 85)" font-family="sans-serif" font-size="17" font-weight="600">${text}</text></svg>`;
		return `url("data:image/svg+xml,${encodeURIComponent(svg)}")`;
	});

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

	let inputToken = $state('');

	// Derived evaluation & completion states
	let isLimitReached = $derived(examInfo
		? examInfo.cheated || examInfo.participant_status !== 'started' && (examInfo.attempts_count || 0) >= (examInfo.max_attempts || 1)
		: false);

	let canOpenExplanation = $derived(
		!!examResult &&
		examInfo?.show_result_after !== 'never' &&
		resultVisibility !== 'score_only'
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
		try {
			const res = await authStore.authFetch(getApiUrl(`/api/v1/exams/${examId}/start`), {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: tokenStr ? JSON.stringify({ token: tokenStr }) : undefined
			});
			if (!res.ok) {
				const data = await res.json().catch(() => ({}));
				if (res.status === 401 && data.message === 'TOKEN_REQUIRED') {
					throw new Error('Token salah. Periksa lagi kode dari pengawas.');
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

			isConfirmed = true;
			startTimers();
			sessionActive = true;
			setupAntiCheat();
		} finally {
			loading = false;
		}
	}

	// The server only asks for the token when an attempt begins, not when it resumes.
	let needsToken = $derived(!!examInfo?.requires_token && examInfo.participant_status !== 'started');

	async function handleConfirmAndStart() {
		tokenError = '';
		if (needsToken && !inputToken.trim()) {
			tokenError = 'Masukkan token dari pengawas dulu.';
			return;
		}

		if (examInfo?.lockdown) enterFullscreen();
		isStartingSession = true;
		try {
			await startExamSession(inputToken.trim().toUpperCase());
			isConfirmed = true;
		} catch (e: any) {
			tokenError = e.message || 'Ujian gagal dimulai. Coba lagi atau hubungi pengawas.';
			exitFullscreen();
		} finally {
			isStartingSession = false;
		}
	}

	// On a phone the page may be scrolled down; a new question starts at its top.
	$effect(() => {
		void currentQuestionIndex;
		if (isConfirmed) window.scrollTo(0, 0);
	});

	onMount(async () => {
		unsubscribe.push(authStore.onWs('connect', () => syncPending()), authStore.onWs('answer_ack', (ack) => handleAck(ack)), authStore.onWs('force_submit', (data) => handleForceSubmit(data)), authStore.onWs('session_replaced', handleReplaced), authStore.onWs('time_sync', handleTimeSync), authStore.onWs('announcement', (data) => (announcement = data)));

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
				if (durationSec > 300 && left <= 300) toast.warning('Sisa waktu 5 menit. Periksa soal yang belum dijawab.', { duration: 10000 });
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
		if (verdict.lockdown) strikeCount = verdict.count;
		if (verdict.strike && verdict.lockdown) {
			showDialog(
				`Peringatan ${verdict.count} dari ${verdict.max}`,
				`Anda keluar dari layar ujian dan pengawas sudah diberi tahu. Terlalu lama di luar juga dihitung. Pada pelanggaran ke-${verdict.max}, ujian ditutup dan ditandai curang.`,
				'Kembali ke Ujian', '', false, () => enterFullscreen()
			);
		}
	}

	function endAsCheating() {
		finished = true;
		stopSession();
		clearLocal();
		showDialog('Ujian Ditutup: Terdeteksi Curang', 'Batas 3 pelanggaran tercapai. Jawaban yang tersimpan sudah dikumpulkan. Hubungi pengawas bila ini keliru.', 'Ke Dasbor', '', false, () => goto('/student/dashboard'));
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

	function toggleOption(qId: string, optionId: string) {
		const picked: string[] = Array.isArray(answers[qId]) ? answers[qId] : [];
		handleAnswerChange(qId, picked.includes(optionId) ? picked.filter((id) => id !== optionId) : [...picked, optionId]);
	}

	let announcement = $state<{ message: string; time: string } | null>(null);

	// The proctor added time, or the connection came back: the server's clock wins.
	function handleTimeSync(data: { exam_id: string; remaining_sec: number; added_minutes: number }) {
		if (!sessionActive || data.exam_id !== examId) return;
		deadline = Date.now() + data.remaining_sec * 1000;
		durationSec = data.remaining_sec;
		if (data.added_minutes) toast.success(`Pengawas menambah waktu ${data.added_minutes} menit.`, { duration: 15000 });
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

	function handleReplaced() {
		if (!sessionActive || finished) return;
		stopSession();
		authStore.closeWebSocket();
		showDialog('Ujian dibuka di perangkat lain', 'Akun Anda membuka ujian ini di perangkat lain, jadi perangkat ini dihentikan. Pengawas sudah diberi tahu. Jawaban yang tersimpan tetap aman.', 'Ke Dasbor', '', false, () => goto('/student/dashboard'));
	}

	async function autoSubmit() {
		// Send at once: the server only accepts late answers for a few seconds.
		await performSubmit();
	}

	function handleSubmit() {
		const empty = questions.length - answeredCount;
		const unsure = questions.filter((item) => doubtful[item.id]).length;
		const notes = [empty && `${empty} soal belum dijawab`, unsure && `${unsure} soal masih ragu-ragu`].filter(Boolean).join(' dan ');
		showDialog(
			'Kumpulkan ujian?',
			`${notes ? `Masih ada ${notes}.` : 'Semua soal sudah dijawab.'} Setelah dikumpulkan, jawaban tidak bisa diubah.`,
			'Ya, Kumpulkan',
			'Periksa lagi',
			true,
			() => performSubmit()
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
	<title>{exam?.title || examInfo?.title || 'Ujian'} | cuyexam</title>
</svelte:head>

<AlertDialog.Root bind:open={alertDialogOpen}>
	<AlertDialog.Content>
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

{#if loading}
	<div class="flex min-h-screen items-center justify-center gap-3 text-sm text-muted-foreground">
		<LoaderCircle class="h-5 w-5 animate-spin text-primary" /> Menyiapkan lembar ujian...
	</div>
{:else if isViewingResult}
	<div class="mx-auto w-full max-w-5xl space-y-6 px-4 py-6 sm:px-6 sm:py-8">
		<ExamResult {exam} {examResult} {resultQuestions} {resultVisibility} onBack={() => { isViewingResult = false; isConfirmed = false; }} />
	</div>
{:else if errorMsg}
	<div class="flex min-h-screen items-center justify-center p-6">
		<div role="alert" class="w-full max-w-md rounded-3xl border border-border bg-card p-8 text-center shadow-sm">
			<ShieldAlert class="mx-auto h-9 w-9 text-destructive" />
			<h1 class="mt-4 text-xl font-bold">Ujian tidak bisa dibuka</h1>
			<p class="mt-2 text-sm text-muted-foreground">{errorMsg}</p>
			<Button class="mt-6 w-full" onclick={() => goto('/student/dashboard')}>Kembali ke dasbor</Button>
		</div>
	</div>
{:else if !isConfirmed}
	<ExamConfirm {examInfo} {examResult} {resultQuestions} {isLimitReached} {needsToken} {canOpenExplanation} {tokenError} {isStartingSession} bind:inputToken
		onStart={handleConfirmAndStart} onExplain={() => { isViewingResult = true; isConfirmed = true; }} />
{:else}
	<!-- print:hidden: a printed exam is a leaked exam. -->
	<div class="flex min-h-screen flex-col pb-20 lg:pb-0 print:hidden {lockdown ? 'select-none' : ''}" style="--question-size: {fontSizes[fontSize]}rem">
		<header class="sticky top-0 z-20 border-b border-border bg-card">
			<div class="mx-auto flex max-w-7xl flex-wrap items-center gap-x-4 gap-y-2 px-4 py-2.5 sm:px-6">
				<div class="min-w-0 flex-1">
					<h1 class="truncate text-base font-bold sm:text-lg">{exam.title}</h1>
					<p role="status" class="flex items-center gap-1.5 text-xs text-muted-foreground">
						<span class="h-1.5 w-1.5 rounded-full {localSyncStatus === 'synced' ? 'bg-emerald-600' : localSyncStatus === 'offline' ? 'bg-destructive' : 'bg-amber-500'}"></span>
						{localSyncStatus === 'synced' ? 'Tersimpan di server' : localSyncStatus === 'offline' ? 'Tersimpan di perangkat ini' : 'Menyimpan...'}
						{#if strikeCount}<span class="ml-2 font-semibold text-destructive">Pelanggaran {strikeCount} dari 3</span>{/if}
					</p>
				</div>

				<div class="order-3 flex w-full items-center justify-between gap-3 sm:order-none sm:w-auto">
					<div class="flex items-center rounded-xl border border-border" role="group" aria-label="Ukuran huruf soal">
						{#each ['kecil', 'sedang', 'besar'] as label, i}
							<button aria-label="Huruf {label}" aria-pressed={fontSize === i} onclick={() => setFontSize(i)}
								class="h-9 w-9 rounded-lg font-semibold transition-ui {['text-xs', 'text-sm', 'text-lg'][i]} {fontSize === i ? 'bg-primary/10 text-primary' : 'text-muted-foreground hover:text-foreground'}">A</button>
						{/each}
					</div>

					<div class="flex items-center gap-1 rounded-xl py-1 pr-1 pl-3 {lastMinutes ? 'bg-destructive/10 text-destructive' : 'bg-muted'}">
						<Clock class="h-4 w-4" />
						<span class="min-w-[5.2rem] text-center text-lg font-bold tabular-nums" aria-label="Sisa waktu">{timerHidden && !lastMinutes ? '••:••' : formatTime(durationSec)}</span>
						<button aria-label={timerHidden ? 'Tampilkan sisa waktu' : 'Sembunyikan sisa waktu'} disabled={lastMinutes} onclick={() => (timerHidden = !timerHidden)}
							class="flex h-8 w-8 items-center justify-center rounded-lg text-muted-foreground transition-ui hover:text-foreground disabled:invisible">
							{#if timerHidden}<Eye class="h-4 w-4" />{:else}<EyeOff class="h-4 w-4" />{/if}
						</button>
					</div>
				</div>

				<button onclick={handleSubmit} class="h-10 rounded-xl bg-primary px-4 text-sm font-semibold text-primary-foreground transition-ui hover:bg-primary/90 sm:px-5">
					<span class="sm:hidden" aria-hidden="true">Kumpulkan</span><span class="sr-only sm:not-sr-only">Kumpulkan Ujian</span>
				</button>
			</div>
			{#if !authStore.wsConnected || !authStore.backendConnected}
				<p role="status" class="bg-amber-500/15 px-4 py-2 text-center text-xs font-medium text-amber-900 dark:text-amber-200">
					Jaringan terputus. Teruskan mengerjakan: jawaban tersimpan di perangkat ini dan dikirim begitu tersambung lagi.
				</p>
			{/if}
			{#if announcement}
				<div role="alert" class="border-t border-border bg-primary/10">
					<div class="mx-auto flex max-w-7xl animate-fade-in items-start gap-3 px-4 py-2.5 sm:px-6">
						<Megaphone class="mt-0.5 h-5 w-5 shrink-0 text-primary" />
						<p class="min-w-0 flex-1 text-sm break-words"><span class="font-semibold">Pengumuman pengawas, {announcement.time}.</span> {announcement.message}</p>
						<button aria-label="Tutup pengumuman" onclick={() => (announcement = null)} class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg text-muted-foreground transition-ui hover:bg-card hover:text-foreground"><X class="h-4 w-4" /></button>
					</div>
				</div>
			{/if}
		</header>

		<div class="mx-auto grid w-full max-w-7xl flex-1 items-start gap-5 px-4 py-5 sm:px-6 lg:grid-cols-[minmax(0,1fr)_20rem]">
			<section class="relative overflow-hidden rounded-3xl border border-border bg-card shadow-sm" aria-label="Soal">
				<!-- The student's name across the question: a leaked photo shows who took it. -->
				<div class="pointer-events-none absolute inset-0 z-10 opacity-[0.055] dark:opacity-[0.08] dark:invert" style="background-image: {watermark}" aria-hidden="true"></div>

				{#key q.id}
					<div class="animate-fade-in p-5 sm:p-8">
						<div class="flex items-baseline justify-between gap-4">
							<h2 class="text-sm font-semibold text-primary">Pertanyaan {currentQuestionIndex + 1} dari {questions.length}</h2>
							<span class="text-xs text-muted-foreground">{q.points} poin</span>
						</div>

						{#if q.title}<h3 class="mt-4 font-semibold">{q.title}</h3>{/if}
						<RichText html={q.content} class="prose mt-4 max-w-[70ch] dark:prose-invert" />

						<div class="mt-7">
							{#if q.type === 'multiple_choice' || q.type === 'multiple_response'}
								{@const multiple = q.type === 'multiple_response'}
								{#if multiple}<p class="mb-3 text-sm text-muted-foreground">Jawaban benar bisa lebih dari satu. Pilihan yang salah mengurangi poin soal ini.</p>{/if}
								{#if q.options && q.options.length > 0}
									<div class="grid gap-2.5">
										{#each q.options as option, optIdx (option.id)}
											{@const picked = multiple ? !!answers[q.id]?.includes(option.id) : answers[q.id] === option.id}
											<button onclick={() => (multiple ? toggleOption(q.id, option.id) : handleAnswerChange(q.id, option.id))} aria-pressed={picked}
												class="flex w-full items-center gap-4 rounded-2xl border px-4 py-3 text-left transition-ui {picked ? 'border-primary bg-primary/8' : 'border-border hover:border-primary/50 hover:bg-muted/50'}">
												<span class="bubble h-9 w-9 text-sm {multiple ? 'rounded-lg' : ''}" data-filled={picked}>{String.fromCharCode(65 + optIdx)}</span>
												<RichText as="span" html={option.text} class="prose min-w-0 flex-1 dark:prose-invert" />
											</button>
										{/each}
									</div>
								{:else}
									<p class="rounded-2xl bg-amber-500/10 p-4 text-sm text-amber-700 dark:text-amber-300">Pilihan jawaban soal ini belum tersedia. Beri tahu pengawas.</p>
								{/if}

							{:else if q.type === 'true_false'}
								<p class="mb-3 text-sm text-muted-foreground">Tentukan benar atau salah untuk setiap pernyataan.</p>
								<div class="divide-y divide-border rounded-2xl border border-border">
									{#each q.options as option, n (option.id)}
										<div class="flex flex-col gap-3 p-4 sm:flex-row sm:items-center sm:gap-6">
											<RichText as="span" html={option.text} class="min-w-0 flex-1 break-words" />
											<div class="flex shrink-0 gap-2" role="group" aria-label="Pernyataan {n + 1}">
												{#each [[true, 'Benar'], [false, 'Salah']] as [value, label]}
													{@const picked = answers[q.id]?.[option.id] === value}
													<button aria-pressed={picked} onclick={() => handleAnswerChange(q.id, { ...answers[q.id], [option.id]: value })}
														class="flex h-11 flex-1 items-center justify-center gap-2 rounded-xl border px-3 text-sm font-semibold transition-ui sm:flex-none {picked ? 'border-primary bg-primary/8 text-primary' : 'border-border hover:border-primary/50 hover:bg-muted/50'}">
														<span class="bubble h-6 w-6 text-xs" data-filled={picked}>{String(label)[0]}</span>{label}
													</button>
												{/each}
											</div>
										</div>
									{/each}
								</div>

							{:else if q.type === 'essay' || q.type === 'short_answer'}
								<textarea aria-label="Jawaban"
									class="w-full rounded-2xl border border-input bg-background p-4 leading-relaxed transition-ui select-text focus:border-primary {q.type === 'essay' ? 'min-h-[220px]' : 'min-h-[88px]'}"
									style="font-size: var(--question-size)"
									placeholder="Ketik jawaban di sini"
									spellcheck="false" autocomplete="off"
									value={answers[q.id] || ''}
									oninput={(e) => handleAnswerChange(q.id, e.currentTarget.value)}
								></textarea>

							{:else if q.type === 'matching'}
								<p class="mb-3 text-sm text-muted-foreground">Pilih pasangan yang tepat untuk setiap baris.</p>
								<div class="divide-y divide-border rounded-2xl border border-border">
									{#each q.match_pairs as pair}
										<div class="flex flex-col gap-2 p-3 sm:flex-row sm:items-center sm:gap-4 sm:px-4">
											<RichText as="span" html={pair.left_text} class="font-medium break-words sm:w-1/2" />
											<select aria-label="Pasangan untuk {pair.left_text}"
												class="h-11 min-w-0 rounded-xl border bg-card px-3 text-sm sm:w-1/2 {answers[q.id]?.[pair.left_text] ? 'border-primary font-semibold' : 'border-input'}"
												value={answers[q.id]?.[pair.left_text] || ''}
												onchange={(e) => {
													const val = e.currentTarget.value;
													const current = answers[q.id] || {};
													current[pair.left_text] = val;
													handleAnswerChange(q.id, current);
												}}>
												<option value="" disabled selected>Pilih pasangan</option>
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
					</div>
				{/key}

				<!-- On phones this bar stays under the thumb. -->
				<div class="fixed inset-x-0 bottom-0 z-20 flex items-center justify-between gap-2 border-t border-border bg-card p-3 lg:static lg:px-8 lg:py-4">
					<button onclick={() => (currentQuestionIndex = Math.max(0, currentQuestionIndex - 1))} disabled={currentQuestionIndex === 0}
						class="flex h-11 items-center gap-2 rounded-xl border border-border px-3 text-sm font-semibold transition-ui hover:bg-muted disabled:opacity-40 sm:px-4">
						<ArrowLeft class="h-4 w-4" /><span class="sr-only sm:not-sr-only">Sebelumnya</span>
					</button>
					<label class="flex h-11 cursor-pointer items-center gap-2.5 rounded-xl px-4 text-sm font-semibold transition-ui {doubtful[q.id] ? 'bg-amber-400 text-amber-950' : 'bg-amber-500/12 text-amber-700 hover:bg-amber-500/20 dark:text-amber-300'}">
						<input type="checkbox" checked={doubtful[q.id] || false} onchange={(e) => handleDoubtChange(q.id, e.currentTarget.checked)} class="h-4 w-4 accent-amber-700" />
						<span>Ragu-ragu</span>
					</label>
					{#if currentQuestionIndex < questions.length - 1}
						<button onclick={() => (currentQuestionIndex = Math.min(questions.length - 1, currentQuestionIndex + 1))}
							class="flex h-11 items-center gap-2 rounded-xl bg-primary px-4 text-sm font-semibold text-primary-foreground transition-ui hover:bg-primary/90">
							Selanjutnya <ArrowRight class="h-4 w-4" />
						</button>
					{:else}
						<button onclick={handleSubmit} class="flex h-11 items-center gap-2 rounded-xl bg-primary px-4 text-sm font-semibold text-primary-foreground transition-ui hover:bg-primary/90">Selesai</button>
					{/if}
				</div>
			</section>

			<aside class="rounded-3xl border border-border bg-card p-5 shadow-sm lg:sticky lg:top-22">
				<div class="flex items-baseline justify-between">
					<h2 class="text-sm font-semibold">Navigasi soal</h2>
					<span class="text-xs tabular-nums text-muted-foreground">{answeredCount} dari {questions.length} terjawab</span>
				</div>
				<div class="mt-3 h-1.5 overflow-hidden rounded-full bg-muted" aria-hidden="true">
					<div class="h-full w-full origin-left rounded-full bg-primary transition-transform duration-300 ease-out" style="transform: scaleX({questions.length ? answeredCount / questions.length : 0})"></div>
				</div>

				<div class="mt-4 grid max-h-[calc(100vh-19rem)] min-h-[3.5rem] grid-cols-6 gap-1.5 overflow-y-auto p-0.5 sm:grid-cols-8 lg:grid-cols-5">
					{#each questions as item, i (item.id)}
						{@const mark = answerMark(item)}
						<button onclick={() => (currentQuestionIndex = i)} aria-current={currentQuestionIndex === i ? 'step' : undefined}
							aria-label="Soal {i + 1}, {mark ? 'sudah dijawab' : 'belum dijawab'}{doubtful[item.id] ? ', ragu-ragu' : ''}"
							class="flex flex-col items-center gap-1 rounded-xl py-1.5 transition-ui {doubtful[item.id] ? 'bg-amber-400/35 dark:bg-amber-400/25' : 'hover:bg-muted'} {currentQuestionIndex === i ? 'ring-2 ring-primary' : ''}">
							<span class="text-xs font-semibold tabular-nums">{i + 1}</span>
							<span class="bubble h-6 w-6 text-[0.7rem]" data-filled={!!mark}>{mark}</span>
						</button>
					{/each}
				</div>

				<div class="mt-4 flex flex-wrap gap-x-4 gap-y-2 border-t border-border pt-4 text-xs text-muted-foreground">
					<span class="flex items-center gap-1.5"><span class="bubble h-3.5 w-3.5" data-filled="true"></span> Terjawab</span>
					<span class="flex items-center gap-1.5"><span class="bubble h-3.5 w-3.5"></span> Belum</span>
					<span class="flex items-center gap-1.5"><span class="h-3.5 w-3.5 rounded bg-amber-400"></span> Ragu</span>
				</div>
				<p class="mt-4 text-xs leading-relaxed text-muted-foreground">
					{lockdown
						? 'Ujian terkunci. Keluar dari layar ini 3 kali, atau pergi terlalu lama, menutup ujian dan menandai Anda curang.'
						: 'Perpindahan tab dan aplikasi dicatat dan terlihat oleh pengawas.'}
				</p>
			</aside>
		</div>
	</div>
{/if}

{#if needsFullscreen && !alertDialogOpen}
	<div class="fixed inset-0 z-40 flex items-center justify-center bg-background p-6" role="alertdialog" aria-modal="true" aria-label="Kembali ke layar penuh">
		<div class="w-full max-w-sm text-center">
			<Maximize class="mx-auto h-10 w-10 text-primary" />
			<h2 class="mt-4 text-xl font-bold">Ujian harus layar penuh</h2>
			<p class="mt-2 text-sm text-muted-foreground">Soal disembunyikan sampai Anda kembali ke layar penuh.</p>
			<Button size="lg" class="mt-6 w-full" onclick={retryFullscreen}>Masuk Layar Penuh</Button>
			{#if fullscreenRefused}
				<p class="mt-5 text-sm text-muted-foreground">Browser ini menolak layar penuh. Anda boleh lanjut; pengawas diberi tahu.</p>
				<Button size="lg" variant="outline" class="mt-3 w-full" onclick={skipFullscreen}>Lanjutkan Tanpa Layar Penuh</Button>
			{/if}
		</div>
	</div>
{/if}
