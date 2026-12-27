<script lang="ts">
	import { KeyRound } from 'lucide-svelte';
	import { toast } from 'svelte-sonner';
	import { authStore } from '#lib';
	import Modal from './Modal.svelte';
	import { Button } from './shadcn/ui/button/index.js';

	let open = $state(false);
	let current = $state('');
	let next = $state('');
	let repeat = $state('');
	let saving = $state(false);

	async function save(e: Event) {
		e.preventDefault();
		if (next !== repeat) return void toast.error('Kata sandi baru dan ulangannya tidak sama');
		saving = true;
		try {
			await authStore.changePassword(current, next);
			open = false;
			toast.success('Kata sandi diganti. Perangkat lain sudah dikeluarkan.');
		} catch (err: any) {
			toast.error(err.message);
		} finally {
			saving = false;
		}
	}
</script>

<button onclick={() => { current = next = repeat = ''; open = true; }} class="flex h-10 w-full items-center gap-3 rounded-xl px-2 text-sm font-semibold text-muted-foreground transition-ui hover:bg-muted hover:text-foreground"><KeyRound class="h-4 w-4" /> Ganti kata sandi</button>

<Modal bind:open title="Ganti kata sandi">
	<form id="password-form" onsubmit={save} class="space-y-4">
		<div>
			<label for="current-password" class="mb-1.5 block text-sm font-semibold">Kata sandi sekarang</label>
			<input id="current-password" type="password" autocomplete="current-password" required bind:value={current} class="field" />
		</div>
		<div>
			<label for="new-password" class="mb-1.5 block text-sm font-semibold">Kata sandi baru</label>
			<input id="new-password" type="password" autocomplete="new-password" required minlength="8" maxlength="72" bind:value={next} class="field" />
			<p class="mt-1.5 text-xs text-muted-foreground">Minimal 8 karakter.</p>
		</div>
		<div>
			<label for="repeat-password" class="mb-1.5 block text-sm font-semibold">Ulangi kata sandi baru</label>
			<input id="repeat-password" type="password" autocomplete="new-password" required bind:value={repeat} class="field" />
		</div>
	</form>
	{#snippet footer()}
		<Button variant="outline" onclick={() => (open = false)}>Batal</Button>
		<Button type="submit" form="password-form" disabled={saving}>Ganti kata sandi</Button>
	{/snippet}
</Modal>
