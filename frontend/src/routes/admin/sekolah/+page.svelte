<script lang="ts">
	import { ImagePlus, X } from 'lucide-svelte';
	import { onMount } from 'svelte';
	import { toast } from 'svelte-sonner';
	import { authStore } from '#lib';
	import Letterhead from '#lib/components/Letterhead.svelte';
	import PageHeader from '#lib/components/PageHeader.svelte';
	import { Button, buttonVariants } from '#lib/components/shadcn/ui/button/index.js';
	import { getApiUrl } from '#lib/config.js';
	import { uploadMedia } from '#lib/media.ts';
	import { loadSchool, school } from '#lib/stores/school.svelte.ts';
	import { apiError } from '#lib/utils.ts';

	let form = $state({ ...school });
	let busy = $state(false);

	onMount(async () => {
		await loadSchool();
		form = { ...school };
	});

	const fields = [
		['name', 'Nama sekolah', 'SMP Negeri 1 Contoh', 'sm:col-span-2'],
		['address', 'Alamat', 'Jl. Pendidikan No. 1, Kec. Contoh', 'sm:col-span-2'],
		['city', 'Kota atau kabupaten', 'Bandung', 'sm:col-span-2'],
		['headmaster', 'Kepala sekolah', 'Dra. Siti Aminah, M.Pd.', ''],
		['headmaster_nip', 'NIP kepala sekolah', '19700101 199501 2 001', '']
	] as const;

	async function pickLogo(input: HTMLInputElement) {
		const file = input.files?.[0];
		input.value = '';
		if (!file) return;
		busy = true;
		try {
			form.logo_url = await uploadMedia(file);
		} catch (err: any) {
			toast.error(err.message);
		} finally {
			busy = false;
		}
	}

	async function save(e: Event) {
		e.preventDefault();
		busy = true;
		try {
			const res = await authStore.authFetch(getApiUrl('/api/v1/school'), { method: 'PUT', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(form) });
			if (!res.ok) throw await apiError(res, 'Identitas sekolah gagal disimpan');
			Object.assign(school, await res.json());
			form = { ...school };
			toast.success('Identitas sekolah disimpan');
		} catch (err: any) {
			toast.error(err.message);
		} finally {
			busy = false;
		}
	}
</script>

<svelte:head>
	<title>Sekolah | cuyexam</title>
</svelte:head>

<div class="space-y-6">
	<PageHeader title="Sekolah" description="Nama dan logo tampil di halaman masuk, kartu login, daftar hadir, dan berita acara." />

	<div class="grid items-start gap-6 xl:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
		<form onsubmit={save} class="rounded-3xl border border-border bg-card p-6 shadow-sm sm:p-8">
			<div class="grid gap-5 sm:grid-cols-2">
				{#each fields as [key, label, placeholder, span]}
					<div class={span}>
						<label for="school-{key}" class="mb-1.5 block text-sm font-semibold">{label}</label>
						<input id="school-{key}" type="text" maxlength="200" required={key === 'name'} bind:value={form[key]} {placeholder} class="field" />
					</div>
				{/each}
				<div class="sm:col-span-2">
					<p class="mb-1.5 text-sm font-semibold">Logo</p>
					<div class="flex flex-wrap items-center gap-3">
						{#if form.logo_url}<img src={form.logo_url} alt="Logo sekolah" class="h-16 w-16 rounded-xl border border-border bg-white object-contain p-1" />{/if}
						<label class={buttonVariants({ variant: 'outline' }) + (busy ? ' pointer-events-none opacity-50' : ' cursor-pointer')}>
							<ImagePlus /> {form.logo_url ? 'Ganti logo' : 'Pilih logo'}
							<input type="file" accept="image/png,image/jpeg,image/webp" class="sr-only" onchange={(e) => pickLogo(e.currentTarget)} />
						</label>
						{#if form.logo_url}<Button variant="ghost" onclick={() => (form.logo_url = '')}><X /> Hapus logo</Button>{/if}
					</div>
				</div>
			</div>
			<div class="mt-7 flex justify-end border-t border-border pt-5"><Button type="submit" disabled={busy}>Simpan</Button></div>
		</form>

		<section aria-labelledby="preview-title">
			<h2 id="preview-title" class="mb-2 text-sm font-semibold text-muted-foreground">Kop di hasil cetak</h2>
			<!-- Paper stays white in dark mode too. -->
			<div class="rounded-3xl border border-border bg-white p-8 text-black shadow-sm [--foreground:#000]"><Letterhead data={form} /></div>
		</section>
	</div>
</div>
