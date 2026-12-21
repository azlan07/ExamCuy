<script lang="ts">
	import { toast } from 'svelte-sonner';
	import './layout.css';
	import favicon from '#lib/assets/favicon.svg';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { authStore } from '#lib';
	import { onMount } from 'svelte';
	import { 
		LogOut, 
		Award, 
		ShieldAlert, 
		
		User, 
		Sun, 
		Moon, 
		LayoutDashboard, 
		FileText, 
		Menu, 
		X,
		Wifi,
		WifiOff,
		CheckCircle2,
		Activity,
		Users
	} from 'lucide-svelte';
	import { Toaster } from '#lib/components/shadcn/ui/sonner/index.ts';

	let { children } = $props();

	// Sidebar mobile open state
	let mobileSidebarOpen = $state(false);

	// Theme controller state (default to light)
	let theme = $state<'light' | 'dark'>('light');

	// Compute active page title for authenticated navbar breadcrumbs
	let pageTitle = $derived.by(() => {
		const path = page.url.pathname;
		if (path.includes('/student/dashboard')) return 'Student Dashboard';
		if (path.includes('/teacher/dashboard')) return 'Dashboard';
		if (path.includes('/teacher/bank-soal')) return 'Question Bank';
		if (path.includes('/teacher/persiapan-ujian')) return 'Exam Preparation';
		if (path.includes('/admin/users')) return 'Manajemen User';
		return 'Dashboard';
	});

	// Staff hear about cheating from any page; the dashboard also lists it.
	onMount(() =>
		authStore.onWs('cheat_warning', (data) => {
			if (data.terminated) toast.error(`${data.name}: ujian ditutup karena curang`, { duration: 30000 });
			else if (data.strike) toast.warning(`${data.name}: ${data.event} (${data.count}/${data.max})`, { duration: 10000 });
		})
	);

	let isExamMode = $derived(page.url.pathname.startsWith('/student/exam/'));

	onMount(() => {
		const savedTheme = localStorage.getItem('theme');
		if (savedTheme === 'dark') {
			theme = 'dark';
			document.documentElement.classList.add('dark');
		} else {
			theme = 'light';
			document.documentElement.classList.remove('dark');
		}
	});

	function toggleTheme() {
		if (theme === 'light') {
			theme = 'dark';
			document.documentElement.classList.add('dark');
			localStorage.setItem('theme', 'dark');
		} else {
			theme = 'light';
			document.documentElement.classList.remove('dark');
			localStorage.setItem('theme', 'light');
		}
	}

	// Svelte 5 effect for route guarding
	$effect(() => {
		const path = page.url.pathname;
		const isAuth = authStore.isAuthenticated;
		const user = authStore.user;

		if (!isAuth) {
			// Redirect to login if trying to access dashboard paths without authorization
			if (path.startsWith('/student') || path.startsWith('/teacher') || path.startsWith('/admin')) {
				goto('/login');
			}
		} else if (user) {
			// Redirect to appropriate dashboard if visiting login while already authenticated
			if (path === '/login') {
				if (user.role === 'student') {
					goto('/student/dashboard');
				} else {
					goto('/teacher/dashboard');
				}
			}

			// Prevent students from accessing teacher dashboard
			if (path.startsWith('/teacher') && user.role === 'student') {
				goto('/student/dashboard');
			}

			// User management is for admins only
			if (path.startsWith('/admin') && user.role !== 'admin' && user.role !== 'super_admin') {
				goto(user.role === 'student' ? '/student/dashboard' : '/teacher/dashboard');
			}

			// Prevent teachers from accessing student dashboard
			if (path.startsWith('/student') && user.role !== 'student') {
				goto('/teacher/dashboard');
			}
		}
	});

	function handleLogout() {
		authStore.logout(true);
	}
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
	<title>Examify CBT Platform</title>
</svelte:head>

