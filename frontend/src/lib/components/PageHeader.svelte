<script lang="ts">
	import type { Snippet } from 'svelte';
	import { ArrowLeft } from 'lucide-svelte';

	let { title, description = '', onBack, actions }: { title: string; description?: string; onBack?: () => void; actions?: Snippet } = $props();
</script>

<header class="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
	<div class="min-w-0 space-y-1">
		{#if onBack}
			<button onclick={onBack} class="-ml-1 mb-1 inline-flex items-center gap-1.5 rounded-md px-1 py-0.5 text-xs font-semibold text-muted-foreground transition-ui hover:text-foreground">
				<ArrowLeft class="h-4 w-4" /> Kembali
			</button>
		{/if}
		<h1 class="text-2xl font-semibold text-foreground">{title}</h1>
		{#if description}<p class="max-w-2xl text-sm text-muted-foreground">{description}</p>{/if}
	</div>
	{#if actions}<div class="flex shrink-0 flex-wrap items-center gap-2">{@render actions()}</div>{/if}
</header>
