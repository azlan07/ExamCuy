<script lang="ts">
	import type { Snippet } from 'svelte';
	import { Dialog } from 'bits-ui';
	import { X } from 'lucide-svelte';

	// `wide` is for long editors: Escape does not close them, so typed work is not lost.
	let { open = $bindable(false), title, description = '', wide = false, children, footer }: {
		open?: boolean;
		title: string;
		description?: string;
		wide?: boolean;
		children: Snippet;
		footer?: Snippet;
	} = $props();
</script>

<Dialog.Root bind:open>
	<Dialog.Portal>
		<Dialog.Overlay class="fixed inset-0 z-50 animate-fade-in bg-black/50" />
		<Dialog.Content
			interactOutsideBehavior="ignore"
			escapeKeydownBehavior={wide ? 'ignore' : 'close'}
			class="fixed inset-0 z-50 m-auto flex h-fit max-h-[92vh] w-[calc(100%-2rem)] animate-scale-in flex-col overflow-hidden rounded-3xl border border-border bg-card shadow-2xl outline-none {wide ? 'max-w-4xl' : 'max-w-lg'}"
		>
			<header class="flex items-start justify-between gap-4 border-b border-border py-4 pr-4 pl-6">
				<div class="min-w-0 py-1">
					<Dialog.Title class="text-lg font-semibold">{title}</Dialog.Title>
					{#if description}<Dialog.Description class="mt-0.5 text-sm text-muted-foreground">{description}</Dialog.Description>{/if}
				</div>
				<Dialog.Close aria-label="Tutup" class="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg text-muted-foreground transition-ui hover:bg-muted hover:text-foreground">
					<X class="h-5 w-5" />
				</Dialog.Close>
			</header>
			<div class="min-h-0 flex-1 overflow-y-auto p-6">{@render children()}</div>
			{#if footer}<footer class="flex flex-wrap items-center justify-end gap-2 border-t border-border px-6 py-4">{@render footer()}</footer>{/if}
		</Dialog.Content>
	</Dialog.Portal>
</Dialog.Root>
