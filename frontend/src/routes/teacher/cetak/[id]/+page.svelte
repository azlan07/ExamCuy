<script lang="ts">
	import { Printer } from 'lucide-svelte';
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { authStore } from '#lib';
	import Letterhead from '#lib/components/Letterhead.svelte';
	import PageHeader from '#lib/components/PageHeader.svelte';
	import { Button } from '#lib/components/shadcn/ui/button/index.js';
	import { Skeleton } from '#lib/components/shadcn/ui/skeleton/index.ts';
	import { getApiUrl } from '#lib/config.js';
	import { school } from '#lib/stores/school.svelte.ts';
	import { apiError, toLocalInput } from '#lib/utils.ts';

	const kinds = { hadir: 'Daftar hadir', berita: 'Berita acara', nilai: 'Daftar nilai' };
	type Kind = keyof typeof kinds;

	let kind = $state<Kind>('hadir');
	let exam = $state<any>(null);
	let submissions = $state<any[]>([]);
	let error = $state('');
	let className = $state('');
	let room = $state('');
	let proctor = $state(authStore.user?.name ?? '');
	let when = $state('');

	let classes = $derived([...new Set(submissions.map((s) => s.class_name).filter(Boolean))]);
	let rows = $derived(className ? submissions.filter((s) => s.class_name === className) : submissions);
	let present = $derived(rows.filter((s) => s.status !== 'registered'));
	let absent = $derived(rows.filter((s) => s.status === 'registered'));
	let cheated = $derived(rows.filter((s) => s.cheated));

	let start = $derived(when ? new Date(when) : new Date());
	let end = $derived(new Date(start.getTime() + (exam?.duration ?? 0) * 60000));
	const day = (d: Date) => d.toLocaleDateString('id-ID', { weekday: 'long', day: 'numeric', month: 'long', year: 'numeric' });
	const clock = (d: Date) => d.toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit' });

	onMount(async () => {
		try {
			const [examRes, listRes] = await Promise.all(['', '/submissions'].map((path) => authStore.authFetch(getApiUrl(`/api/v1/exams/${page.params.id}${path}`))));
			if (!examRes.ok) throw await apiError(examRes, 'Ujian gagal dimuat');
			if (!listRes.ok) throw await apiError(listRes, 'Peserta gagal dimuat');
			exam = await examRes.json();
			submissions = await listRes.json();
			// The scheduled time, else when the first student really started.
			const first = exam.start_time || submissions.map((s) => s.started_at).filter(Boolean).sort()[0];
			when = toLocalInput(first || new Date().toISOString());
		} catch (err: any) {
			error = err.message;
		}
	});
</script>

<svelte:head>
	<title>{kinds[kind]} {exam?.title ?? ''} | cuyexam</title>
</svelte:head>

