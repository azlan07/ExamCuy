<script lang="ts" module>
	// KaTeX is large and most exams have no formulas, so it is only loaded when one appears.
	let katex: Promise<any> | undefined;
	const loadKatex = () => (katex ??= Promise.all([import('katex'), import('katex/dist/katex.min.css')]).then(([module]) => module.default));
</script>

<script lang="ts">
	import { hasMath, renderMath } from '#lib/math.js';
	import { plainText } from '#lib/richtext.js';

	// `html` must be sanitized by the server; this only adds formulas.
	// `compact` is for lists: text and formulas only, so it can be cut off after a line or two.
	let { html, as = 'div', compact = false, class: className = '' }: { html: string | null | undefined; as?: 'div' | 'span'; compact?: boolean; class?: string } = $props();
</script>

<svelte:element this={as} class="html-content {compact ? 'compact' : ''} {className}">
	{#if compact && html && !plainText(html)}{html.includes('<audio') ? 'Soal audio' : 'Soal bergambar'}
	{:else if hasMath(html)}
		{#await loadKatex()}{@html html}{:then katex}{@html renderMath(html!, katex)}{:catch}{@html html}{/await}
	{:else}{@html html ?? ''}{/if}
</svelte:element>
