<script lang="ts">
	import { onMount } from 'svelte';
	import { authStore } from '#lib';
	import { Lock, Mail, AlertTriangle, LoaderCircle, ArrowRight, Eye, EyeOff } from 'lucide-svelte';

	let email = $state('');
	let password = $state('');
	let loading = $state(false);
	let errorMessage = $state('');
	let showPassword = $state(false);

	// Run environment checks on mount
	onMount(() => {
	});

	async function handleLogin(e: Event) {
		e.preventDefault();
		if (!email || !password) {
			errorMessage = 'Email dan password harus diisi!';
			return;
		}

		loading = true;
		errorMessage = '';

		try {
			await authStore.login(email, password);
		} catch (err: any) {
			errorMessage = err.message || 'Login gagal. Coba cek kembali kredensial Anda.';
		} finally {
			loading = false;
		}
	}
</script>

<svelte:head>
	<title>Login - Examify CBT Platform</title>
</svelte:head>

<div class="relative min-h-screen flex items-center justify-center bg-background text-foreground px-4 py-12 sm:px-6 lg:px-8 overflow-hidden transition-colors duration-300">
	
	<!-- Background Glowing Blobs -->
	<div class="absolute top-[-10%] right-[-10%] w-[300px] md:w-[600px] h-[300px] md:h-[600px] bg-primary/5 dark:bg-primary/10 rounded-full blur-[120px] -z-10 animate-pulse"></div>
	<div class="absolute bottom-[-10%] left-[-10%] w-[250px] md:w-[500px] h-[250px] md:h-[500px] bg-indigo-500/5 dark:bg-indigo-500/10 rounded-full blur-[100px] -z-10"></div>

	<div class="w-full max-w-md relative z-10">
		<div class="bg-card border border-border rounded-2xl p-6 sm:p-8 shadow-xl space-y-8">

			<div class="text-center lg:text-left space-y-2">
				<h1 class="text-3xl font-extrabold tracking-tight bg-gradient-to-r from-foreground to-primary bg-clip-text text-transparent">
					Masuk Ke Ujian
				</h1>
				<p class="text-muted-foreground text-sm">
					Masukkan akun terdaftar Anda untuk mulai mengakses sesi ujian.
				</p>
			</div>

			<!-- Error Alert -->
			{#if errorMessage}
				<div class="flex items-start space-x-3 bg-destructive/10 border border-destructive/20 p-4 rounded-xl text-destructive text-xs animate-shake">
					<AlertTriangle class="h-5 w-5 text-destructive shrink-0 mt-0.5" />
					<p class="leading-relaxed">{errorMessage}</p>
				</div>
			{/if}

			<form onsubmit={handleLogin} class="space-y-5">
				<!-- Email Input -->
				<div class="space-y-2">
					<label for="email" class="block text-xs font-bold text-muted-foreground uppercase tracking-wide">Alamat Email</label>
					<div class="relative">
						<div class="absolute inset-y-0 left-0 pl-3.5 flex items-center pointer-events-none text-muted-foreground">
							<Mail class="h-4 w-4" />
						</div>
						<input 
							type="email" 
							id="email" 
							name="email"
							bind:value={email}
							required
							placeholder="nama@sekolah.sch.id"
							class="block w-full pl-10 pr-4 py-3 bg-muted/20 border border-border rounded-xl text-foreground text-sm placeholder-muted-foreground/60 focus:outline-none focus:border-primary focus:ring-1 focus:ring-primary/30 transition-all duration-300"
						/>
					</div>
				</div>

				<!-- Password Input -->
				<div class="space-y-2">
					<label for="password" class="block text-xs font-bold text-muted-foreground uppercase tracking-wide">Kata Sandi</label>
					<div class="relative">
						<div class="absolute inset-y-0 left-0 pl-3.5 flex items-center pointer-events-none text-muted-foreground">
							<Lock class="h-4 w-4" />
						</div>
						<input 
							type={showPassword ? 'text' : 'password'} 
							id="password" 
							name="password"
							bind:value={password}
							required
							placeholder="••••••••••••"
							class="block w-full pl-10 pr-10 py-3 bg-muted/20 border border-border rounded-xl text-foreground text-sm placeholder-muted-foreground/60 focus:outline-none focus:border-primary focus:ring-1 focus:ring-primary/30 transition-all duration-300"
						/>
						<button 
							type="button"
							aria-label={showPassword ? 'Sembunyikan kata sandi' : 'Tampilkan kata sandi'}
							onclick={() => showPassword = !showPassword}
							class="absolute inset-y-0 right-0 pr-3 flex items-center text-muted-foreground hover:text-foreground transition-colors">
							{#if showPassword}
								<EyeOff class="h-4 w-4" />
							{:else}
								<Eye class="h-4 w-4" />
							{/if}
						</button>
					</div>
				</div>

				<p class="text-xs text-muted-foreground">Lupa kata sandi? Hubungi admin sekolah.</p>

				<!-- Login Button -->
				<button 
					type="submit" 
					disabled={loading}
					class="w-full py-3.5 px-4 bg-primary hover:bg-primary/95 disabled:bg-primary/80 text-primary-foreground font-semibold rounded-xl shadow-lg shadow-primary/20 transition-all duration-300 flex items-center justify-center space-x-2 cursor-pointer">
					{#if loading}
						<LoaderCircle class="h-5 w-5 animate-spin" />
						<span>Memproses...</span>
					{:else}
						<span>Masuk Sekarang</span>
						<ArrowRight class="h-4 w-4" />
					{/if}
				</button>
			</form>

		</div>

	</div>

</div>
