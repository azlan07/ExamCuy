<script lang="ts">
	import { school } from '#lib/stores/school.svelte.ts';
	import type { School } from '#lib/types/index.js';

	let { data = school }: { data?: School } = $props();
</script>

<header class="flex items-center gap-5 border-b-[3px] border-double border-foreground pb-3 text-center">
	{#if data.logo_url}<img src={data.logo_url} alt="" class="h-20 w-20 shrink-0 object-contain" />{/if}
	<div class="min-w-0 flex-1 {data.logo_url ? 'pr-20' : ''}">
		<p class="text-xl leading-tight font-bold uppercase">{data.name || 'Nama sekolah'}</p>
		{#if data.address || data.city}<p class="mt-1 text-sm">{[data.address, data.city].filter(Boolean).join(', ')}</p>{/if}
	</div>
</header>
