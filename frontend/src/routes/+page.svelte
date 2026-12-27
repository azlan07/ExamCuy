<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { authStore } from '#lib';
	import AnswerSheet from '#lib/components/AnswerSheet.svelte';
	import { ArrowRight } from 'lucide-svelte';

	onMount(() => {
		if (authStore.isAuthenticated && authStore.user) goto(authStore.user.role === 'student' ? '/student/dashboard' : '/teacher/dashboard');
	});

	const points = [
		{ title: 'Layar terkunci selama ujian', text: 'Siswa yang keluar dari layar ujian langsung tercatat dan pengawas diberi tahu. Pelanggaran ketiga menutup ujian otomatis.' },
		{ title: 'Jawaban tidak hilang', text: 'Setiap jawaban tersimpan di komputer siswa dan di server. Jaringan putus atau komputer mati, siswa melanjutkan dari jawaban terakhir.' },
		{ title: 'Bentuk soal AKM', text: 'Pilihan ganda, pilihan ganda kompleks, benar atau salah, menjodohkan, isian, dan esai. Soal bisa memuat gambar, audio, dan rumus, atau ditempel langsung dari Word.' },
		{ title: 'Nilai keluar otomatis', text: 'Guru cukup mengoreksi esai. Setelah itu tersedia rekap per kelas, analisis butir soal, dan ekspor ke Excel.' },
		{ title: 'Administrasi siap cetak', text: 'Kartu login, daftar hadir, berita acara, dan daftar nilai tercetak dengan kop sekolah.' },
		{ title: 'Jalan di komputer lama', text: 'Cukup browser. Windows 8 sampai 11, tanpa memasang aplikasi di komputer siswa dan tanpa internet.' }
	];
</script>

<svelte:head>
	<title>cuyexam: ujian berbasis komputer untuk sekolah</title>
	<meta name="description" content="Ujian berbasis komputer yang berjalan di jaringan sekolah, lengkap dengan pengawasan langsung dan penilaian otomatis." />
</svelte:head>

<div class="mx-auto w-full max-w-6xl px-5 sm:px-8">
	<section class="grid items-center gap-10 py-10 lg:grid-cols-[1.05fr_1fr] lg:gap-16 lg:py-20">
		<div class="animate-rise">
			<h1 class="text-4xl leading-[1.12] font-bold sm:text-5xl">Ujian di komputer, setenang mengisi lembar jawaban.</h1>
			<p class="mt-5 max-w-lg text-base leading-relaxed text-muted-foreground sm:text-lg">cuyexam berjalan di jaringan sekolah sendiri. Guru menyusun soal, siswa mengerjakan di browser, pengawas memantau dari satu layar.</p>
			<a href="/login" class="mt-8 inline-flex h-12 items-center gap-2 rounded-xl bg-primary px-6 text-base font-semibold text-primary-foreground transition-ui hover:bg-primary/90">Masuk untuk ujian <ArrowRight class="h-5 w-5" /></a>
		</div>
		<div class="animate-rise [animation-delay:90ms]"><AnswerSheet /></div>
	</section>

	<section class="grid gap-x-12 gap-y-8 border-t border-border py-12 sm:grid-cols-2 lg:py-16">
		{#each points as point}
			<div class="max-w-md">
				<h2 class="text-lg font-semibold">{point.title}</h2>
				<p class="mt-1.5 text-sm leading-relaxed text-muted-foreground">{point.text}</p>
			</div>
		{/each}
	</section>
</div>
