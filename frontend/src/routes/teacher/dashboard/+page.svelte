<script lang="ts">
	import { apiError, copyText } from '#lib/utils.ts';
	import { onMount } from 'svelte';
	import { authStore, exportToExcel } from '#lib';
	import { getApiUrl } from '#lib/config.js';
	import { toast } from 'svelte-sonner';
	import { AlarmClockPlus, Download, Copy, Megaphone, RefreshCw } from 'lucide-svelte';
	import { Button } from '#lib/components/shadcn/ui/button/index.ts';
	import { Skeleton } from '#lib/components/shadcn/ui/skeleton/index.ts';
	import Modal from '#lib/components/Modal.svelte';
	import KioskLauncher from '#lib/components/KioskLauncher.svelte';
	import PageHeader from '#lib/components/PageHeader.svelte';

	interface MonitoredStudent {
		name: string;
		email: string;
		status: string;
		cheatCount: number;
		cheated?: boolean;
		lastActive: string;
		ipAddress?: string;
		userAgent?: string;
		examTitle?: string;
		userId?: string;
		examId?: string;
		className?: string;
		answered?: number;
		total?: number;
		deadline?: number; // on this computer's clock, in ms
		extraMinutes?: number;
	}

	interface ExamSession {
		id: string;
		title: string;
		description?: string;
		token?: string;
		is_published: boolean;
		duration: number;
		status: string;
		participants?: string[];
		questions?: any[];
	}

	let examSessions = $state<ExamSession[]>([]);
	let examsLoading = $state(false);
	let publishedExams = $derived(examSessions.filter(e => e.is_published));

	// One row per student per exam.
	let monitoredStudents = $state<Record<string, MonitoredStudent>>({});
	const rowKey = (data: { exam_id?: string; email: string }) => `${data.exam_id ?? ''}:${data.email}`;

	const isWorking = (s: MonitoredStudent) => ['active', 'started', 'blur'].includes(s.status);
	const statuses: Record<string, { label: string; dot: string }> = {
		active: { label: 'Mengerjakan', dot: 'bg-emerald-500' },
		started: { label: 'Mengerjakan', dot: 'bg-emerald-500' },
		blur: { label: 'Di luar layar ujian', dot: 'bg-amber-500' },
		idle: { label: 'Terputus', dot: 'bg-red-400' },
		submitted: { label: 'Selesai', dot: 'bg-primary' },
		graded: { label: 'Selesai, sudah dinilai', dot: 'bg-primary' }
	};
	const statusOf = (s: MonitoredStudent) => statuses[s.status] ?? { label: 'Belum mulai', dot: 'bg-input' };

	// Who needs attention comes first.
	const urgency = (s: MonitoredStudent) => (isWorking(s) ? 1000 : s.status === 'idle' ? 500 : 0) + (s.status === 'blur' ? 200 : 0) + s.cheatCount * 10 + (s.cheated ? 5 : 0);
	let examFilter = $state('');
	let classFilter = $state('');
	let classes = $derived([...new Set(Object.values(monitoredStudents).map((s) => s.className).filter(Boolean))].sort((a, b) => a!.localeCompare(b!, 'id', { numeric: true })));
	let studentRows = $derived(Object.entries(monitoredStudents).filter(([, s]) => (!examFilter || s.examId === examFilter) && (!classFilter || s.className === classFilter)).sort(([, a], [, b]) => urgency(b) - urgency(a) || a.name.localeCompare(b.name)));

	let auditLogs = $state<{ id: string; email: string; name: string; time: string; event: string; type: 'warning' | 'success' | 'info' }[]>([]);

	// Reactive counter derivations
	let totalCheats = $derived(
		studentRows.reduce((sum, [, s]) => sum + s.cheatCount, 0)
	);

	let activeCount = $derived(
		studentRows.filter(([, s]) => isWorking(s)).length
	);

	// Parse User Agent string to extract Device, OS, and Browser
	function parseUserAgent(ua: string | undefined): { device: 'desktop' | 'mobile' | 'tablet' | 'unknown', os: string, browser: string } {
		if (!ua || ua === '-' || ua === 'Go-http-client/1.1' || ua === 'Go-http-client/2.0') {
			return { device: 'unknown', os: 'System', browser: 'API Client' };
		}
		const lower = ua.toLowerCase();
		let device: 'desktop' | 'mobile' | 'tablet' | 'unknown' = 'desktop';
		if (lower.includes('ipad') || lower.includes('tablet') || (lower.includes('android') && !lower.includes('mobile'))) {
			device = 'tablet';
		} else if (lower.includes('mobile') || lower.includes('iphone') || lower.includes('android') || lower.includes('windows phone')) {
			device = 'mobile';
		}

		let os = 'Unknown OS';
		if (lower.includes('windows')) os = 'Windows';
		else if (lower.includes('iphone') || lower.includes('ipad')) os = 'iOS';
		else if (lower.includes('android')) os = 'Android';
		else if (lower.includes('macintosh') || lower.includes('mac os')) os = 'macOS';
		else if (lower.includes('linux')) os = 'Linux';

		let browser = 'Unknown Browser';
		if (lower.includes('edg')) browser = 'Edge';
		else if (lower.includes('chrome') || lower.includes('crios')) browser = 'Chrome';
		else if (lower.includes('firefox') || lower.includes('fxios')) browser = 'Firefox';
		else if (lower.includes('safari') && !lower.includes('chrome') && !lower.includes('crios')) browser = 'Safari';

		return { device, os, browser };
	}

	async function loadExams() {
		try {
			examsLoading = true;
			const res = await authStore.authFetch(getApiUrl('/api/v1/exams'));
			if (res.ok) {
				const data = await res.json();
				examSessions = data;
			}
		} catch (err) {
			console.error('Failed to load exams in dashboard:', err);
		} finally {
			examsLoading = false;
		}
	}

	async function copyToken(token: string) {
		try {
			await copyText(token);
			toast.success(`Token ${token} disalin`);
		} catch (err) {
			toast.error('Token gagal disalin');
		}
	}

	async function handleRegenerateToken(examId: string) {
		try {
			const res = await authStore.authFetch(getApiUrl(`/api/v1/exams/${examId}/regenerate-token`), {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ token: '' })
			});
			if (!res.ok) throw new Error(await res.text());
			const data = await res.json();
			toast.success(`Token baru: ${data.token}`);
			await loadExams();
		} catch (err: any) {
			toast.error(`Gagal mengacak token: ${err.message}`);
		}
	}

	let now = $state(Date.now());

	async function loadStudents() {
		try {
			const res = await authStore.authFetch(getApiUrl('/api/v1/exams/proctor/active'));
			if (!res.ok) return;
			// School computers often have a wrong clock; measure deadlines against the server's.
			const serverNow = Date.parse(res.headers.get('date') ?? '') || Date.now();
			const list: Record<string, MonitoredStudent> = {};
			for (const p of await res.json()) {
				const key = rowKey(p);
				const working = p.status === 'started';
				list[key] = {
					name: p.name,
					email: p.email,
					status: working && monitoredStudents[key]?.status === 'blur' ? 'blur' : p.status,
					cheatCount: p.cheat_count || 0,
					cheated: p.cheated,
					lastActive: p.last_heartbeat_at ? new Date(p.last_heartbeat_at).toLocaleTimeString('id-ID') : '-',
					ipAddress: p.ip_address || '-',
					userAgent: p.user_agent || '-',
					examTitle: p.exam_title,
					userId: p.user_id,
					examId: p.exam_id,
					className: p.class_name,
					answered: p.answered,
					total: p.total,
					deadline: p.deadline ? Date.parse(p.deadline) - serverNow + Date.now() : undefined,
					extraMinutes: p.extra_minutes
				};
			}
			monitoredStudents = list;
		} catch (err) {
			console.error('Failed to load active participants:', err);
		}
	}

	// A whole class starts at once; one reload covers everyone who began in these seconds.
	let reload: ReturnType<typeof setTimeout> | undefined;
	const reloadSoon = () => (reload ??= setTimeout(() => ((reload = undefined), loadStudents()), 3000));

	onMount(() => {
		const clock = setInterval(() => (now = Date.now()), 15000);
		return () => (clearInterval(clock), clearTimeout(reload));
	});

	function remaining(s: MonitoredStudent) {
		if (!s.deadline || (!isWorking(s) && s.status !== 'idle')) return '';
		const minutes = Math.ceil((s.deadline - now) / 60000);
		return minutes > 0 ? `sisa ${minutes} mnt` : 'waktu habis';
	}

	onMount(async () => {
		loadExams();
		await loadStudents();

		try {
			const resLogs = await authStore.authFetch(getApiUrl('/api/v1/exams/proctor/audit-logs'));
			if (resLogs.ok) {
				const logsData = await resLogs.json();
				auditLogs = logsData;
			}
		} catch (err) {
			console.error('Failed to load initial audit logs:', err);
		}
	});

	function addLog(entry: { email: string; name: string; time: string; event: string; type: 'warning' | 'success' | 'info' }) {
		auditLogs = [{ id: crypto.randomUUID?.() ?? String(Math.random()), ...entry }, ...auditLogs].slice(0, 500);
	}

	function upsertStudent(data: any, status: string): MonitoredStudent | undefined {
		if (!data?.email) return;
		monitoredStudents[rowKey(data)] ??= { name: data.name || data.email, email: data.email, status, cheatCount: 0, lastActive: data.time, ipAddress: '-', userAgent: '-' };
		const student = monitoredStudents[rowKey(data)];
		student.lastActive = data.time;
		if (data.user_id) student.userId = data.user_id;
		if (data.exam_id) student.examId = data.exam_id;
		if (data.ipAddress) student.ipAddress = data.ipAddress;
		if (data.userAgent) student.userAgent = data.userAgent;
		return student;
	}

	onMount(() => {
		const off = [
			authStore.onWs('student_status', (data) => {
				const before = data?.email && monitoredStudents[rowKey(data)]?.status;
				const student = upsertStudent(data, data?.status);
				if (!student) return;
				student.status = data.status;
				if (isWorking(student) && !student.deadline) reloadSoon();
				// Heartbeats repeat every 30s; only log real changes.
				if (before !== data.status) {
					addLog({ email: data.email, name: student.name, time: data.time, event: statusOf(student).label, type: 'info' });
				}
			}),
			authStore.onWs('cheat_warning', (data) => {
				const student = upsertStudent(data, 'active');
				if (!student) return;
				if (data.strike) student.cheatCount = data.count;
				if (data.terminated) student.status = 'submitted';
				else if (data.strike) student.status = 'blur';
				if (data.terminated) student.cheated = true;
				addLog({ email: data.email, name: student.name, time: data.time, event: data.event, type: 'warning' });
			}),
			authStore.onWs('student_progress', (data) => {
				const student = monitoredStudents[rowKey(data)];
				if (student) student.answered = data.answered;
			}),
			authStore.onWs('force_submit_ack', (data) => {
				forceSubmitLoading = null;
				if (!data.ok) {
					toast.error(`Gagal mengumpulkan: ${data.message}`);
					return;
				}
				const student = Object.values(monitoredStudents).find((s) => s.userId === data.target_user_id && s.examId === data.exam_id);
				if (student) student.status = 'submitted';
				toast.success(data.message);
			})
		];
		return () => off.forEach((unsubscribe) => unsubscribe());
	});

	function clearLogs() {
		auditLogs = [];
	}

	let forceSubmitLoading = $state<string | null>(null);

	function forceSubmitStudent(student: MonitoredStudent) {
		if (!student.userId || !student.examId) {
			toast.error('Data siswa belum lengkap. Muat ulang halaman.');
			return;
		}
		if (!confirm(`Kumpulkan ujian ${student.name} sekarang? Siswa tidak bisa mengerjakan lagi kecuali dibuka kembali.`)) return;
		if (!authStore.wsConnected) {
			toast.error('Koneksi real-time terputus. Coba lagi sebentar.');
			return;
		}
		forceSubmitLoading = student.email;
		authStore.sendWsEvent('force_submit', { target_user_id: student.userId, exam_id: student.examId });
		setTimeout(() => (forceSubmitLoading = null), 10000);
	}

	// Extra time for one student or for a whole exam.
	let timeFor = $state<{ examId: string; name: string; userId?: string } | null>(null);
	let minutes = $state(10);
	let announceTo = $state<ExamSession | null>(null);
	let message = $state('');
	let sending = $state(false);

	async function post(path: string, body: object, failed: string) {
		sending = true;
		try {
			const res = await authStore.authFetch(getApiUrl(path), { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) });
			if (!res.ok) throw await apiError(res, failed);
			return await res.json();
		} catch (err: any) {
			toast.error(err.message);
		} finally {
			sending = false;
		}
	}

	async function addTime() {
		const target = timeFor!;
		const done = await post(`/api/v1/exams/${target.examId}/extra-time`, { minutes, user_ids: target.userId ? [target.userId] : [] }, 'Waktu gagal ditambah');
		if (!done) return;
		timeFor = null;
		toast.success(target.userId ? `${target.name} mendapat tambahan ${minutes} menit` : `${done.updated} siswa mendapat tambahan ${minutes} menit`);
		await loadStudents();
	}

	async function announce() {
		const done = await post(`/api/v1/exams/${announceTo!.id}/announce`, { message }, 'Pengumuman gagal dikirim');
		if (!done) return;
		announceTo = null;
		message = '';
		if (done.reached) toast.success(`Pengumuman tampil di layar ${done.reached} siswa`);
		else toast.warning('Belum ada siswa yang membuka ujian ini, jadi pengumuman tidak terkirim.');
	}

	function exportAuditLogs() {
		if (auditLogs.length === 0) {
			toast.warning('Tidak ada log audit untuk diekspor.');
			return;
		}
		exportToExcel(
			auditLogs.map((l) => ({
				Waktu: l.time,
				Nama: l.name,
				Email: l.email,
				Event: l.event,
				Tipe: l.type
			})),
			[
				{ header: 'Waktu', key: 'Waktu', width: 12 },
				{ header: 'Nama', key: 'Nama', width: 24 },
				{ header: 'Email', key: 'Email', width: 32 },
				{ header: 'Event / Aktivitas', key: 'Event', width: 60 },
				{ header: 'Tipe', key: 'Tipe', width: 12 }
			],
			`audit_log_${new Date().toISOString().slice(0, 10)}.xlsx`
		);
		toast.success('Log audit berhasil diekspor ke Excel.');
	}
