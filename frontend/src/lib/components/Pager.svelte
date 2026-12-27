<script lang="ts">
	import { Button } from '#lib/components/shadcn/ui/button/index.js';
	let { total, page = $bindable(1), size = 25 }: { total: number; page?: number; size?: number } = $props();
	let pages = $derived(Math.max(1, Math.ceil(total / size)));
	// A filter or delete can leave us past the end.
	$effect(() => {
		if (page > pages) page = pages;
	});
</script>

{#if total > size}
	<nav class="flex items-center justify-between gap-3 border-t border-border px-4 py-3 text-sm" aria-label="Halaman">
		<Button variant="outline" size="sm" disabled={page <= 1} onclick={() => page--}>Sebelumnya</Button>
		<span class="text-center text-muted-foreground tabular-nums">Halaman {page} dari {pages} ({total} data)</span>
		<Button variant="outline" size="sm" disabled={page >= pages} onclick={() => page++}>Berikutnya</Button>
	</nav>
{/if}
