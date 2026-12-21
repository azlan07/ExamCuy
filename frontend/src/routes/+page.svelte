<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { TiptapEditor, authStore } from '#lib';
	import {
		Award,
		BookOpen,
		Clock,
		FileText,
		Shield,
		Users,
		ArrowRight,
		Sparkles,
		Brain,
		Cpu,
		Database,
		Lock,
		AlertTriangle,
		CheckCircle,
		RefreshCw,
		Eye,
		Activity,
		FileSpreadsheet,
		ChevronRight
	} from 'lucide-svelte';

	// Svelte 5 state runes
	let activeTab = $state<'overview' | 'editor' | 'anticheat'>('overview');
	let editorContent = $state('<p><strong>Soal Ujian:</strong> Jelaskan proses fotosintesis pada tumbuhan hijau secara singkat dan sebutkan faktor utamanya!</p>');
	let selectedQuestionType = $state<'multiple-choice' | 'essay' | 'matching'>('essay');
	let cheatLogs = $state<{ time: string; event: string; type: 'warning' | 'info' | 'success' }[]>([
		{ time: '03:55:00', event: 'Sesi Ujian S2-Matematika dimulai oleh Admin', type: 'info' },
		{ time: '03:55:05', event: 'Siswa login dari IP 192.168.1.45 (Mode terkunci aktif)', type: 'success' }
	]);
	let lastSyncTime = $state<string>('');
	let syncStatus = $state<'synced' | 'syncing'>('synced');

	// Redirect signed-in users and run the autosave demo
	onMount(() => {
		// Redirect if authenticated
		if (authStore.isAuthenticated && authStore.user) {
			if (authStore.user.role === 'student') {
				goto('/student/dashboard');
			} else {
				goto('/teacher/dashboard');
			}
		}

		lastSyncTime = new Date().toLocaleTimeString();

		// Auto sync simulator (saves local storage and notifies server)
		const syncInterval = setInterval(() => {
			syncStatus = 'syncing';
			setTimeout(() => {
				syncStatus = 'synced';
				lastSyncTime = new Date().toLocaleTimeString();
			}, 800);
		}, 15000);

		// Anti-cheat simulation: intercept tab switch (blur/focus events)
		const handleBlur = () => {
			cheatLogs = [
				{
					time: new Date().toLocaleTimeString(),
					event: '⚠️ DETEKSI CURANG: Siswa meninggalkan halaman ujian (Window Blur)',
					type: 'warning'
				},
				...cheatLogs
			];
		};

		const handleFocus = () => {
			cheatLogs = [
				{
					time: new Date().toLocaleTimeString(),
					event: 'ℹ️ Siswa kembali fokus ke halaman ujian (Window Focus)',
					type: 'success'
				},
				...cheatLogs
			];
		};

		window.addEventListener('blur', handleBlur);
		window.addEventListener('focus', handleFocus);

		return () => {
			clearInterval(syncInterval);
			window.removeEventListener('blur', handleBlur);
			window.removeEventListener('focus', handleFocus);
		};
	});

	function handleEditorUpdate(html: string) {
		editorContent = html;
	}

	function clearLogs() {
		cheatLogs = [{ time: new Date().toLocaleTimeString(), event: 'Log dibersihkan oleh pengawas.', type: 'info' }];
	}
</script>

<svelte:head>
	<title>Examify - CBT Platform Modern & Aman</title>
</svelte:head>