</script>

<svelte:head>
	<title>Pengawasan | cuyexam</title>
</svelte:head>

<div class="space-y-6">
	<PageHeader title="Pengawasan" description="Token ujian, siswa yang sedang mengerjakan, dan pelanggaran, langsung dari ruang ujian." />

	<!-- Token first: it is what the teacher reads out or puts on the projector. -->
	{#if examsLoading && examSessions.length === 0}
		<Skeleton class="h-32 w-full rounded-3xl" />
	{:else if publishedExams.length === 0}
		<section class="flex flex-col items-start justify-between gap-4 rounded-3xl border border-dashed border-input p-6 sm:flex-row sm:items-center">
			<div>
				<h2 class="font-semibold">Belum ada ujian yang berjalan</h2>
				<p class="mt-1 text-sm text-muted-foreground">Terbitkan ujian dulu, token dan pesertanya muncul di sini.</p>
			</div>
			<Button href="/teacher/persiapan-ujian">Buka menu Ujian</Button>
		</section>
	{:else}
		<section class="grid gap-4 md:grid-cols-2 xl:grid-cols-3" aria-label="Ujian yang berjalan">
			{#each publishedExams as exam (exam.id)}
				<article class="flex flex-col justify-between gap-5 rounded-3xl border border-border bg-card p-6 shadow-sm">
					<div>
						<h2 class="truncate font-semibold" title={exam.title}>{exam.title}</h2>
						<p class="mt-0.5 text-sm text-muted-foreground">{exam.duration} menit, {exam.participants?.length || 0} siswa</p>
					</div>
					{#if exam.token}
						<div class="flex items-end justify-between gap-3">
							<div>
								<p class="text-xs text-muted-foreground">Token</p>
								<p class="font-mono text-3xl leading-tight font-bold tracking-[0.14em] text-primary">{exam.token}</p>
							</div>
							<div class="flex">
								<Button variant="ghost" size="icon" aria-label="Salin token" title="Salin token" onclick={() => copyToken(exam.token!)}><Copy /></Button>
								<Button variant="ghost" size="icon" aria-label="Acak ulang token" title="Acak ulang token" onclick={() => handleRegenerateToken(exam.id)}><RefreshCw /></Button>
							</div>
						</div>
					{:else}
						<div class="flex items-center justify-between gap-3">
							<p class="text-sm text-muted-foreground">Terbuka tanpa token</p>
							<Button variant="outline" size="sm" onclick={() => handleRegenerateToken(exam.id)}>Buat token</Button>
						</div>
					{/if}
					<div class="flex flex-wrap gap-2 border-t border-border pt-4">
						<Button variant="outline" size="sm" onclick={() => { minutes = 10; timeFor = { examId: exam.id, name: exam.title }; }}><AlarmClockPlus /> Tambah waktu</Button>
						<Button variant="outline" size="sm" onclick={() => (announceTo = exam)}><Megaphone /> Umumkan</Button>
					</div>
				</article>
			{/each}
		</section>
	{/if}

	<div class="grid items-start gap-6 xl:grid-cols-[minmax(0,1.35fr)_minmax(0,1fr)]">
		<section class="rounded-3xl border border-border bg-card shadow-sm" aria-labelledby="students-title">
			<div class="flex flex-wrap items-center justify-between gap-x-6 gap-y-2 border-b border-border px-6 py-4">
				<div class="flex flex-wrap items-center gap-2">
					<h2 id="students-title" class="mr-2 font-semibold">Siswa</h2>
					{#if publishedExams.length > 1}
						<select aria-label="Saring ujian" bind:value={examFilter} class="field min-h-9 w-auto max-w-48 py-1">
							<option value="">Semua ujian</option>
							{#each publishedExams as exam}<option value={exam.id}>{exam.title}</option>{/each}
						</select>
					{/if}
					{#if classes.length > 1}
						<select aria-label="Saring kelas" bind:value={classFilter} class="field min-h-9 w-auto py-1">
							<option value="">Semua kelas</option>
							{#each classes as name}<option value={name}>{name}</option>{/each}
						</select>
					{/if}
				</div>
				<dl class="flex gap-5 text-sm">
					<div class="flex gap-1.5"><dt class="text-muted-foreground">Mengerjakan</dt><dd class="font-semibold tabular-nums">{activeCount} dari {studentRows.length}</dd></div>
					<div class="flex gap-1.5"><dt class="text-muted-foreground">Pelanggaran</dt><dd class="font-semibold tabular-nums {totalCheats ? 'text-destructive' : ''}">{totalCheats}</dd></div>
				</dl>
			</div>

			{#if studentRows.length === 0}
				<p class="px-6 py-14 text-center text-sm text-muted-foreground">{Object.keys(monitoredStudents).length ? 'Tidak ada siswa yang cocok dengan saringan ini.' : 'Peserta muncul di sini setelah ujian diterbitkan.'}</p>
			{:else}
				<ul class="max-h-[36rem] divide-y divide-border overflow-y-auto">
					{#each studentRows as [key, student] (key)}
						{@const ua = parseUserAgent(student.userAgent)}
						{@const state = statusOf(student)}
						{@const left = remaining(student)}
						<li class="flex flex-wrap items-center gap-x-4 gap-y-2 px-6 py-3.5 sm:flex-nowrap {student.status === 'blur' ? 'bg-amber-500/8' : ''}">
							<span class="h-2.5 w-2.5 shrink-0 rounded-full {state.dot}" aria-hidden="true"></span>
							<div class="min-w-0 flex-1">
								<p class="flex flex-wrap items-center gap-x-2 gap-y-1">
									<span class="truncate font-semibold">{student.name}</span>
									{#if student.className}<span class="text-xs text-muted-foreground">{student.className}</span>{/if}
									{#if student.cheated}<span class="rounded-md bg-destructive px-2 py-0.5 text-xs font-bold text-destructive-foreground">CURANG</span>
									{:else if student.cheatCount > 0}<span class="whitespace-nowrap rounded-md bg-red-500/12 px-2 py-0.5 text-xs font-semibold text-destructive">{student.cheatCount} pelanggaran</span>{/if}
								</p>
								<p class="truncate text-xs text-muted-foreground">
									{state.label}{student.lastActive !== '-' ? `, ${student.lastActive}` : ''}{#if student.examTitle}<span class="hidden sm:inline">. {student.examTitle}</span>{/if}
								</p>
							</div>
							{#if ua.device !== 'unknown'}
								<p class="hidden text-right text-xs text-muted-foreground min-[1760px]:block" title={student.userAgent}>{ua.browser}, {ua.os}<span class="block tabular-nums">{student.ipAddress}</span></p>
							{/if}
							{#if student.total && student.status !== 'registered'}
								<div class="order-last ml-6 w-full text-xs text-muted-foreground tabular-nums sm:order-none sm:ml-0 sm:w-40">
									<p class="flex justify-between gap-2 whitespace-nowrap"><span><span class="font-semibold text-foreground">{student.answered ?? 0}</span>/{student.total} soal</span><span class={left === 'waktu habis' ? 'text-destructive' : ''}>{left}</span></p>
									<div class="mt-1 h-1.5 overflow-hidden rounded-full bg-muted" role="progressbar" aria-label="Soal terjawab" aria-valuemin="0" aria-valuemax={student.total} aria-valuenow={student.answered ?? 0}><div class="h-full rounded-full bg-primary" style="width: {((student.answered ?? 0) / student.total) * 100}%"></div></div>
									{#if student.extraMinutes}<p class="mt-0.5">ditambah {student.extraMinutes} mnt</p>{/if}
								</div>
							{/if}
							{#if student.userId && student.examId && !['submitted', 'graded'].includes(student.status)}
								<Button variant="ghost" size="icon" aria-label="Tambah waktu {student.name}" title="Tambah waktu" onclick={() => { minutes = 10; timeFor = { examId: student.examId!, name: student.name, userId: student.userId }; }}><AlarmClockPlus /></Button>
							{/if}
							{#if isWorking(student)}
								<Button variant="outline" size="sm" disabled={forceSubmitLoading === student.email} onclick={() => forceSubmitStudent(student)}>
									{forceSubmitLoading === student.email ? 'Memproses...' : 'Kumpulkan'}
								</Button>
							{/if}
						</li>
					{/each}
				</ul>
			{/if}
		</section>

		<section class="rounded-3xl border border-border bg-card shadow-sm" aria-labelledby="log-title">
			<div class="flex items-center justify-between gap-3 border-b border-border py-2.5 pr-3 pl-6">
				<h2 id="log-title" class="font-semibold">Aktivitas</h2>
				<div class="flex gap-1">
					<Button variant="ghost" size="sm" onclick={exportAuditLogs}><Download /> Ekspor Excel</Button>
					<Button variant="ghost" size="sm" onclick={clearLogs}>Bersihkan</Button>
				</div>
			</div>
			{#if auditLogs.length === 0}
				<p class="px-6 py-14 text-center text-sm text-muted-foreground">Belum ada aktivitas.</p>
			{:else}
				<ol class="max-h-[36rem] divide-y divide-border overflow-y-auto">
					{#each auditLogs as log (log.id)}
						<li class="flex gap-4 px-6 py-3 text-sm">
							<time class="shrink-0 pt-px text-xs text-muted-foreground tabular-nums">{log.time}</time>
							<p class="min-w-0"><span class="font-semibold">{log.name}</span> <span class={log.type === 'warning' ? 'text-destructive' : 'text-muted-foreground'}>{log.event.replace(/^Siswa /, '')}</span></p>
						</li>
					{/each}
				</ol>
			{/if}
		</section>
	</div>

	<KioskLauncher />
</div>

<Modal bind:open={() => timeFor !== null, (v) => { if (!v) timeFor = null; }} title="Tambah waktu" description={timeFor?.userId ? `Untuk ${timeFor.name}.` : `Untuk semua siswa di ${timeFor?.name ?? ''} yang belum mengumpulkan.`}>
	<form id="time-form" onsubmit={(e) => { e.preventDefault(); addTime(); }}>
		<label for="extra-minutes" class="mb-1.5 block text-sm font-semibold">Tambahan (menit)</label>
		<div class="flex flex-wrap items-center gap-2">
			<input id="extra-minutes" type="number" min="1" max="180" required bind:value={minutes} class="field w-28" />
			{#each [5, 10, 15, 30] as preset}
				<Button variant={minutes === preset ? 'default' : 'outline'} onclick={() => (minutes = preset)}>{preset}</Button>
			{/each}
		</div>
		<p class="mt-3 text-xs text-muted-foreground">Hitung mundur di layar siswa langsung berubah. Tambahan waktu tercatat di log aktivitas.</p>
	</form>
	{#snippet footer()}
		<Button variant="outline" onclick={() => (timeFor = null)}>Batal</Button>
		<Button type="submit" form="time-form" disabled={sending}>Tambah {minutes || ''} menit</Button>
	{/snippet}
</Modal>

<Modal bind:open={() => announceTo !== null, (v) => { if (!v) announceTo = null; }} title="Umumkan ke siswa" description="Tampil di layar siswa yang sedang membuka {announceTo?.title ?? 'ujian'}.">
	<form id="announce-form" onsubmit={(e) => { e.preventDefault(); announce(); }}>
		<label for="announce-text" class="mb-1.5 block text-sm font-semibold">Isi pengumuman</label>
		<textarea id="announce-text" bind:value={message} required maxlength="300" rows="3" placeholder="Soal nomor 12: angka 5 pada tabel seharusnya 50." class="field"></textarea>
		<p class="mt-1.5 text-right text-xs text-muted-foreground tabular-nums">{message.length}/300</p>
	</form>
	{#snippet footer()}
		<Button variant="outline" onclick={() => (announceTo = null)}>Batal</Button>
		<Button type="submit" form="announce-form" disabled={sending || !message.trim()}>Kirim</Button>
	{/snippet}
</Modal>
