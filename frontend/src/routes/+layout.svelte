<script lang="ts">
	import { toast } from 'svelte-sonner';
	import './layout.css';
	import { page } from '$app/state';
	import { afterNavigate, goto } from '$app/navigation';
	import { authStore } from '#lib';
	import { onMount } from 'svelte';
	import { LogOut, Sun, Moon, LayoutDashboard, BookOpen, ClipboardList, Users, Menu, School, X } from 'lucide-svelte';
	import Brand from '#lib/components/Brand.svelte';
	import ChangePassword from '#lib/components/ChangePassword.svelte';
	import Credit from '#lib/components/Credit.svelte';
	import { loadSchool } from '#lib/stores/school.svelte.ts';
	import { Toaster } from '#lib/components/shadcn/ui/sonner/index.ts';

	let { children } = $props();

	// Sidebar mobile open state
	let mobileSidebarOpen = $state(false);

	// Theme controller state (default to light)
	let theme = $state<'light' | 'dark'>('light');

	const roleLabels: Record<string, string> = { student: 'Siswa', teacher: 'Guru', admin: 'Admin', super_admin: 'Super admin' };
	let role = $derived(authStore.user?.role ?? 'student');
	let isAdmin = $derived(role === 'admin' || role === 'super_admin');
	let menu = $derived([
		{ href: '/teacher/dashboard', label: 'Pengawasan', icon: LayoutDashboard },
		{ href: '/teacher/bank-soal', label: 'Bank soal', icon: BookOpen },
		{ href: '/teacher/persiapan-ujian', label: 'Ujian', icon: ClipboardList },
		...(isAdmin ? [{ href: '/admin/users', label: 'Pengguna', icon: Users }, { href: '/admin/sekolah', label: 'Sekolah', icon: School }] : [])
	]);

	// Staff hear about cheating from any page; the dashboard also lists it.
	onMount(() =>
		authStore.onWs('cheat_warning', (data) => {
			if (data.terminated) toast.error(`${data.name}: ujian ditutup karena curang`, { duration: 30000 });
			else if (data.strike) toast.warning(`${data.name}: ${data.event} (${data.count}/${data.max})`, { duration: 10000 });
			else if (data.kind === 'multi_device' || data.kind === 'multi_screen') toast.warning(`${data.name}: ${data.event}`, { duration: 15000 });
		})
	);

	let isExamMode = $derived(page.url.pathname.startsWith('/student/exam/'));

	onMount(() => {
		loadSchool();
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

	// Each page settles in instead of snapping. Never on the exam screen.
	let main = $state<HTMLElement>();
	afterNavigate(({ from, to }) => {
		if (!main || !from || from.url.pathname === to?.url.pathname || matchMedia('(prefers-reduced-motion: reduce)').matches) return;
		main.animate([{ opacity: 0, transform: 'translateY(8px)' }, { opacity: 1, transform: 'none' }], { duration: 240, easing: 'cubic-bezier(0.23, 1, 0.32, 1)' });
	});

	function handleLogout() {
		authStore.logout(true);
	}
</script>

<svelte:head>
	<title>cuyexam</title>
</svelte:head>

{#snippet themeButton()}
	<button aria-label="Ganti tema terang/gelap" onclick={toggleTheme} class="flex h-10 w-10 items-center justify-center rounded-xl text-muted-foreground transition-ui hover:bg-muted hover:text-foreground">
		{#if theme === 'light'}<Moon class="h-5 w-5" />{:else}<Sun class="h-5 w-5" />{/if}
	</button>
{/snippet}

{#snippet connection()}
	{#if !authStore.backendConnected}
		<span role="status" class="flex items-center gap-2 rounded-full bg-destructive/10 px-3 py-1.5 text-xs font-semibold text-destructive">
			<span class="h-2 w-2 rounded-full bg-destructive"></span> Server terputus
		</span>
	{/if}
{/snippet}

<!-- Top centre: the bottom right is where dialogs keep their buttons. -->
<Toaster {theme} position="top-center" />

{#if !authStore.isAuthenticated}
	<div class="flex min-h-screen flex-col bg-background text-foreground">
		<header class="mx-auto flex h-18 w-full max-w-6xl items-center justify-between px-5 sm:px-8">
			<a href="/" aria-label="cuyexam, beranda"><Brand /></a>
			<div class="flex items-center gap-1">
				{@render themeButton()}
				{#if page.url.pathname !== '/login'}
					<a href="/login" class="rounded-xl bg-primary px-5 py-2.5 text-sm font-semibold text-primary-foreground transition-ui hover:bg-primary/90">Masuk</a>
				{/if}
			</div>
		</header>
		<main bind:this={main} class="flex flex-1 flex-col">
			{#if page.url.pathname.startsWith('/student') || page.url.pathname.startsWith('/teacher')}
				<p class="m-auto text-sm text-muted-foreground">Mengalihkan ke halaman masuk...</p>
			{:else}
				{@render children()}
			{/if}
		</main>
		<footer class="mx-auto flex w-full max-w-6xl justify-center px-5 py-6 sm:px-8"><Credit /></footer>
	</div>
{:else if isExamMode}
	<!-- No menu and no outside links here: every way out of an exam must be deliberate. -->
	<div class="min-h-screen bg-background text-foreground">{@render children()}</div>
{:else if role === 'student'}
	<div class="flex min-h-screen flex-col bg-background text-foreground">
		<header class="border-b border-border bg-card">
			<div class="mx-auto flex h-16 max-w-6xl items-center justify-between gap-3 px-4 sm:px-6">
				<a href="/student/dashboard" aria-label="cuyexam, dasbor"><Brand /></a>
				<div class="flex min-w-0 items-center gap-1">
					{@render connection()}
					<p class="hidden truncate px-2 text-sm font-semibold sm:block">{authStore.user?.name}</p>
					{@render themeButton()}
					<button onclick={handleLogout} class="flex h-10 items-center gap-2 rounded-xl px-3 text-sm font-semibold text-muted-foreground transition-ui hover:bg-muted hover:text-foreground">
						<LogOut class="h-4 w-4" /> Keluar
					</button>
				</div>
			</div>
		</header>
		<main bind:this={main} class="mx-auto w-full max-w-6xl flex-1 px-4 py-6 sm:px-6 sm:py-8">{@render children()}</main>
		<footer class="mx-auto flex w-full max-w-6xl px-4 py-5 sm:px-6"><Credit /></footer>
	</div>
{:else}
	<div class="flex min-h-screen bg-background text-foreground">
		{#if mobileSidebarOpen}
			<button aria-label="Tutup menu" onclick={() => (mobileSidebarOpen = false)} class="fixed inset-0 z-40 animate-fade-in bg-black/50 lg:hidden"></button>
		{/if}

		<aside class="print:hidden fixed inset-y-0 left-0 z-50 flex w-60 shrink-0 flex-col border-r border-border bg-card transition-transform duration-200 ease-out lg:sticky lg:top-0 lg:h-screen {mobileSidebarOpen ? 'translate-x-0' : '-translate-x-full lg:translate-x-0'}">
			<div class="flex h-16 items-center justify-between px-5">
				<a href="/teacher/dashboard" aria-label="cuyexam, dasbor"><Brand /></a>
				<button aria-label="Tutup menu" onclick={() => (mobileSidebarOpen = false)} class="flex h-10 w-10 items-center justify-center rounded-xl text-muted-foreground hover:bg-muted lg:hidden"><X class="h-5 w-5" /></button>
			</div>

			<nav class="flex-1 space-y-1 overflow-y-auto px-3 py-3" aria-label="Menu utama">
				{#each menu as item (item.href)}
					{@const active = page.url.pathname === item.href}
					<a href={item.href} onclick={() => (mobileSidebarOpen = false)} aria-current={active ? 'page' : undefined}
						class="flex items-center gap-3 rounded-xl px-3 py-2.5 text-sm font-semibold transition-ui {active ? 'bg-primary/10 text-primary' : 'text-muted-foreground hover:bg-muted hover:text-foreground'}">
						<item.icon class="h-5 w-5" />
						{item.label}
					</a>
				{/each}
			</nav>

			<div class="space-y-1 border-t border-border p-3">
				<div class="flex items-center gap-1">
					<div class="min-w-0 flex-1 px-2">
						<p class="truncate text-sm font-semibold">{authStore.user?.name}</p>
						<p class="text-xs text-muted-foreground">{roleLabels[role] ?? role}</p>
					</div>
					{@render themeButton()}
					<button aria-label="Keluar" title="Keluar" onclick={handleLogout} class="flex h-10 w-10 items-center justify-center rounded-xl text-muted-foreground transition-ui hover:bg-destructive/10 hover:text-destructive"><LogOut class="h-5 w-5" /></button>
				</div>
				<ChangePassword />
				<div class="px-2 pt-2 pb-1"><Credit /></div>
			</div>
		</aside>

		<div class="flex min-w-0 flex-1 flex-col">
			<header class="sticky top-0 z-30 flex h-14 items-center justify-between border-b border-border bg-card px-3 lg:hidden print:hidden">
				<button aria-label="Buka menu" onclick={() => (mobileSidebarOpen = true)} class="flex h-10 w-10 items-center justify-center rounded-xl hover:bg-muted"><Menu class="h-5 w-5" /></button>
				<Brand size="sm" />
				<span class="w-10"></span>
			</header>
			<main bind:this={main} class="mx-auto w-full max-w-[90rem] flex-1 px-4 py-6 lg:px-8 lg:py-8 print:max-w-none print:p-0">
				{#if !authStore.backendConnected}<div class="mb-4 flex">{@render connection()}</div>{/if}
				{@render children()}
			</main>
		</div>
	</div>
{/if}
