<script lang="ts">
	import { Download, Printer } from 'lucide-svelte';
	import { exportToExcel } from '#lib';
	import { school } from '#lib/stores/school.svelte.ts';
	import PageHeader from './PageHeader.svelte';
	import { Button } from './shadcn/ui/button/index.js';

	// The passwords exist only in this page's memory: the server keeps hashes.
	let { cards, onBack }: { cards: { id: string; name: string; email: string; class_name: string; password: string }[]; onBack: () => void } = $props();

	const download = () =>
		exportToExcel(cards, [{ header: 'Kelas', key: 'class_name', width: 12 }, { header: 'Nama', key: 'name', width: 32 }, { header: 'NIS atau email', key: 'email', width: 32 }, { header: 'Kata sandi', key: 'password', width: 16 }], 'kartu_login.xlsx');
</script>

<div class="space-y-6">
	<div class="print:hidden">
		<PageHeader title="Kartu login" description="{cards.length} siswa. Cetak atau unduh sekarang: setelah halaman ini ditutup, kata sandinya tidak bisa dilihat lagi." {onBack}>
			{#snippet actions()}
				<Button variant="outline" onclick={download}><Download /> Unduh Excel</Button>
				<Button onclick={() => print()}><Printer /> Cetak</Button>
			{/snippet}
		</PageHeader>
	</div>

	<ul class="grid gap-3 sm:grid-cols-2 xl:grid-cols-3 print:grid-cols-2 print:gap-0">
		{#each cards as card (card.id)}
			<li class="flex break-inside-avoid flex-col justify-between gap-3 rounded-2xl border border-dashed border-input bg-card p-4 print:rounded-none">
				<div class="flex items-center gap-3 border-b border-border pb-2.5">
					{#if school.logo_url}<img src={school.logo_url} alt="" class="h-9 w-9 shrink-0 object-contain" />{/if}
					<div class="min-w-0"><p class="text-xs font-semibold">Kartu login ujian</p><p class="truncate text-xs text-muted-foreground">{school.name || 'cuyexam'}</p></div>
				</div>
				<div><p class="leading-snug font-semibold">{card.name}</p><p class="text-xs text-muted-foreground">{card.class_name || 'Tanpa kelas'}</p></div>
				<dl class="grid grid-cols-[5.5rem_minmax(0,1fr)] gap-y-1 text-sm">
					<dt class="text-muted-foreground">{card.email.includes('@') ? 'Email' : 'NIS'}</dt><dd class="font-mono font-semibold break-all">{card.email}</dd>
					<dt class="text-muted-foreground">Kata sandi</dt><dd class="font-mono text-base font-bold tracking-wider">{card.password}</dd>
					<dt class="text-muted-foreground">Alamat</dt><dd class="font-mono text-xs leading-5 break-all">{location.origin}</dd>
				</dl>
			</li>
		{/each}
	</ul>
</div>