{#snippet signature(role: string, name: string, nip = '')}
	<div class="w-56">
		<p>{role}</p>
		<p class="mt-14 border-b border-foreground font-semibold">{name || '\u00a0'}</p>
		<p>{nip ? `NIP ${nip}` : 'NIP'}</p>
	</div>
{/snippet}

<div class="space-y-6 print:hidden">
	<PageHeader title="Cetak" description={exam?.title ?? ''} onBack={() => history.back()}>
		{#snippet actions()}<Button disabled={!exam} onclick={() => print()}><Printer /> Cetak</Button>{/snippet}
	</PageHeader>

	<div class="flex gap-1 overflow-x-auto border-b border-border" role="tablist" aria-label="Jenis dokumen">
		{#each Object.entries(kinds) as [id, label]}
			<button type="button" role="tab" aria-selected={kind === id} onclick={() => (kind = id as Kind)}
				class="border-b-2 px-4 py-3 text-sm font-semibold whitespace-nowrap transition-ui {kind === id ? 'border-primary text-foreground' : 'border-transparent text-muted-foreground hover:text-foreground'}">{label}</button>
		{/each}
	</div>

	<div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
		<div>
			<label for="print-class" class="mb-1.5 block text-sm font-semibold">Kelas</label>
			<select id="print-class" bind:value={className} class="field"><option value="">Semua kelas</option>{#each classes as name}<option value={name}>{name}</option>{/each}</select>
		</div>
		<div>
			<label for="print-room" class="mb-1.5 block text-sm font-semibold">Ruang</label>
			<input id="print-room" type="text" bind:value={room} placeholder="Lab komputer 1" class="field" />
		</div>
		<div>
			<label for="print-when" class="mb-1.5 block text-sm font-semibold">Waktu mulai</label>
			<input id="print-when" type="datetime-local" bind:value={when} class="field" />
		</div>
		<div>
			<label for="print-proctor" class="mb-1.5 block text-sm font-semibold">Pengawas</label>
			<input id="print-proctor" type="text" bind:value={proctor} class="field" />
		</div>
	</div>
	{#if !school.name}
		<p class="rounded-xl bg-amber-500/12 px-4 py-3 text-sm text-amber-600">Nama dan logo sekolah belum diisi. Admin bisa mengisinya di menu Sekolah.</p>
	{/if}
</div>

{#if error}
	<p class="py-16 text-center text-sm text-destructive">{error}</p>
{:else if !exam}
	<Skeleton class="mt-6 h-96 w-full rounded-3xl" />
{:else}
	<!-- Paper stays white in dark mode too. -->
	<article class="mx-auto mt-6 max-w-[210mm] rounded-3xl border border-border bg-white p-6 text-sm text-black shadow-sm [--border:#888] [--foreground:#000] sm:p-10 print:m-0 print:max-w-none print:rounded-none print:border-0 print:p-0 print:shadow-none">
		<Letterhead />
		<h1 class="mt-6 text-center text-lg font-bold uppercase">{kind === 'berita' ? 'Berita acara pelaksanaan ujian' : kind === 'hadir' ? 'Daftar hadir peserta ujian' : 'Daftar nilai ujian'}</h1>

		{#if kind === 'berita'}
			<p class="mt-6 leading-relaxed">Pada hari ini, {day(start)}, telah dilaksanakan ujian berbasis komputer dengan rincian sebagai berikut.</p>
			<table class="mt-4 w-full">
				<tbody>
					{#each [['Ujian', exam.title], ['Kelas', className || classes.join(', ') || '-'], ['Ruang', room || '-'], ['Waktu', `${clock(start)} sampai ${clock(end)} (${exam.duration} menit)`], ['Peserta terdaftar', `${rows.length} siswa`], ['Hadir', `${present.length} siswa`], ['Tidak hadir', `${absent.length} siswa`]] as [label, value]}
						<tr class="align-top"><td class="w-44 py-1">{label}</td><td class="w-4 py-1">:</td><td class="py-1 font-semibold">{value}</td></tr>
					{/each}
				</tbody>
			</table>
			{#if absent.length}
				<h2 class="mt-6 font-bold">Peserta tidak hadir</h2>
				<ol class="mt-1 list-decimal columns-2 pl-5 leading-relaxed">{#each absent as s}<li>{s.student_name}{s.class_name ? ` (${s.class_name})` : ''}</li>{/each}</ol>
			{/if}
			<h2 class="mt-6 font-bold">Catatan selama ujian</h2>
			{#if cheated.length}
				<p class="mt-1">Ujian ditutup oleh sistem karena keluar dari layar ujian berulang kali:</p>
				<ol class="mt-1 list-decimal pl-5 leading-relaxed">{#each cheated as s}<li>{s.student_name}{s.class_name ? ` (${s.class_name})` : ''}, {s.cheat_count} pelanggaran</li>{/each}</ol>
			{/if}
			<div class="mt-2 space-y-7 pt-6" aria-hidden="true">{#each Array(3) as _}<div class="border-b border-dotted border-foreground"></div>{/each}</div>
			<p class="mt-8 leading-relaxed">Demikian berita acara ini dibuat dengan sesungguhnya untuk dipergunakan sebagaimana mestinya.</p>
		{:else}
			<dl class="mt-5 grid grid-cols-[5rem_minmax(0,1fr)] gap-y-1 sm:grid-cols-[5rem_minmax(0,1fr)_5rem_minmax(0,1fr)] print:grid-cols-[5rem_minmax(0,1fr)_5rem_minmax(0,1fr)]">
				{#each [['Ujian', exam.title], ['Hari', day(start)], ['Kelas', className || classes.join(', ') || '-'], ['Waktu', `${clock(start)} sampai ${clock(end)}`], ['Ruang', room || '-'], kind === 'nilai' ? ['KKM', `${exam.passing_score}%`] : ['Peserta', `${rows.length} siswa`]] as [label, value]}<dt>{label}</dt><dd class="pr-4 font-semibold">{value}</dd>{/each}
			</dl>
			<table class="mt-5 w-full border-collapse [&_td]:border [&_td]:border-border [&_td]:px-2 {kind === 'nilai' ? '[&_td]:py-1' : '[&_td]:py-1.5'} [&_th]:border [&_th]:border-border [&_th]:px-2 [&_th]:py-2 [&_th]:font-bold">
				<thead><tr><th class="w-10">No</th><th class="text-left">NIS</th><th class="text-left">Nama</th><th>Kelas</th>{#if kind === 'hadir'}<th colspan="2" class="w-56">Tanda tangan</th>{:else}<th class="w-24">Nilai</th><th class="w-32">Keterangan</th>{/if}</tr></thead>
				<tbody>
					{#each rows as s, i (s.user_id)}
						<!-- The last rows stay with the signatures, so no page holds signatures alone. -->
						<tr class="break-inside-avoid nth-last-[-n+3]:break-after-avoid">
							<td class="text-center tabular-nums">{i + 1}</td><td class="break-all">{s.student_email}</td><td>{s.student_name}</td><td class="text-center">{s.class_name || '-'}</td>
							{#if kind === 'hadir'}
								<!-- Signatures alternate left and right so they do not run into each other. -->
								<td class="h-9 w-28 align-top text-xs">{i % 2 ? '' : i + 1}</td><td class="h-9 w-28 align-top text-xs">{i % 2 ? i + 1 : ''}</td>
							{:else}
								<td class="text-center font-semibold tabular-nums">{s.ungraded_essays ? '-' : (s.total_score ?? '-')}</td>
								<td class="text-center">{s.status === 'registered' ? 'Tidak hadir' : s.ungraded_essays ? 'Esai belum dinilai' : s.is_passed == null ? '-' : s.is_passed ? 'Tuntas' : 'Belum tuntas'}</td>
							{/if}
						</tr>
					{/each}
				</tbody>
			</table>
		{/if}

		<div class="mt-10 break-inside-avoid break-before-avoid">
			<p class="text-right">{school.city ? `${school.city}, ` : ''}{start.toLocaleDateString('id-ID', { day: 'numeric', month: 'long', year: 'numeric' })}</p>
			<div class="mt-2 flex justify-between gap-6">
				{@render signature('Kepala sekolah', school.headmaster, school.headmaster_nip)}
				{@render signature(kind === 'nilai' ? 'Guru' : 'Pengawas', proctor)}
			</div>
		</div>
	</article>
{/if}
