<script lang="ts">
	import { tick } from 'svelte';
	import { Button } from '#lib/components/shadcn/ui/button/index.js';
	import RichText from '#lib/components/RichText.svelte';

	// Teachers pick a shape and fill in the numbers; nobody has to know LaTeX by heart.
	let { onInsert, onClose }: { onInsert: (tex: string) => void; onClose: () => void } = $props();

	let tex = $state('');
	let ownLine = $state(false);
	let input = $state<HTMLTextAreaElement>();
	let wrapped = $derived(ownLine ? `\\[${tex.trim()}\\]` : `\\(${tex.trim()}\\)`);

	const shapes: [label: string, tex: string][] = [
		['Pecahan', '\\frac{a}{b}'],
		['Pangkat', 'x^{2}'],
		['Indeks', 'x_{1}'],
		['Akar', '\\sqrt{x}'],
		['Akar ke-n', '\\sqrt[3]{x}'],
		['Kali', '\\times '],
		['Bagi', '\\div '],
		['Kurang sama', '\\le '],
		['Lebih sama', '\\ge '],
		['Tidak sama', '\\ne '],
		['Plus minus', '\\pm '],
		['Derajat', '90^{\\circ}'],
		['Pi', '\\pi '],
		['Sudut', '\\angle ABC'],
		['Trigonometri', '\\sin \\theta'],
		['Logaritma', '\\log_{2} 8'],
		['Limit', '\\lim_{x \\to 0} f(x)'],
		['Jumlah', '\\sum_{i=1}^{n} i'],
		['Integral', '\\int_{0}^{1} x \\, dx'],
		['Vektor', '\\vec{a}'],
		['Matriks', '\\begin{pmatrix} 1 & 2 \\\\ 3 & 4 \\end{pmatrix}'],
		['Sistem persamaan', '\\begin{cases} x + y = 5 \\\\ x - y = 1 \\end{cases}'],
		['Reaksi kimia', '2H_{2} + O_{2} \\rightarrow 2H_{2}O']
	];

	async function add(shape: string) {
		const at = input?.selectionStart ?? tex.length;
		const end = input?.selectionEnd ?? at;
		tex = tex.slice(0, at) + shape + tex.slice(end);
		await tick();
		input?.focus();
		input?.setSelectionRange(at + shape.length, at + shape.length);
	}
</script>

<div class="space-y-3 border-b border-border bg-muted/50 p-4">
	<div class="flex flex-wrap gap-1.5" role="group" aria-label="Bentuk rumus">
		{#each shapes as [label, shape]}
			<button type="button" title={label} aria-label={label} onclick={() => add(shape)}
				class="flex h-11 min-w-11 items-center justify-center rounded-lg border border-border bg-card px-2.5 text-sm transition-ui hover:border-primary">
				<RichText as="span" html={`\\(${shape.replace(/&/g, '&amp;')}\\)`} class="pointer-events-none [&_.katex]:text-[0.95em]" />
			</button>
		{/each}
	</div>
	<div class="grid gap-3 md:grid-cols-2">
		<div>
			<label for="formula-tex" class="mb-1.5 block text-xs font-semibold">Rumus (LaTeX)</label>
			<textarea id="formula-tex" bind:this={input} bind:value={tex} rows="3" spellcheck="false" placeholder="\frac&#123;1&#125;&#123;2&#125; + \sqrt&#123;9&#125;" class="field font-mono"></textarea>
		</div>
		<div>
			<p class="mb-1.5 text-xs font-semibold">Hasil</p>
			<div class="flex min-h-[4.75rem] items-center overflow-x-auto rounded-lg border border-border bg-card px-4 py-2">
				{#if tex.trim()}<RichText html={wrapped.replace(/&/g, '&amp;').replace(/</g, '&lt;')} />{:else}<span class="text-sm text-muted-foreground">Pilih bentuk di atas atau ketik rumus.</span>{/if}
			</div>
		</div>
	</div>
	<div class="flex flex-wrap items-center justify-between gap-3">
		<label class="flex cursor-pointer items-center gap-2 text-sm"><input type="checkbox" bind:checked={ownLine} class="h-5 w-5 accent-primary" /> Besar, di baris sendiri</label>
		<div class="flex gap-2">
			<Button variant="ghost" onclick={onClose}>Batal</Button>
			<Button disabled={!tex.trim()} onclick={() => onInsert(wrapped)}>Sisipkan rumus</Button>
		</div>
	</div>
</div>
