<script lang="ts">
	// A printed answer sheet that can be filled in; decoration for the public pages.
	let { rows = 10, picks = [1, 3, 0, 2, 2, 4, 1, 0] }: { rows?: number; picks?: number[] } = $props();
	let chosen = $state<number[]>([]);
	$effect(() => {
		// The answers fill in one after another, as if a student were working.
		const still = matchMedia('(prefers-reduced-motion: reduce)').matches;
		chosen = Array.from({ length: rows }, (_, i) => (still ? (picks[i] ?? -1) : -1));
		if (still) return;
		const timers = picks.slice(0, rows).map((pick, i) => setTimeout(() => (chosen[i] = pick), 500 + i * 160));
		return () => timers.forEach(clearTimeout);
	});
	let filled = $derived(chosen.filter((c) => c >= 0).length);
</script>

<div class="rounded-3xl border border-border bg-card p-5 shadow-lg sm:p-6">
	<div class="mb-4 flex items-baseline justify-between border-b border-dashed border-input pb-3">
		<p class="text-sm font-semibold">Lembar jawaban</p>
		<p class="text-xs tabular-nums text-muted-foreground">{filled} dari {rows} terisi</p>
	</div>
	<div class="grid grid-cols-1 gap-x-8 gap-y-2.5 min-[420px]:grid-cols-2">
		{#each chosen as pick, row}
			<div class="flex items-center gap-2">
				<span class="w-6 text-right text-xs font-semibold tabular-nums text-muted-foreground">{row + 1}</span>
				{#each ['A', 'B', 'C', 'D', 'E'] as letter, i}
					<button type="button" tabindex="-1" aria-label="Contoh soal {row + 1} pilihan {letter}" data-filled={pick === i} onclick={() => (chosen[row] = pick === i ? -1 : i)} class="bubble h-7 w-7 text-[0.7rem] text-muted-foreground hover:border-primary">{letter}</button>
				{/each}
			</div>
		{/each}
	</div>
</div>
