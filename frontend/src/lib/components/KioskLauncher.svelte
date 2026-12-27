<script lang="ts">
	import { MonitorDown } from 'lucide-svelte';
	import { Button } from '#lib/components/shadcn/ui/button/index.ts';
	import { kioskScript } from '#lib/kiosk.js';

	function download() {
		const url = URL.createObjectURL(new Blob([kioskScript(location.origin)], { type: 'application/octet-stream' }));
		const link = Object.assign(document.createElement('a'), { href: url, download: 'cuyexam-kiosk.bat' });
		link.click();
		setTimeout(() => URL.revokeObjectURL(url), 1000);
	}
</script>

<section class="flex flex-col gap-4 rounded-3xl border border-border bg-card p-6 shadow-sm sm:flex-row sm:items-center sm:justify-between">
	<div class="max-w-2xl">
		<h2 class="font-semibold">Penguncian penuh untuk komputer lab Windows</h2>
		<p class="mt-1 text-sm leading-relaxed text-muted-foreground">
			Salin file ini ke komputer siswa dan buka ujian dari situ. Browser terbuka tanpa tab dan alamat, dan tombol sistem seperti Alt+Tab ikut dikunci bila browser mendukung. Untuk Windows 8 sampai 11 dengan Chrome atau Edge. Keluar dengan Alt+F4.
		</p>
	</div>
	<Button variant="outline" class="shrink-0" onclick={download}><MonitorDown /> Unduh peluncur</Button>
</section>
