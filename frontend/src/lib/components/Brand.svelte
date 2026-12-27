<script lang="ts">
	// A filled answer bubble that a tick cuts open into a C. Same drawing in static/favicon.svg and docs/assets.
	let { class: className = '', size = 'md' }: { class?: string; size?: 'sm' | 'md' | 'lg' } = $props();
	const scale = { sm: ['h-6 w-6', 'text-base'], md: ['h-8 w-8', 'text-lg'], lg: ['h-10 w-10', 'text-2xl'] };
	const mask = $props.id();
</script>

<span class="brand inline-flex items-center gap-2.5 {className}">
	<svg viewBox="0 0 32 32" class="{scale[size][0]} shrink-0 text-primary" aria-hidden="true">
		<mask id={mask}>
			<rect width="32" height="32" fill="#fff" />
			<path class="brand-tick" d="M9.6 16.8l4.9 4.9L30 5" pathLength="1" fill="none" stroke="#000" stroke-width="4" stroke-linecap="round" stroke-linejoin="round" />
		</mask>
		<circle cx="16" cy="16" r="15" fill="currentColor" mask="url(#{mask})" />
	</svg>
	<span class="{scale[size][1]} font-semibold tracking-tight text-foreground">cuyexam</span>
</span>

<style>
	.brand svg {
		animation: ink 320ms cubic-bezier(0.23, 1, 0.32, 1) both;
	}
	.brand-tick {
		stroke-dasharray: 1;
		animation: draw 420ms cubic-bezier(0.23, 1, 0.32, 1) 180ms both;
	}
	/* A second name for the same movement, so hovering plays it again. */
	.brand:hover .brand-tick {
		animation: draw-again 420ms cubic-bezier(0.23, 1, 0.32, 1) both;
	}
	@keyframes ink {
		from { opacity: 0; transform: scale(0.8); }
	}
	/* 1.05: a round cap would still leave a dot at an offset of exactly 1. */
	@keyframes draw {
		from { stroke-dashoffset: 1.05; opacity: 0; }
		1% { opacity: 1; }
	}
	@keyframes draw-again {
		from { stroke-dashoffset: 1.05; opacity: 0; }
		1% { opacity: 1; }
	}
</style>
