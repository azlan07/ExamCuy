<script lang="ts">
	import RichText from './RichText.svelte';
	import { parseStored } from '#lib/utils.ts';

	// One answered question: its text, the answer, and (when `reviewed`) the key.
	let { q, reviewed, owner }: { q: any; reviewed: boolean; owner: string } = $props();
	let multiple = $derived(q.type === 'multiple_response');
	let stored = $derived(parseStored(q.student_answer));
</script>

<RichText html={q.content} class="prose mt-4 max-w-[70ch] dark:prose-invert" />

<div class="mt-5">
	{#if q.type === 'multiple_choice' || multiple}
		<ul class="space-y-2">
			{#each q.options as option, n}
				{@const chosen = multiple ? Array.isArray(stored) && stored.includes(option.id) : q.student_answer === option.id}
				{@const key = reviewed && option.is_correct}
				<li class="flex items-center gap-3 rounded-2xl border px-4 py-2.5 {key ? 'border-emerald-600 bg-emerald-500/8' : chosen ? (reviewed ? 'border-destructive bg-red-500/8' : 'border-primary bg-primary/8') : 'border-border'}">
					<span class="bubble h-8 w-8 text-sm {multiple ? 'rounded-lg' : ''} {key && chosen ? 'border-emerald-600 bg-emerald-600 text-white' : ''}" data-filled={chosen && !key}>{String.fromCharCode(65 + n)}</span>
					<RichText as="span" html={option.text} class="min-w-0 flex-1" />
					{#if chosen || key}
						<span class="shrink-0 text-xs font-semibold {key ? 'text-emerald-600' : reviewed ? 'text-destructive' : 'text-primary'}">{chosen ? owner : 'Kunci jawaban'}</span>
					{/if}
				</li>
			{/each}
		</ul>
	{:else if q.type === 'true_false'}
		<div class="divide-y divide-border rounded-2xl border border-border text-sm">
			{#each q.options as option}
				{@const said = stored?.[option.id]}
				{@const right = said === option.is_correct}
				<div class="grid items-center gap-x-4 gap-y-1 px-4 py-3 sm:grid-cols-[minmax(0,1fr)_auto]">
					<RichText as="span" html={option.text} class="font-medium" />
					<span>
						<span class="font-semibold {!reviewed ? 'text-primary' : right ? 'text-emerald-600' : 'text-destructive'}">{said === undefined ? 'Tidak dijawab' : said ? 'Benar' : 'Salah'}</span>
						{#if reviewed && !right}<span class="ml-2 text-muted-foreground">Kunci: <span class="font-semibold text-emerald-600">{option.is_correct ? 'Benar' : 'Salah'}</span></span>{/if}
					</span>
				</div>
			{/each}
		</div>
	{:else if q.type === 'matching'}
		<div class="divide-y divide-border rounded-2xl border border-border text-sm">
			{#each q.match_pairs as pair}
				{@const answer = q.student_answer ? parseStored(q.student_answer)?.[pair.left_text] : undefined}
				<div class="grid gap-x-4 gap-y-1 px-4 py-3 sm:grid-cols-2">
					<RichText as="span" html={pair.left_text} class="font-medium" />
					<span>
						<span class="font-semibold {!reviewed ? 'text-primary' : answer === pair.right_text ? 'text-emerald-600' : 'text-destructive'}">{answer || 'Tidak dijawab'}</span>
						{#if reviewed && answer !== pair.right_text}<span class="block text-muted-foreground">Kunci: <span class="font-semibold text-emerald-600">{pair.right_text}</span></span>{/if}
					</span>
				</div>
			{/each}
		</div>
	{:else}
		<p class="text-xs font-semibold text-muted-foreground">{owner}</p>
		<p class="mt-1.5 max-w-2xl rounded-2xl bg-muted p-4 text-sm leading-relaxed whitespace-pre-wrap">{q.student_answer || 'Tidak dijawab'}</p>
	{/if}
</div>

{#if q.explanation}
	<div class="mt-5 max-w-2xl rounded-2xl bg-primary/6 p-4">
		<p class="text-xs font-semibold text-primary">Pembahasan</p>
		<RichText html={q.explanation} class="mt-1.5 text-sm" />
	</div>
{/if}