<!-- Theme Wrapper with soft transition -->
<div class="relative min-h-screen bg-background text-foreground transition-colors duration-300 font-sans flex flex-col justify-between">
	<Toaster />
	
	<!-- UNAUTHENTICATED LAYOUT (Public Home, Login Screen) -->
	{#if !authStore.isAuthenticated}
		<!-- Public Top Navbar (Only show if NOT on the home page '/' to avoid duplicate navbar) -->

		{#if page.url.pathname !== '/'}
			<header
				class="border-b border-border bg-card/65 backdrop-blur-md sticky top-0 z-50 transition-all duration-300"
			>
				<div
					class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 h-16 flex items-center justify-between"
				>
					<!-- Logo -->
					<a href="/" class="flex items-center space-x-3">
						<div class="bg-primary p-2 rounded-lg text-primary-foreground shadow shadow-primary/30">
							<Award class="h-5.5 w-5.5" />
						</div>
						<span class="text-md font-bold tracking-tight bg-gradient-to-r from-foreground via-primary-foreground to-indigo-500 bg-clip-text text-transparent">Examify</span>
					</a>

					<!-- Public Right Navigation -->
					<div class="flex items-center space-x-4">
						{#if page.url.pathname !== '/login'}
							<a
								href="/login"
								class="text-xs font-bold text-primary bg-primary/10 hover:bg-primary/20 px-4 py-2 rounded-xl transition-all">
								Login
							</a>
						{:else}
							<a 
								href="/" 
								class="text-xs font-bold text-muted-foreground hover:text-foreground px-4 py-2 transition-all">
								Home
							</a>
						{/if}

						<!-- Theme Switcher -->
						<button 
							aria-label="Ganti tema terang/gelap"
					onclick={toggleTheme}
							class="bg-card hover:bg-muted text-foreground border border-border p-2 rounded-xl shadow transition-all cursor-pointer flex items-center justify-center">
							{#if theme === 'light'}
								<Moon class="h-4.5 w-4.5 text-indigo-500" />
							{:else}
								<Sun class="h-4.5 w-4.5 text-amber-400" />
							{/if}
						</button>
					</div>
				</div>
			</header>
		{/if}
		
		<!-- Main Content Wrapper -->
		<main class="flex-grow">
			{#if page.url.pathname.startsWith('/student') || page.url.pathname.startsWith('/teacher')}
				<div
					class="flex flex-col items-center justify-center min-h-[60vh] space-y-3"
				>
					<div
						class="animate-spin rounded-full h-6 w-6 border-2 border-primary border-t-transparent"
					></div>

					<p class="text-xs text-muted-foreground font-bold">Mengamankan sesi dan mengalihkan...</p>
				</div>
			{:else}
				{@render children()}
			{/if}
		</main>

		<!-- Public Footer -->
		<footer class="border-t border-border bg-card/45 py-8 text-xs text-muted-foreground transition-all duration-300">
			<div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 flex flex-col sm:flex-row items-center justify-between gap-4">
				<div class="flex items-center space-x-2">
					<div class="bg-primary/10 p-1 rounded text-primary">
						<Award class="h-4 w-4" />
					</div>
					<span>© 2026 Examify CBT Platform. Semua hak cipta dilindungi.</span>
				</div>
				<div class="flex space-x-6">
					<a href="https://svelte.dev" target="_blank" rel="noreferrer" class="hover:text-foreground transition-colors">Svelte Docs</a>
					<a href="https://tailwindcss.com" target="_blank" rel="noreferrer" class="hover:text-foreground transition-colors">Tailwind CSS</a>
					<span class="hidden md:inline hover:text-foreground cursor-default">Mode Ujian Terkunci</span>
				</div>
			</div>
		</footer>
	{:else}
		<!-- AUTHENTICATED LAYOUT (Sidebar + Top Navbar + Mainpane + Footer) -->
		<div class="flex flex-row min-h-screen relative flex-grow">
			
			<!-- Mobile Hamburger Toggle button -->
			{#if !isExamMode}
			<div class="lg:hidden absolute top-4 left-4 z-40 flex items-center space-x-3">
				<button 
					aria-label="Buka menu"
					onclick={() => mobileSidebarOpen = !mobileSidebarOpen}
					class="bg-card text-foreground p-2 rounded-xl border border-border hover:bg-muted shadow transition-all cursor-pointer">
					<Menu class="h-5 w-5" />
				</button>
			</div>
			{/if}

			<!-- Mobile Theme toggle placed on top-right during auth -->
			{#if !isExamMode}
			<div class="lg:hidden absolute top-4 right-4 z-40">
				<button 
					aria-label="Ganti tema terang/gelap"
					onclick={toggleTheme}
					class="bg-card text-foreground p-2 rounded-xl border border-border hover:bg-muted shadow transition-all cursor-pointer flex items-center justify-center">
					{#if theme === 'light'}
						<Moon class="h-4 w-4 text-indigo-500" />
					{:else}
						<Sun class="h-4 w-4 text-amber-400" />
					{/if}
				</button>
			</div>
			{/if}

			<!-- Sidebar Mobile Backdrop overlay -->
			{#if mobileSidebarOpen}
				<div 
					onclick={() => mobileSidebarOpen = false}
					onkeydown={(e) => { if (e.key === 'Enter' || e.key === ' ') mobileSidebarOpen = false; }}
					role="button"
					tabindex="0"
					class="lg:hidden fixed inset-0 bg-black/55 backdrop-blur-xs z-40 transition-opacity">
				</div>
			{/if}

			<!-- SIDEBAR PANEL (Left Side) -->
			{#if !isExamMode}
			<aside class="fixed lg:sticky top-0 left-0 z-50 w-64 h-screen max-h-screen bg-card border-r border-border flex flex-col justify-between p-5 transition-transform duration-300 shrink-0
				{mobileSidebarOpen ? 'translate-x-0' : '-translate-x-full lg:translate-x-0'}">

					<div class="space-y-6 flex flex-col min-h-0 flex-1">
						<!-- Sidebar Header / Logo -->
					<div class="flex items-center justify-between border-b border-border pb-4 shrink-0">
							<a href="/" class="flex items-center space-x-3">
							<div class="bg-primary p-1.5 rounded-lg text-primary-foreground shadow shadow-primary/30">
								<Award class="h-5 w-5" />
							</div>
							<span class="text-lg font-bold tracking-tight bg-gradient-to-r from-foreground via-primary-foreground to-indigo-500 bg-clip-text text-transparent">Examify</span>
							</a>
							<button
								onclick={() => mobileSidebarOpen = false}
							class="lg:hidden text-muted-foreground hover:text-foreground p-1 hover:bg-muted rounded-lg cursor-pointer">
							<X class="h-4 w-4" />
						</button>
						</div>

						<!-- Navigation Menu list -->
						<nav class="space-y-1.5 overflow-y-auto flex-1 pr-1">
							{#if authStore.user?.role === 'student'}
								<!-- Student Navigation -->
								<a
									href="/student/dashboard"
									onclick={() => mobileSidebarOpen = false}
									class="flex items-center space-x-3 px-4 py-2.5 rounded-xl text-xs font-bold transition-all
									{page.url.pathname === '/student/dashboard'
										? 'bg-primary text-primary-foreground shadow shadow-primary/20'
										: 'text-muted-foreground hover:text-foreground hover:bg-muted'}">
									<LayoutDashboard class="h-4 w-4" />
									<span>Dashboard</span>
								</a>
							{:else}
								<!-- Teacher/Admin Navigation -->
								<a
									href="/teacher/dashboard"
									onclick={() => mobileSidebarOpen = false}
									class="flex items-center space-x-3 px-4 py-2.5 rounded-xl text-xs font-bold transition-all
									{page.url.pathname === '/teacher/dashboard'
										? 'bg-primary text-primary-foreground shadow shadow-primary/20'
										: 'text-muted-foreground hover:text-foreground hover:bg-muted'}">
									<LayoutDashboard class="h-4 w-4" />
									<span>Dashboard</span>
								</a>

								<a
									href="/teacher/bank-soal"
									onclick={() => mobileSidebarOpen = false}
									class="flex items-center space-x-3 px-4 py-2.5 rounded-xl text-xs font-bold transition-all
									{page.url.pathname === '/teacher/bank-soal'
										? 'bg-primary text-primary-foreground shadow shadow-primary/20'
										: 'text-muted-foreground hover:text-foreground hover:bg-muted'}">
									<FileText class="h-4 w-4" />
									<span>Bank Soal</span>
								</a>

								<a
									href="/teacher/persiapan-ujian"
									onclick={() => mobileSidebarOpen = false}
									class="flex items-center space-x-3 px-4 py-2.5 rounded-xl text-xs font-bold transition-all
									{page.url.pathname === '/teacher/persiapan-ujian'
										? 'bg-primary text-primary-foreground shadow shadow-primary/20'
										: 'text-muted-foreground hover:text-foreground hover:bg-muted'}">
									<Activity class="h-4 w-4" />
									<span>Persiapan Ujian</span>
								</a>


								{#if authStore.user?.role === 'super_admin' || authStore.user?.role === 'admin'}
									<a
										href="/admin/users"
										onclick={() => mobileSidebarOpen = false}
										class="flex items-center space-x-3 px-4 py-2.5 rounded-xl text-xs font-bold transition-all
										{page.url.pathname === '/admin/users'
											? 'bg-primary text-primary-foreground shadow shadow-primary/20'
											: 'text-muted-foreground hover:text-foreground hover:bg-muted'}">
										<Users class="h-4 w-4" />
										<span>Manajemen User</span>
									</a>
								{/if}
							{/if}
						</nav>
					</div>

					<!-- Sidebar Footer -->
				<div class="space-y-4 border-t border-border pt-4 shrink-0">

						<!-- Theme Switcher Row -->
					<div class="flex items-center justify-between bg-muted/50 p-2.5 rounded-xl border border-border/60">
						<span class="text-xs font-bold text-muted-foreground uppercase tracking-wide">Mode Tema</span>
							<button
								aria-label="Ganti tema terang/gelap"
								onclick={toggleTheme}
							class="bg-card border border-border p-1.5 rounded-lg text-foreground hover:bg-muted transition-all cursor-pointer flex items-center justify-center">
								{#if theme === 'light'}
									<Moon class="h-3.5 w-3.5 text-indigo-500" />
								{:else}
									<Sun class="h-3.5 w-3.5 text-amber-400" />
								{/if}
							</button>
						</div>

						<!-- User Profile Info -->
					<div class="flex items-center space-x-2.5 bg-muted/30 p-2.5 border border-border/40 rounded-xl text-xs">
						<div class="bg-primary/10 text-primary p-1 rounded-lg">
							<User class="h-4 w-4" />
						</div>
							<div class="text-left leading-tight min-w-0 flex-1">
								<p class="font-bold text-foreground truncate">{authStore.user?.name}</p>
							<span class="text-xs uppercase font-bold tracking-wider text-muted-foreground">{authStore.user?.role}</span>
							</div>
						</div>

						<!-- Logout Action -->
						<button
							onclick={handleLogout}
						class="w-full flex items-center justify-center space-x-2 py-2.5 bg-destructive/10 hover:bg-destructive/20 border border-destructive/20 text-xs font-bold text-destructive rounded-xl transition-all cursor-pointer">
						<LogOut class="h-3.5 w-3.5" />
						<span>Logout</span>
					</button>

					</div>

				</aside>
			{/if}

			<!-- MAIN CONTENT WRAPPER GRID (Right Side) -->
			<div class="flex-1 min-w-0 flex flex-col justify-between">
				
				<!-- Authenticated Header Navbar (Top of main pane) -->
				{#if !isExamMode}
				<header class="h-16 border-b border-border bg-card/45 backdrop-blur-md pl-6 pr-16 lg:pr-6 flex items-center justify-between shrink-0 sticky top-0 z-30 transition-all duration-300">
						<!-- Breadcrumb Info -->
					<div class="hidden sm:flex items-center space-x-2 text-xs font-semibold text-muted-foreground">
							<span>CBT Portal</span>
							<span>/</span>
							<span class="text-foreground font-bold">{pageTitle}</span>
						</div>
					<div class="sm:hidden w-10"></div> <!-- Placeholder spacing for mobile menu button -->

						<!-- Real-time Status Badges -->
					<div class="flex items-center space-x-3.5">

							<!-- Backend Connection status -->
						<div class="flex items-center space-x-1.5 px-2.5 py-1 rounded-xl text-xs font-bold bg-muted/65 border border-border">
								<span class="relative flex h-2 w-2">
									{#if authStore.backendConnected}
									<span class="animate-ping absolute inline-flex h-full w-full rounded-full bg-emerald-400 opacity-75"></span>
									<span class="relative inline-flex rounded-full h-2 w-2 bg-emerald-500"></span>
									{:else}
									<span class="relative inline-flex rounded-full h-2 w-2 bg-rose-500"></span>
									{/if}
								</span>
								<span class="text-muted-foreground hidden xs:inline">Status:</span>
							<span class={authStore.backendConnected ? 'text-emerald-600 dark:text-emerald-400' : 'text-rose-500'}>
									{authStore.backendConnected ? 'Connected' : 'Disconnected'}
								</span>
							</div>

							<!-- Quick Desk Theme Toggle -->
							<button
								aria-label="Ganti tema terang/gelap"
								onclick={toggleTheme}
							class="hidden lg:flex bg-card hover:bg-muted text-foreground border border-border p-1.5 rounded-lg shadow transition-all cursor-pointer items-center justify-center">
								{#if theme === 'light'}
									<Moon class="h-4 w-4 text-indigo-500" />
								{:else}
									<Sun class="h-4 w-4 text-amber-400" />
								{/if}
							</button>
						</div>
					</header>
				{/if}

				<!-- Authenticated Page Body Outlet -->
				<main class="flex-grow p-4 lg:p-6">
					{@render children()}
				</main>

				<!-- Authenticated Page Footer -->
				<footer class="h-12 border-t border-border bg-card/30 px-6 flex items-center justify-between text-xs text-muted-foreground shrink-0 transition-all duration-300">
					<div class="flex items-center space-x-1">
						<Activity class="h-3.5 w-3.5 text-primary shrink-0" />
						<span>Examify Engine v2.0 • Status Sistem: OK</span>
					</div>
					<span>Tingkat Keamanan Ujian: Mode Terkunci + Pantauan Langsung</span>
				</footer>

			</div>

		</div>
	{/if}

</div>