<div class="relative min-h-screen bg-background text-foreground overflow-x-hidden font-sans transition-colors duration-300">
	
	<!-- Background Glowing Blobs -->
	<div class="absolute top-[-10%] right-[-5%] w-[350px] md:w-[600px] h-[350px] md:h-[600px] bg-primary/5 dark:bg-primary/10 rounded-full blur-[100px] -z-10 animate-pulse"></div>
	<div class="absolute bottom-[20%] left-[-10%] w-[300px] md:w-[500px] h-[300px] md:h-[500px] bg-indigo-500/5 dark:bg-indigo-500/10 rounded-full blur-[80px] -z-10"></div>
	
	<!-- Top Navigation Bar -->
	<header class="border-b border-border bg-card/65 backdrop-blur-md sticky top-0 z-50">
		<div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 min-h-16 py-2 flex flex-wrap items-center justify-between gap-2">
			<div class="flex items-center space-x-3">
				<div class="bg-primary p-2 rounded-lg text-primary-foreground shadow shadow-primary/30">
					<Award class="h-6 w-6" />
				</div>
				<span class="text-xl font-bold tracking-tight bg-gradient-to-r from-foreground to-primary bg-clip-text text-transparent">Examify</span>
			</div>
			
			<div class="order-last w-full sm:order-none sm:w-auto flex space-x-1 overflow-x-auto bg-muted border border-border p-1 rounded-full">
				<button 
					onclick={() => activeTab = 'overview'} 
					class="px-4 py-1.5 rounded-full text-xs font-semibold transition-all duration-300 {activeTab === 'overview' ? 'bg-primary text-primary-foreground shadow-md' : 'text-muted-foreground hover:text-foreground'}">
					Overview
				</button>
				<button 
					onclick={() => activeTab = 'editor'} 
					class="px-4 py-1.5 rounded-full text-xs font-semibold transition-all duration-300 {activeTab === 'editor' ? 'bg-primary text-primary-foreground shadow-md' : 'text-muted-foreground hover:text-foreground'}">
					Try Editor
				</button>
				<button 
					onclick={() => activeTab = 'anticheat'} 
					class="px-4 py-1.5 rounded-full text-xs font-semibold transition-all duration-300 {activeTab === 'anticheat' ? 'bg-primary text-primary-foreground shadow-md' : 'text-muted-foreground hover:text-foreground'}">
					Anti-Cheat Simulator
				</button>
			</div>

			<div class="hidden sm:flex items-center space-x-4">
				{#if authStore.isAuthenticated}
					<button 
						onclick={() => {
							if (authStore.user?.role === 'student') goto('/student/dashboard');
							else goto('/teacher/dashboard');
						}}
						class="px-4 py-1.5 bg-primary hover:bg-primary/95 text-primary-foreground rounded-full text-xs font-semibold shadow-md transition-all cursor-pointer">
						Buka Dashboard
					</button>
				{:else}
					<button 
						onclick={() => goto('/login')}
						class="px-4 py-1.5 bg-primary hover:bg-primary/95 text-primary-foreground rounded-full text-xs font-semibold shadow-md transition-all cursor-pointer">
						Login Ujian
					</button>
				{/if}
			</div>
		</div>
	</header>

	<main class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8 md:py-16">
		
		<!-- TAB 1: OVERVIEW & LANDING HOME -->
		{#if activeTab === 'overview'}
			<!-- Hero Section -->
			<div class="text-center space-y-6 max-w-3xl mx-auto mb-16 md:mb-24">
				<div class="inline-flex items-center space-x-2 bg-muted/60 border border-border rounded-full px-4 py-1 text-xs text-primary font-medium">
					<Sparkles class="h-3.5 w-3.5" />
					<span>Ujian Online Terintegrasi & Anti Curang</span>
				</div>
				
				<h1 class="text-4xl sm:text-5xl md:text-6xl font-extrabold tracking-tight leading-none">
					Platform <span class="bg-gradient-to-r from-primary to-indigo-500 bg-clip-text text-transparent">CBT Modern</span> untuk Pendidikan Masa Kini
				</h1>
				
				<p class="text-muted-foreground text-lg md:text-xl font-normal leading-relaxed max-w-2xl mx-auto">
					Kendalikan seluruh alur ujian mulai dari bank soal interaktif, keamanan ketat terintegrasi Safe Exam Browser, sinkronisasi dual-layer instan, hingga penilaian otomatis.
				</p>
				
				<div class="flex flex-col sm:flex-row items-center justify-center gap-4 pt-4">
					{#if authStore.isAuthenticated}
						<button 
							onclick={() => {
								if (authStore.user?.role === 'student') goto('/student/dashboard');
								else goto('/teacher/dashboard');
							}}
							class="w-full sm:w-auto px-8 py-3.5 rounded-xl bg-primary hover:bg-primary/95 text-primary-foreground font-semibold shadow-lg shadow-primary/20 transition-all duration-300 flex items-center justify-center space-x-2 group cursor-pointer">
							<span>Ke Dashboard Anda</span>
							<ArrowRight class="h-4 w-4 transition-transform group-hover:translate-x-1" />
						</button>
					{:else}
						<button 
							onclick={() => goto('/login')}
							class="w-full sm:w-auto px-8 py-3.5 rounded-xl bg-primary hover:bg-primary/95 text-primary-foreground font-semibold shadow-lg shadow-primary/20 transition-all duration-300 flex items-center justify-center space-x-2 group cursor-pointer">
							<span>Mulai Ujian (Login)</span>
							<ArrowRight class="h-4 w-4 transition-transform group-hover:translate-x-1" />
						</button>
					{/if}
					<button 
						onclick={() => activeTab = 'editor'}
						class="w-full sm:w-auto px-8 py-3.5 rounded-xl bg-muted border border-border hover:bg-muted/80 text-foreground font-semibold transition-all duration-300 flex items-center justify-center space-x-2 cursor-pointer">
						<span>Buka Editor Soal</span>
					</button>
				</div>
			</div>

			<!-- Features Section -->
			<div class="space-y-12">
				<div class="text-center space-y-3">
					<h2 class="text-3xl font-bold text-foreground">Fitur Kunci Unggulan Platform</h2>
					<p class="text-muted-foreground max-w-xl mx-auto">Kami merancang platform CBT dengan mengutamakan performa, keamanan, dan fleksibilitas untuk guru & siswa.</p>
				</div>

				<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
					
					<!-- Card 1 -->
					<div class="bg-card border border-border rounded-2xl p-6 space-y-4 hover:border-primary/55 transition-all duration-300 group shadow-sm">
						<div class="bg-primary/10 text-primary p-3 rounded-xl w-fit group-hover:bg-primary/20 transition-all duration-300">
							<Shield class="h-6 w-6" />
						</div>
						<h3 class="text-lg font-bold text-foreground">Sistem Anti-Cheat</h3>
						<p class="text-xs text-muted-foreground leading-relaxed">
							Mode layar penuh, larangan salin-tempel dan klik kanan, pencatatan setiap kali siswa keluar, dan penutupan otomatis pada pelanggaran ketiga.
						</p>
					</div>

					<!-- Card 2 -->
					<div class="bg-card border border-border rounded-2xl p-6 space-y-4 hover:border-primary/55 transition-all duration-300 group shadow-sm">
						<div class="bg-indigo-500/10 text-indigo-550 dark:text-indigo-400 p-3 rounded-xl w-fit group-hover:bg-indigo-500/20 transition-all duration-300">
							<Database class="h-6 w-6" />
						</div>
						<h3 class="text-lg font-bold text-foreground">Dual-Layer Sync</h3>
						<p class="text-xs text-muted-foreground leading-relaxed">
							Jawaban disimpan instan ke dalam `localStorage` lokal klien dan disinkronkan secara berkala ke database postgres server setiap 30 detik.
						</p>
					</div>

					<!-- Card 3 -->
					<div class="bg-card border border-border rounded-2xl p-6 space-y-4 hover:border-primary/55 transition-all duration-300 group shadow-sm">
						<div class="bg-fuchsia-500/10 text-fuchsia-600 dark:text-fuchsia-400 p-3 rounded-xl w-fit group-hover:bg-fuchsia-500/20 transition-all duration-300">
							<Brain class="h-6 w-6" />
						</div>
						<h3 class="text-lg font-bold text-foreground">Multi-Tipe Soal</h3>
						<p class="text-xs text-muted-foreground leading-relaxed">
							Mendukung Pilihan Ganda (auto-skor), Menjodohkan (Matching drag-and-drop), dan Uraian/Esai dengan sistem rubrik penilaian mandiri.
						</p>
					</div>

					<!-- Card 4 -->
					<div class="bg-card border border-border rounded-2xl p-6 space-y-4 hover:border-primary/55 transition-all duration-300 group shadow-sm">
						<div class="bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 p-3 rounded-xl w-fit group-hover:bg-emerald-500/20 transition-all duration-300">
							<FileSpreadsheet class="h-6 w-6" />
						</div>
						<h3 class="text-lg font-bold text-foreground">Laporan Excel</h3>
						<p class="text-xs text-muted-foreground leading-relaxed">
							Export ringkasan hasil ujian secara instan ke file Excel berwarna untuk keperluan administrasi guru.
						</p>
					</div>

				</div>
			</div>
		{/if}

		<!-- TAB 2: LIVE TRYOUT EDITOR (TIPTAP) -->
		{#if activeTab === 'editor'}
			<div class="space-y-6 max-w-5xl mx-auto">
				<div class="flex flex-col md:flex-row md:items-center justify-between gap-4 border-b border-border pb-4">
					<div>
						<h2 class="text-2xl font-bold flex items-center space-x-2 text-foreground">
							<Cpu class="h-6 w-6 text-primary" />
							<span>Interactive Soal Builder</span>
						</h2>
						<p class="text-muted-foreground text-sm mt-1">Gunakan editor kaya fitur di bawah untuk mendesain pertanyaan ujian, dan lihat langsung preview HTML-nya.</p>
					</div>
					
					<div class="flex items-center space-x-3 bg-muted p-1 border border-border rounded-lg w-fit">
						<button 
							onclick={() => selectedQuestionType = 'essay'}
							class="px-3 py-1 rounded text-xs font-medium transition-all {selectedQuestionType === 'essay' ? 'bg-primary text-primary-foreground' : 'text-muted-foreground hover:text-foreground'}">
							Esai
						</button>
						<button 
							onclick={() => selectedQuestionType = 'multiple-choice'}
							class="px-3 py-1 rounded text-xs font-medium transition-all {selectedQuestionType === 'multiple-choice' ? 'bg-primary text-primary-foreground' : 'text-muted-foreground hover:text-foreground'}">
							Pilihan Ganda
						</button>
					</div>
				</div>

				<div class="grid grid-cols-1 lg:grid-cols-12 gap-8 items-start">
					
					<!-- Left column: Editor & Controls -->
					<div class="lg:col-span-7 space-y-6">
						<div class="bg-card border border-border rounded-2xl p-5 shadow-sm space-y-4">
							<div class="flex items-center justify-between">
								<span class="text-sm font-semibold text-foreground">Editor Konten Soal (HTML output)</span>
								<span class="text-xs bg-primary/15 text-primary border border-primary/20 px-2 py-0.5 rounded-full font-medium">Tiptap v3 Active</span>
							</div>
							
							<div class="bg-background border border-border rounded-xl p-4 min-h-[200px] text-foreground focus-within:border-primary/80 transition-all duration-300">
								<TiptapEditor content={editorContent} onUpdate={handleEditorUpdate} />
							</div>

							<!-- Custom styling instructions -->
							<div class="text-xs text-muted-foreground leading-relaxed bg-muted/40 p-3 rounded-lg border border-border/50 flex items-start space-x-2">
								<span class="text-primary">💡</span>
								<span>Tiptap ini memproses input teks tebal (bold), miring (italic), judul tingkat 1-3, dan secara otomatis menyiarkannya sebagai markup HTML untuk disimpan ke database.</span>
							</div>
						</div>
					</div>

					<!-- Right column: Simulated Preview Card -->
					<div class="lg:col-span-5 space-y-6">
						<div class="bg-card border border-border rounded-2xl p-5 shadow-sm space-y-4">
							<div class="flex items-center justify-between border-b border-border pb-3">
								<div class="flex items-center space-x-2">
									<Eye class="h-4.5 w-4.5 text-primary" />
									<span class="text-sm font-bold text-foreground">Live Simulator Tampilan Siswa</span>
								</div>
								<span class="text-xs uppercase tracking-wider font-semibold text-primary bg-primary/15 border border-primary/25 px-2 py-0.5 rounded-full">Active Preview</span>
							</div>

							<!-- Question Box Simulation -->
							<div class="bg-background border border-border rounded-xl p-5 space-y-4">
								<div class="flex items-center justify-between text-xs text-muted-foreground">
									<span class="font-medium text-primary">PERTANYAAN 01</span>
									<span class="font-semibold">Bobot: 10 Poin</span>
								</div>

								<!-- HTML content injected here safely -->
								<div class="prose prose-sm text-foreground leading-relaxed break-words">
									{@html editorContent}
								</div>

								<!-- Answer Fields Simulation -->
								<div class="border-t border-border pt-4 space-y-3">
									{#if selectedQuestionType === 'essay'}
										<span class="text-xs font-semibold text-muted-foreground">Jawaban Anda (Esai):</span>
										<textarea 
											placeholder="Tuliskan lembar jawaban esai Anda di sini..." 
											class="w-full min-h-[100px] bg-muted border border-border rounded-lg p-3 text-xs text-foreground focus:outline-none focus:border-primary transition-all"></textarea>
									{:else if selectedQuestionType === 'multiple-choice'}
										<span class="text-xs font-semibold text-muted-foreground">Pilih Salah Satu Jawaban:</span>
										<div class="space-y-2">
											{#each ['Opsi A: Proses penyusunan zat organik (glukosa) dari zat anorganik dengan bantuan cahaya.', 'Opsi B: Proses pembakaran energi dalam sel tumbuhan.', 'Opsi C: Penyerapan air melalui pembuluh xilem.', 'Opsi D: Proses pelepasan karbon dioksida di malam hari.'] as option, i}
												<label class="flex items-start space-x-3 p-3 bg-muted/40 hover:bg-muted/70 border border-border rounded-lg cursor-pointer text-xs text-foreground select-none transition-all">
													<input type="radio" name="simulated-option" class="mt-0.5 accent-primary" />
													<span>{option}</span>
												</label>
											{/each}
										</div>
									{/if}
								</div>
							</div>

							<!-- Sync Info Simulator -->
							<div class="flex items-center justify-between text-xs text-muted-foreground bg-muted/40 p-2.5 rounded-lg border border-border/40">
								<div class="flex items-center space-x-1.5">
									<span class="h-2 w-2 rounded-full {syncStatus === 'synced' ? 'bg-emerald-500 animate-pulse' : 'bg-amber-500 animate-spin'}"></span>
									<span>Siswa Answer-Sync: {syncStatus === 'synced' ? 'Tersimpan (Local + Server)' : 'Menyinkronkan...'}</span>
								</div>
								<span>Sinkron Terakhir: {lastSyncTime}</span>
							</div>

						</div>
					</div>

				</div>
			</div>
		{/if}

		<!-- TAB 3: ANTI-CHEAT MONITOR SIMULATOR -->
		{#if activeTab === 'anticheat'}
			<div class="space-y-6 max-w-4xl mx-auto">
				<div class="border-b border-border pb-4">
					<h2 class="text-2xl font-bold flex items-center space-x-2 text-foreground">
						<Lock class="h-6 w-6 text-primary" />
						<span>Anti-Cheat Real-time Simulator</span>
					</h2>
					<p class="text-muted-foreground text-sm mt-1">Simulasi sistem keamanan CBT. Pengawas dapat memantau aktivitas mencurigakan siswa secara langsung.</p>
				</div>

				<div class="grid grid-cols-1 md:grid-cols-12 gap-8 items-stretch">
					
					<!-- Guide explanation -->
					<div class="md:col-span-5 flex flex-col justify-between bg-card border border-border rounded-2xl p-6 shadow-sm space-y-6">
						<div class="space-y-4">
							<span class="text-xs font-extrabold text-primary uppercase tracking-widest">Cara Mencoba Simulasi</span>
							<h3 class="text-lg font-bold text-foreground leading-snug">Coba Pindah ke Tab/Aplikasi Lain di Komputer Anda</h3>
							<p class="text-xs text-muted-foreground leading-relaxed">
								Sistem ini mendengarkan event <code class="text-primary font-mono bg-muted px-1.5 py-0.5 rounded">window.blur</code> dan <code class="text-primary font-mono bg-muted px-1.5 py-0.5 rounded">window.focus</code>. 
								Ketika Anda keluar dari tab ini (misal: mencari jawaban di Google), sistem pengawasan kami akan secara otomatis mencatat percobaan kecurangan di Audit Log pengawas.
							</p>
						</div>

						<div class="bg-primary/10 border border-primary/20 rounded-xl p-4 space-y-2 text-xs">
							<div class="font-semibold text-primary flex items-center">
								<Activity class="h-4 w-4 mr-1.5" />
								<span>Protokol Keamanan CBT</span>
							</div>
							<ul class="list-disc pl-4 space-y-1 text-muted-foreground">
								<li>Kunci navigasi browser</li>
								<li>Nonaktifkan fungsi salin (copy-paste)</li>
								<li>Mode ujian terkunci dengan 3 kali peringatan</li>
								<li>Auto-block bila melampaui batas blur</li>
							</ul>
						</div>
					</div>

					<!-- Real-time logs dashboard -->
					<div class="md:col-span-7 bg-card border border-border rounded-2xl p-6 shadow-sm flex flex-col justify-between space-y-4">
						<div class="flex items-center justify-between border-b border-border pb-3">
							<div class="flex items-center space-x-2">
								<span class="relative flex h-2.5 w-2.5">
									<span class="animate-ping absolute inline-flex h-full w-full rounded-full bg-red-400 opacity-75"></span>
									<span class="relative inline-flex rounded-full h-2.5 w-2.5 bg-red-500"></span>
								</span>
								<span class="text-sm font-bold text-foreground">Live Monitor Audit Logs (Pengawas)</span>
							</div>
							
							<button 
								onclick={clearLogs}
								class="text-xs bg-muted hover:bg-muted/80 text-foreground border border-border px-2.5 py-1.5 rounded-lg font-bold transition-all cursor-pointer">
								Bersihkan Log
							</button>
						</div>

						<!-- Logs viewport -->
						<div class="bg-background border border-border rounded-xl p-4 h-[250px] overflow-y-auto space-y-3 font-mono text-xs scrollbar-thin">
							{#each cheatLogs as log}
								<div class="flex items-start space-x-2.5 p-2 rounded-lg border leading-tight transition-all duration-300
									{log.type === 'warning' ? 'bg-red-500/10 border-red-500/20 text-red-650 dark:text-red-300' : ''}
									{log.type === 'success' ? 'bg-emerald-500/10 border-emerald-500/20 text-emerald-600 dark:text-emerald-300' : ''}
									{log.type === 'info' ? 'bg-muted border border-border text-muted-foreground' : ''}
								">
									<span class="text-muted-foreground select-none">[{log.time}]</span>
									<span>{log.event}</span>
								</div>
							{/each}
						</div>

						<div class="text-xs text-muted-foreground flex items-center justify-between leading-normal px-1">
							<span>Simulator log bersifat real-time untuk simulasi web klien.</span>
							<span>Total Aktivitas: {cheatLogs.length}</span>
						</div>
					</div>

				</div>
			</div>
		{/if}

	</main>

	<!-- Footer -->
	<footer class="border-t border-border bg-card/65 py-8 mt-16 md:mt-32">
		<div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 flex flex-col sm:flex-row items-center justify-between gap-4 text-xs text-muted-foreground">
			<div class="flex items-center space-x-2">
				<div class="bg-primary/10 p-1.5 rounded text-primary">
					<Award class="h-4 w-4" />
				</div>
				<span>© 2026 Examify CBT Platform. All rights reserved.</span>
			</div>
			
			<div class="flex space-x-6">
				<a href="https://svelte.dev" target="_blank" rel="noreferrer" class="hover:text-foreground transition-colors">Svelte 5 Docs</a>
				<a href="https://tailwindcss.com" target="_blank" rel="noreferrer" class="hover:text-foreground transition-colors">Tailwind v4</a>
				<a href="https://tiptap.dev" target="_blank" rel="noreferrer" class="hover:text-foreground transition-colors">Tiptap Editor</a>
			</div>
		</div>
	</footer>

</div>
