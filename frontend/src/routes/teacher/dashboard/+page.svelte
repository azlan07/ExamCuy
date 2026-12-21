<script lang="ts">
	import { copyText } from '#lib/utils.ts';
	import { onMount } from 'svelte';
	import { authStore, exportToExcel } from '#lib';
	import { getApiUrl } from '#lib/config.js';
	import { toast } from 'svelte-sonner';
	import { 
		Activity, 
		Users, 
		AlertTriangle, 
		CheckCircle, 
		ShieldAlert, 
		Clock, 
		Search,
		UserCheck,
		FileText,
		Trash2,
		Globe,
		Monitor,
		Smartphone,
		Lock,
		Laptop,
		Download,
		Zap,
		Key,
		Copy,
		RefreshCw,
		BookOpen,
		Sparkles
	} from 'lucide-svelte';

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

	let monitoredStudents = $state<Record<string, MonitoredStudent>>({});

	let auditLogs = $state<{ id: string; email: string; name: string; time: string; event: string; type: 'warning' | 'success' | 'info' }[]>([]);

	// Reactive counter derivations
	let totalCheats = $derived(
		Object.values(monitoredStudents).reduce((sum, s) => sum + s.cheatCount, 0)
	);

	let activeCount = $derived(
		Object.values(monitoredStudents).filter(s => s.status === 'active' || s.status === 'started' || s.status === 'blur').length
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
		else if (lower.includes('macintosh') || lower.includes('mac os')) os = 'macOS';
		else if (lower.includes('linux')) os = 'Linux';
		else if (lower.includes('android')) os = 'Android';
		else if (lower.includes('iphone') || lower.includes('ipad')) os = 'iOS';

		let browser = 'Unknown Browser';
		if (lower.includes('chrome') || lower.includes('crios')) browser = 'Chrome';
		else if (lower.includes('firefox') || lower.includes('fxios')) browser = 'Firefox';
		else if (lower.includes('safari') && !lower.includes('chrome') && !lower.includes('crios')) browser = 'Safari';
		else if (lower.includes('edge') || lower.includes('edg')) browser = 'Edge';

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
			toast.success(`Token "${token}" berhasil disalin ke clipboard!`);
		} catch (err) {
			toast.error('Gagal menyalin token ke clipboard');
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
			toast.success(`Token ujian berhasil diacak ulang: ${data.token}`);
			await loadExams();
		} catch (err: any) {
			toast.error(`Gagal mengacak token: ${err.message}`);
		}
	}

	// Fetch active participants from Database on load
	onMount(async () => {
		loadExams();
		try {
			const res = await authStore.authFetch(getApiUrl('/api/v1/exams/proctor/active'));
			if (res.ok) {
				const data = await res.json();
				const initialList: Record<string, MonitoredStudent> = {};
				data.forEach((p: any) => {
					initialList[p.email] = {
						name: p.name,
						email: p.email,
						status: p.status,
						cheatCount: p.cheat_count || 0,
						cheated: p.cheated,
						lastActive: p.last_heartbeat_at ? new Date(p.last_heartbeat_at).toLocaleTimeString() : '-',
						ipAddress: p.ip_address || '-',
						userAgent: p.user_agent || '-',
						examTitle: p.exam_title,
						userId: p.user_id,
						examId: p.exam_id
					};
				});
				monitoredStudents = initialList;
			}
		} catch (err) {
			console.error('Failed to load initial active participants:', err);
		}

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
		monitoredStudents[data.email] ??= { name: data.name || data.email, email: data.email, status, cheatCount: 0, lastActive: data.time, ipAddress: '-', userAgent: '-' };
		const student = monitoredStudents[data.email];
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
				const before = monitoredStudents[data?.email]?.status;
				const student = upsertStudent(data, data?.status);
				if (!student) return;
				student.status = data.status;
				// Heartbeats repeat every 30s; only log real changes.
				if (before !== data.status) {
					addLog({ email: data.email, name: student.name, time: data.time, event: `Status siswa berubah: ${data.status.toUpperCase()}`, type: 'info' });
				}
			}),
			authStore.onWs('cheat_warning', (data) => {
				const student = upsertStudent(data, 'active');
				if (!student) return;
				if (data.strike) student.cheatCount = data.count;
				student.status = data.terminated ? 'submitted' : 'blur';
				if (data.terminated) student.cheated = true;
				addLog({ email: data.email, name: student.name, time: data.time, event: data.event, type: 'warning' });
			}),
			authStore.onWs('force_submit_ack', (data) => {
				forceSubmitLoading = null;
				if (!data.ok) {
					toast.error(`Force Submit gagal: ${data.message}`);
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
		if (!confirm(`Paksa kumpulkan ujian ${student.name}? Tindakan ini tidak bisa dibatalkan.`)) return;
		if (!authStore.wsConnected) {
			toast.error('Koneksi real-time terputus. Coba lagi sebentar.');
			return;
		}
		forceSubmitLoading = student.email;
		authStore.sendWsEvent('force_submit', { target_user_id: student.userId, exam_id: student.examId });
		setTimeout(() => (forceSubmitLoading = null), 10000);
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
	<title>Proctor Dashboard - Examify</title>
</svelte:head>

<div class="space-y-6 w-full py-2">

	<!-- Header Banner & WS Status Indicator -->
	<div class="bg-card border border-border rounded-2xl p-6 flex flex-col md:flex-row md:items-center md:justify-between gap-4 shadow-sm">
		<div class="flex items-center space-x-4">
			<div class="bg-primary/10 p-3 rounded-xl text-primary">
				<ShieldAlert class="h-6 w-6" />
			</div>
			<div>
				<h1 class="text-xl font-bold text-foreground font-sans">Real-time Proctoring Dashboard</h1>
				<p class="text-xs text-muted-foreground font-medium">Selamat datang, {authStore.user?.name || 'Pengawas'} ({authStore.user?.email})</p>
			</div>
		</div>

		<div class="flex flex-wrap items-center gap-3">
			<a 
				href="/teacher/persiapan-ujian"
				class="bg-secondary hover:bg-secondary/80 text-secondary-foreground px-4 py-2 rounded-xl text-xs font-bold transition-all border border-border flex items-center justify-center space-x-1.5 cursor-pointer">
				<BookOpen class="h-3.5 w-3.5" />
				<span>Persiapan & Sesi Ujian</span>
			</a>
			<a 
				href="/teacher/bank-soal"
				class="bg-primary hover:bg-primary/95 text-primary-foreground px-4 py-2 rounded-xl text-xs font-bold transition-all shadow shadow-primary/20 flex items-center justify-center space-x-1 cursor-pointer">
				<FileText class="h-3.5 w-3.5" />
				<span>Manage Question Bank</span>
			</a>
		</div>
	</div>

	<!-- Active Exam Sessions & Token Widget -->
	<div class="bg-card border border-border rounded-2xl p-5 shadow-sm space-y-4">
		<div class="flex items-center justify-between border-b border-border pb-3">
			<div class="flex items-center gap-2">
				<Key class="h-4 w-4 text-primary" />
				<h3 class="text-sm font-bold text-foreground uppercase tracking-wider">Sesi Ujian Aktif & Token Akses</h3>
			</div>
			<div class="flex items-center gap-2">
				<span class="text-xs bg-primary/10 text-primary border border-primary/20 px-2.5 py-0.5 rounded-full font-bold">
					{publishedExams.length} Ujian Aktif
				</span>
				<button 
					type="button" 
					onclick={loadExams} 
					disabled={examsLoading}
					class="p-1 text-muted-foreground hover:text-foreground hover:bg-muted rounded-lg transition-all cursor-pointer"
					title="Segarkan data ujian">
					<RefreshCw class="w-3.5 h-3.5 {examsLoading ? 'animate-spin' : ''}" />
				</button>
			</div>
		</div>

		{#if examsLoading && examSessions.length === 0}
			<div class="py-6 text-center text-xs text-muted-foreground">Memuat informasi sesi ujian...</div>
		{:else if publishedExams.length === 0}
			<div class="flex flex-col sm:flex-row items-center justify-between p-4 bg-muted/20 border border-dashed border-border rounded-xl gap-3">
				<div class="flex items-center gap-3">
					<div class="p-2.5 rounded-xl bg-muted text-muted-foreground">
						<BookOpen class="h-5 w-5" />
					</div>
					<div>
						<p class="text-xs font-bold text-foreground">Tidak ada sesi ujian aktif</p>
						<p class="text-xs text-muted-foreground">Publikasikan sesi ujian dari menu Persiapan Ujian agar token ujian siswa dapat diakses di sini.</p>
					</div>
				</div>
				<a 
					href="/teacher/persiapan-ujian" 
					class="px-3.5 py-2 bg-primary hover:bg-primary/95 text-primary-foreground text-xs font-bold rounded-xl shadow transition-all shrink-0">
					Ke Persiapan Ujian
				</a>
			</div>
		{:else}
			<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
				{#each publishedExams as exam}
					<div class="bg-muted/30 border border-border rounded-xl p-4 flex flex-col justify-between gap-3 shadow-sm hover:border-primary/40 transition-all">
						<div class="space-y-1">
							<div class="flex items-center justify-between gap-2">
								<span class="px-2 py-0.5 rounded-full text-xs font-extrabold uppercase tracking-widest bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 border border-emerald-500/20">
									Published (Aktif)
								</span>
								<span class="text-xs text-muted-foreground font-mono font-medium flex items-center gap-1">
									<Clock class="w-3 h-3" /> {exam.duration} mnt
								</span>
							</div>
							<h4 class="text-xs font-bold text-foreground line-clamp-1 mt-1" title={exam.title}>{exam.title}</h4>
							<p class="text-xs text-muted-foreground flex items-center gap-1">
								<Users class="w-3 h-3" /> {exam.participants?.length || 0} Siswa Terdaftar
							</p>
						</div>

						<!-- Token Box -->
						{#if exam.token}
							<div class="flex items-center justify-between bg-primary/10 border border-primary/25 rounded-xl px-3 py-2">
								<div class="flex flex-col">
									<span class="text-xs font-bold text-muted-foreground uppercase tracking-widest">Token Ujian Siswa</span>
									<span class="font-mono font-black text-base text-primary tracking-widest leading-tight">{exam.token}</span>
								</div>
								<div class="flex items-center gap-1">
									<button 
										type="button" 
										onclick={() => copyToken(exam.token!)}
										class="p-2 hover:bg-primary/20 text-primary rounded-lg transition-all cursor-pointer"
										title="Salin Token">
										<Copy class="w-4 h-4" />
									</button>
									<button 
										type="button" 
										onclick={() => handleRegenerateToken(exam.id)}
										class="p-2 hover:bg-primary/20 text-muted-foreground hover:text-primary rounded-lg transition-all cursor-pointer"
										title="Acak Ulang Token">
										<RefreshCw class="w-4 h-4" />
									</button>
								</div>
							</div>
						{:else}
							<div class="flex items-center justify-between bg-muted/60 border border-border rounded-xl px-3 py-2 text-xs">
								<span class="text-xs text-muted-foreground">Tanpa Token (Terbuka)</span>
								<button 
									type="button" 
									onclick={() => handleRegenerateToken(exam.id)}
									class="px-2.5 py-1 bg-primary/10 hover:bg-primary/20 text-primary text-xs font-bold rounded-lg transition-all cursor-pointer">
									+ Buat Token
								</button>
							</div>
						{/if}
					</div>
				{/each}
			</div>
		{/if}
	</div>

	<!-- Statistics Summary Grid -->
	<div class="grid grid-cols-1 sm:grid-cols-3 gap-5">
		
		<div class="bg-card border border-border rounded-2xl p-5 shadow-sm flex items-center justify-between">
			<div class="space-y-1">
				<span class="text-xs font-bold text-muted-foreground uppercase tracking-wider">Siswa Aktif</span>
				<p class="text-3xl font-extrabold text-foreground">{activeCount}</p>
			</div>
			<div class="bg-primary/10 text-primary p-3 rounded-xl">
				<Users class="h-6 w-6" />
			</div>
		</div>

		<div class="bg-card border border-border rounded-2xl p-5 shadow-sm flex items-center justify-between">
			<div class="space-y-1">
				<span class="text-xs font-bold text-muted-foreground uppercase tracking-wider">Total Pelanggaran</span>
				<p class="text-3xl font-extrabold text-red-500 dark:text-red-400">{totalCheats}</p>
			</div>
			<div class="bg-red-500/10 dark:bg-red-950/60 text-red-600 dark:text-red-450 p-3 rounded-xl border border-red-500/20 dark:border-red-900/40">
				<AlertTriangle class="h-6 w-6" />
			</div>
		</div>

		<div class="bg-card border border-border rounded-2xl p-5 shadow-sm flex items-center justify-between">
			<div class="space-y-1">
				<span class="text-xs font-bold text-muted-foreground uppercase tracking-wider">Siswa Terdaftar</span>
				<p class="text-3xl font-extrabold text-emerald-600 dark:text-emerald-400">{Object.keys(monitoredStudents).length}</p>
			</div>
			<div class="bg-emerald-500/10 dark:bg-emerald-950/40 text-emerald-600 dark:text-emerald-400 p-3 rounded-xl">
				<UserCheck class="h-6 w-6" />
			</div>
		</div>

	</div>

	<!-- Split Workspace Panel: Monitored Students vs Audit Logs -->
	<div class="grid grid-cols-1 lg:grid-cols-12 gap-8">
		
		<!-- Left: Monitored Students Grid -->
		<div class="lg:col-span-5 bg-card border border-border rounded-2xl p-5 shadow-sm space-y-4">
			<div class="flex items-center justify-between border-b border-border pb-3">
				<h3 class="text-sm font-bold text-foreground uppercase tracking-wider">Examining Students List</h3>
				<span class="text-xs bg-muted px-2.5 py-0.5 rounded-full font-bold text-muted-foreground border border-border">{Object.keys(monitoredStudents).length} Siswa</span>
			</div>

			<div class="space-y-3 max-h-[500px] overflow-y-auto pr-1">
				{#if Object.keys(monitoredStudents).length === 0}
					<div class="flex flex-col items-center justify-center py-10 text-muted-foreground text-center space-y-2">
						<Users class="h-8 w-8 text-muted-foreground/40 animate-pulse" />
						<p class="text-xs font-semibold">Tidak ada peserta ujian yang sedang aktif.</p>
						<p class="text-xs text-muted-foreground max-w-[200px]">Data peserta akan muncul di sini secara real-time saat mereka memulai ujian.</p>
					</div>
				{:else}
					{#each Object.values(monitoredStudents) as student}
						{@const uaInfo = parseUserAgent(student.userAgent)}
						<div class="bg-muted/30 hover:bg-muted/40 border border-border p-4 rounded-xl flex flex-col gap-3 transition-all duration-300 shadow-sm relative overflow-hidden group">
							<!-- Top border accent for alert states -->
							{#if student.status === 'blur'}
								<div class="absolute top-0 left-0 right-0 h-1 bg-amber-500 animate-pulse"></div>
							{:else if student.cheatCount > 3}
								<div class="absolute top-0 left-0 right-0 h-1 bg-red-500"></div>
							{/if}
							
							<div class="flex items-start justify-between gap-4">
								<div class="space-y-0.5 min-w-0 flex-1">
									<div class="flex items-center space-x-2">
										<p class="text-xs font-bold text-foreground truncate">{student.name}</p>
										<!-- Realtime Active Status Dot -->
										<span class="relative flex h-2 w-2">
											{#if student.status === 'active' || student.status === 'started'}
												<span class="animate-ping absolute inline-flex h-full w-full rounded-full bg-emerald-400 opacity-75"></span>
												<span class="relative inline-flex rounded-full h-2 w-2 bg-emerald-500"></span>
											{:else if student.status === 'blur'}
												<span class="animate-ping absolute inline-flex h-full w-full rounded-full bg-amber-400 opacity-75"></span>
												<span class="relative inline-flex rounded-full h-2 w-2 bg-amber-500 animate-pulse"></span>
											{:else if student.status === 'submitted'}
												<span class="relative inline-flex rounded-full h-2 w-2 bg-blue-500"></span>
											{:else}
												<span class="relative inline-flex rounded-full h-2 w-2 bg-zinc-400"></span>
											{/if}
										</span>
									</div>
									<p class="text-xs text-muted-foreground truncate">{student.email}</p>
									{#if student.examTitle}
										<p class="text-xs font-semibold text-primary truncate mt-1 flex items-center">
											<FileText class="h-3 w-3 mr-1 shrink-0" />
											<span>{student.examTitle}</span>
										</p>
									{/if}
								</div>

								<div class="flex flex-col items-end shrink-0 gap-1.5">
									<!-- Status Badge -->
									<span class="px-2 py-0.5 rounded text-xs font-bold uppercase tracking-wider border
										{student.status === 'active' || student.status === 'started' ? 'bg-emerald-500/10 dark:bg-emerald-950/40 text-emerald-600 dark:text-emerald-400 border-emerald-500/20 dark:border-emerald-900/50' : ''}
										{student.status === 'blur' ? 'bg-amber-500/10 dark:bg-amber-950/20 text-amber-600 dark:text-amber-400 border-amber-500/20 dark:border-amber-900/50' : ''}
										{student.status === 'idle' ? 'bg-muted text-muted-foreground border-border' : ''}
										{student.status === 'submitted' ? 'bg-blue-500/10 dark:bg-blue-950/40 text-blue-600 dark:text-blue-400 border-blue-500/20 dark:border-blue-900/50' : ''}
									">
										{student.status}
									</span>

									<!-- Cheat Warnings Badge -->
									{#if student.cheated}
										<span class="px-2 py-0.5 rounded-md text-xs font-black bg-destructive text-destructive-foreground">CURANG</span>
									{/if}
									{#if student.cheatCount > 0}
										<span class="px-2 py-0.5 rounded-full text-xs font-bold bg-red-500/10 dark:bg-red-950/60 border border-red-500/30 dark:border-red-900 text-red-700 dark:text-red-300 flex items-center space-x-1 animate-bounce">
											<AlertTriangle class="h-2.5 w-2.5" />
											<span>{student.cheatCount} Kecurangan</span>
										</span>
									{/if}
								</div>
							</div>

							<!-- Metadatas Row (IP, User Agent Device) -->
							<div class="flex flex-wrap items-center gap-2 pt-2 border-t border-border/60">
								<!-- IP Badge -->
								<div class="bg-muted/70 text-muted-foreground border border-border px-2 py-0.5 rounded-md text-xs flex items-center font-mono" title="IP Address">
									<Globe class="h-2.5 w-2.5 mr-1 text-muted-foreground" />
									<span>{student.ipAddress || '-'}</span>
								</div>

								<!-- Device User-Agent Info -->
								{#if uaInfo.device !== 'unknown'}
									<div class="bg-muted/70 text-muted-foreground border border-border px-2 py-0.5 rounded-md text-xs flex items-center" title={student.userAgent}>
											{#if uaInfo.device === 'desktop'}
												<Monitor class="h-2.5 w-2.5 mr-1 text-muted-foreground" />
											{:else if uaInfo.device === 'mobile'}
												<Smartphone class="h-2.5 w-2.5 mr-1 text-muted-foreground" />
											{:else}
												<Laptop class="h-2.5 w-2.5 mr-1 text-muted-foreground" />
											{/if}
											<span>{uaInfo.browser} ({uaInfo.os})</span>
									</div>
								{:else}
									<div class="bg-muted/70 text-muted-foreground border border-border px-2 py-0.5 rounded-md text-xs flex items-center" title="Unknown Device">
										<Monitor class="h-2.5 w-2.5 mr-1 text-muted-foreground" />
										<span>{uaInfo.browser}</span>
									</div>
								{/if}
								
								<!-- Heartbeat Clock -->
								<div class="text-xs text-muted-foreground flex items-center ml-auto">
									<Clock class="h-3 w-3 mr-1 text-muted-foreground" />
									<span>{student.lastActive}</span>
								</div>
							</div>

							<!-- Force Submit Action (only for active students) -->
							{#if student.status === 'active' || student.status === 'started' || student.status === 'blur'}
								<div class="border-t border-border/60 pt-2">
									<button
										onclick={() => forceSubmitStudent(student)}
										disabled={forceSubmitLoading === student.email}
										class="w-full flex items-center justify-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-bold uppercase tracking-wider transition-all duration-200 cursor-pointer
											{forceSubmitLoading === student.email
												? 'bg-muted text-muted-foreground cursor-not-allowed'
												: 'bg-red-500/10 hover:bg-red-500/20 text-red-700 dark:text-red-400 border border-red-500/30 hover:border-red-500/60'}"
										title="Paksa kumpulkan ujian siswa ini"
									>
										<Zap class="h-3 w-3" />
										<span>{forceSubmitLoading === student.email ? 'Memproses...' : 'Force Submit'}</span>
									</button>
								</div>
							{/if}
						</div>
					{/each}
				{/if}
			</div>
		</div>

		<!-- Right: Real-time Audit Logs -->
		<div class="lg:col-span-7 bg-card border border-border rounded-2xl p-5 shadow-sm flex flex-col justify-between space-y-4">
			<div class="flex items-center justify-between border-b border-border pb-3">
				<div class="flex items-center space-x-2">
					<span class="relative flex h-2.5 w-2.5">
						<span class="animate-ping absolute inline-flex h-full w-full rounded-full bg-red-400 opacity-75"></span>
						<span class="relative inline-flex rounded-full h-2.5 w-2.5 bg-red-500"></span>
					</span>
					<h3 class="text-sm font-bold text-foreground uppercase tracking-wider">Activity Audit Logs (Live)</h3>
				</div>
				
				<div class="flex items-center gap-2">
					<button 
						onclick={exportAuditLogs}
						class="text-xs bg-emerald-500/10 hover:bg-emerald-500/20 text-emerald-600 dark:text-emerald-400 border border-emerald-500/30 px-3 py-1.5 rounded-xl font-bold transition-all cursor-pointer flex items-center space-x-1">
						<Download class="h-3 w-3" />
						<span>Export Excel</span>
					</button>
					<button 
						onclick={clearLogs}
						class="text-xs bg-muted hover:bg-muted/80 text-foreground border border-border px-3 py-1.5 rounded-xl font-bold transition-all cursor-pointer flex items-center space-x-1">
						<Trash2 class="h-3 w-3" />
						<span>Clear Logs</span>
					</button>
				</div>
			</div>

			<!-- Logs viewport -->
			<div class="bg-muted/30 border border-border rounded-xl p-4 h-[430px] overflow-y-auto space-y-2.5 font-mono text-xs scrollbar-thin">
				{#if auditLogs.length === 0}
					<div class="flex flex-col items-center justify-center h-full text-muted-foreground italic space-y-2">
						<FileText class="h-8 w-8 text-muted-foreground" />
						<span>Belum ada log aktivitas real-time yang terdeteksi.</span>
					</div>
				{:else}
					{#each auditLogs as log}
						<div class="p-2.5 rounded-lg border leading-relaxed flex items-start space-x-2.5 transition-all duration-300
							{log.type === 'warning' ? 'bg-red-500/10 dark:bg-red-950/20 border-red-500/20 dark:border-red-900/40 text-red-600 dark:text-red-300' : ''}
							{log.type === 'success' ? 'bg-emerald-500/10 dark:bg-emerald-950/20 border-emerald-500/20 dark:border-emerald-900/40 text-emerald-600 dark:text-emerald-300' : ''}
							{log.type === 'info' ? 'bg-muted border border-border text-muted-foreground' : ''}
						">
							<span class="text-muted-foreground select-none">[{log.time}]</span>
							<div class="space-y-1">
								<p class="font-bold text-foreground">{log.name} ({log.email})</p>
								<p class="text-foreground">{log.event}</p>
							</div>
						</div>
					{/each}
				{/if}
			</div>

			<div class="text-xs text-muted-foreground flex items-center justify-between px-1">
				<span>Audit logs diperbarui secara otomatis via koneksi WebSocket yang aktif.</span>
				<span>Total Log: {auditLogs.length}</span>
			</div>
		</div>

	</div>

</div>
