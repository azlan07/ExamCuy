<script lang="ts">
	import { authStore } from '#lib';
	import { school } from '#lib/stores/school.svelte.ts';
	import AnswerSheet from '#lib/components/AnswerSheet.svelte';
	import { AlertTriangle, LoaderCircle, Eye, EyeOff } from 'lucide-svelte';

	let email = $state('');
	let password = $state('');
	let loading = $state(false);
	let errorMessage = $state('');
	let showPassword = $state(false);

	async function handleLogin(e: Event) {
		e.preventDefault();
		if (!email || !password) {
			errorMessage = 'Isi NIS atau email dan kata sandi dulu.';
			return;
		}

		loading = true;
		errorMessage = '';

		try {
			await authStore.login(email, password);
		} catch (err: any) {
			errorMessage = err.message || 'Gagal masuk. Periksa NIS atau email dan kata sandi.';
		} finally {
			loading = false;
		}
	}
</script>

<svelte:head>
	<title>Masuk | cuyexam</title>
</svelte:head>

<div class="mx-auto grid w-full max-w-6xl flex-1 items-center gap-16 px-5 py-8 sm:px-8 lg:grid-cols-2">
	<div class="mx-auto w-full max-w-sm animate-rise">
		{#if school.name}
			<div class="mb-7 flex items-center gap-3">
				{#if school.logo_url}<img src={school.logo_url} alt="" class="h-12 w-12 shrink-0 object-contain" />{/if}
				<p class="leading-snug font-semibold">{school.name}</p>
			</div>
		{/if}
		<h1 class="text-3xl font-bold">Masuk ke cuyexam</h1>
		<p class="mt-2 text-sm text-muted-foreground">Pakai akun di kartu login dari sekolah.</p>

		{#if errorMessage}
			<div role="alert" class="mt-6 flex animate-shake items-start gap-3 rounded-xl bg-destructive/10 p-4 text-sm text-destructive">
				<AlertTriangle class="mt-0.5 h-4 w-4 shrink-0" />
				<p>{errorMessage}</p>
			</div>
		{/if}

		<form onsubmit={handleLogin} class="mt-7 space-y-5">
			<div>
				<label for="email" class="mb-1.5 block text-sm font-semibold">NIS atau email</label>
				<input type="text" id="email" name="email" autocomplete="username" autocapitalize="none" spellcheck="false" bind:value={email} required placeholder="Misalnya 20260001"
					class="block h-12 w-full rounded-xl border border-input bg-card px-4 text-base transition-ui placeholder:text-muted-foreground/60 focus:border-primary" />
			</div>
			<div>
				<label for="password" class="mb-1.5 block text-sm font-semibold">Kata sandi</label>
				<div class="relative">
					<input type={showPassword ? 'text' : 'password'} id="password" name="password" autocomplete="current-password" bind:value={password} required
						class="block h-12 w-full rounded-xl border border-input bg-card pr-12 pl-4 text-base transition-ui focus:border-primary" />
					<button type="button" aria-label={showPassword ? 'Sembunyikan kata sandi' : 'Tampilkan kata sandi'} onclick={() => (showPassword = !showPassword)}
						class="absolute inset-y-0 right-0 flex w-12 items-center justify-center text-muted-foreground hover:text-foreground">
						{#if showPassword}<EyeOff class="h-5 w-5" />{:else}<Eye class="h-5 w-5" />{/if}
					</button>
				</div>
			</div>
			<button type="submit" disabled={loading} class="flex h-12 w-full items-center justify-center gap-2 rounded-xl bg-primary text-base font-semibold text-primary-foreground transition-ui hover:bg-primary/90 disabled:opacity-70">
				{#if loading}<LoaderCircle class="h-5 w-5 animate-spin" /> Memeriksa...{:else}Masuk{/if}
			</button>
		</form>
		<p class="mt-5 text-sm text-muted-foreground">Lupa kata sandi? Hubungi admin sekolah.</p>
	</div>

	<div class="hidden animate-rise [animation-delay:90ms] lg:block" aria-hidden="true"><AnswerSheet rows={16} picks={[2, 0, 3, 1, 4, 1, 2, 0, 3]} /></div>
</div>
