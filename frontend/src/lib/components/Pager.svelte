<script lang="ts">
	let { total, page = $bindable(1), size = 25 }: { total: number; page?: number; size?: number } = $props();
	let pages = $derived(Math.max(1, Math.ceil(total / size)));
	// A filter or delete can leave us past the end.
	$effect(() => {
		if (page > pages) page = pages;
	});
</script>

{#if total > size}
	<nav class="flex items-center justify-center gap-3 py-3 text-xs" aria-label="Halaman">
		<button type="button" class="px-3 py-1.5 rounded-lg border border-border font-bold cursor-pointer disabled:opacity-40" disabled={page <= 1} onclick={() => page--}>Sebelumnya</button>
		<span class="text-muted-foreground">Halaman {page} dari {pages} ({total} data)</span>
		<button type="button" class="px-3 py-1.5 rounded-lg border border-border font-bold cursor-pointer disabled:opacity-40" disabled={page >= pages} onclick={() => page++}>Berikutnya</button>
	</nav>
{/if}
