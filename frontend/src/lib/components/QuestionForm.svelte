<script lang="ts">
	import { ArrowRight, ImagePlus, LoaderCircle, Plus, X } from 'lucide-svelte';
	import { toast } from 'svelte-sonner';
	import { TiptapEditor, authStore, type QuestionType } from '#lib';
	import { getApiUrl } from '#lib/config.js';
	import { uploadMedia } from '#lib/media.ts';
	import { hasMath } from '#lib/math.js';
	import { answerKeyOptions } from '#lib/question-csv.js';
	import { joinImage, plainText, splitImage, toHtml } from '#lib/richtext.js';
	import { apiError, questionTypes } from '#lib/utils.ts';
	import Modal from './Modal.svelte';
	import RichText from './RichText.svelte';
	import { Button } from './shadcn/ui/button/index.js';

	let { categories, onsaved }: { categories: { id: string; name: string }[]; onsaved: () => unknown } = $props();

	const newId = () => Math.random().toString(36).slice(2);
	const blankOption = (label: string) => ({ id: newId(), label, text: '', image: '', isCorrect: false });
	const blankPair = () => ({ id: newId(), leftText: '', rightText: '' });

	let open = $state(false);
	let editor = $state(0); // a new number remounts the editors with fresh content
	let saving = $state(false);
	let uploadingId = $state('');
	let locked = $state(false);
	let id = $state('');
	let type = $state<QuestionType>('multiple_choice');
	let content = $state('');
	let points = $state(5);
	let explanation = $state('');
	let explanationOpen = $state(false); // not derived: the empty editor reports "<p></p>"
	let categoryId = $state<string | null>(null);
	let tags = $state('');
	let answerKey = $state('');
	let options = $state<ReturnType<typeof blankOption>[]>([]);
	let statements = $state<ReturnType<typeof blankOption>[]>([]);
	let pairs = $state<ReturnType<typeof blankPair>[]>([]);

	/** Opens the form. Without an id the question is saved as a new one, which is also how a copy is made. */
	export function show(q: any) {
		editor++;
		id = q.id ?? '';
		locked = !!q.id && !!q.is_locked;
		type = q.type ?? 'multiple_choice';
		content = q.content ?? '';
		points = q.points ?? 5;
		explanation = q.explanation ?? '';
		explanationOpen = !!explanation;
		categoryId = q.category_id ?? null;
		tags = (q.tags ?? []).join(', ');
		const saved = (q.options ?? []).map((o: any) => ({ ...o, ...splitImage(o.text) }));
		const choice = type === 'multiple_choice' || type === 'multiple_response';
		options = choice ? saved : [];
		while (options.length < 5) options.push(blankOption('ABCDE'[options.length]));
		statements = type === 'true_false' && saved.length ? saved : ['1', '2', '3'].map(blankOption);
		answerKey = type === 'short_answer' ? (q.options ?? []).map((o: any) => o.text).join(' | ') : '';
		pairs = type === 'matching' && q.pairs?.length ? q.pairs.map((p: any) => ({ id: p.id, leftText: splitImage(p.leftText).text, rightText: splitImage(p.rightText).text })) : [blankPair(), blankPair()];
		open = true;
	}

	function setType(next: QuestionType) {
		type = next;
		// A single-answer question keeps only its first key.
		if (next === 'multiple_choice') markOnly(options.find((o) => o.isCorrect)?.id ?? '');
	}

	const markOnly = (key: string) => options.forEach((o) => (o.isCorrect = o.id === key));

	async function addImage(option: { id: string; image: string }, input: HTMLInputElement) {
		const file = input.files?.[0];
		input.value = '';
		if (!file) return;
		uploadingId = option.id;
		try {
			option.image = await uploadMedia(file);
		} catch (err: any) {
			toast.error(err.message);
		} finally {
			uploadingId = '';
		}
	}

	const filled = (rows: typeof options) => rows.filter((o) => o.text.trim() || o.image).map((o) => ({ id: o.id, label: o.label, text: joinImage(o), isCorrect: o.isCorrect }));

	/** What still has to be filled in, in the user's words. The server checks the same rules. */
	function problem(payload: any): string {
		if (!plainText(content) && !/<(img|audio)\b/.test(content)) return 'Isi soal masih kosong';
		if (type === 'multiple_choice' || type === 'multiple_response') {
			if (payload.options.length < 2) return 'Isi minimal 2 pilihan jawaban';
			if (!payload.options.some((o: any) => o.isCorrect)) return 'Tandai pilihan yang benar';
		}
		if (type === 'true_false' && !payload.options.length) return 'Isi minimal 1 pernyataan';
		if (type === 'short_answer' && !payload.options.length) return 'Kunci jawaban masih kosong';
		if (type === 'matching' && payload.pairs.length < 2) return 'Isi minimal 2 pasangan lengkap';
		return '';
	}

	async function save(another = false) {
		if (locked || saving) return;
		const payload: any = {
			id,
			type,
			content,
			points,
			explanation: plainText(explanation) || /<img/.test(explanation) ? explanation : '',
			category_id: categoryId || undefined,
			tags: tags.split(',').map((t) => t.trim()).filter(Boolean)
		};
		if (type === 'multiple_choice' || type === 'multiple_response') payload.options = filled(options);
		else if (type === 'true_false') payload.options = filled(statements).map((o, i) => ({ ...o, label: String(i + 1) }));
		else if (type === 'short_answer') payload.options = answerKeyOptions(answerKey);
		else if (type === 'matching') payload.pairs = pairs.filter((p) => p.leftText.trim() && p.rightText.trim()).map((p) => ({ id: p.id, leftText: toHtml(p.leftText.trim()), rightText: toHtml(p.rightText.trim()) }));

		const missing = problem(payload);
		if (missing) return void toast.error(missing);

		saving = true;
		try {
			const res = await authStore.authFetch(getApiUrl(id ? `/api/v1/questions/${id}` : '/api/v1/questions'), {
				method: id ? 'PUT' : 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify(payload)
			});
			if (!res.ok) throw await apiError(res, 'Gagal menyimpan soal');
			toast.success(id ? 'Soal disimpan' : 'Soal ditambahkan');
			await onsaved();
			if (another) show({ type, points, category_id: categoryId, tags: payload.tags });
			else open = false;
		} catch (err: any) {
			// The form stays open so nothing typed is lost.
			toast.error(err.message);
		} finally {
			saving = false;
		}
	}
</script>

<Modal bind:open wide title={locked ? 'Detail soal' : id ? 'Ubah soal' : 'Tambah soal'}>
	<form onsubmit={(e) => { e.preventDefault(); save(); }} class="space-y-6">
		{#if locked}
			<p class="rounded-xl bg-amber-500/12 px-4 py-3 text-sm text-amber-600">Soal ini dipakai di ujian yang sudah terbit, jadi isinya tidak bisa diubah. Duplikat soal untuk membuat versi baru.</p>
		{/if}

		<div class="grid gap-4 sm:grid-cols-2">
			<div>
				<label for="formType" class="mb-1.5 block text-sm font-semibold">Jenis soal</label>
				<select id="formType" bind:value={() => type, setType} disabled={locked} class="field">
					{#each Object.entries(questionTypes) as [value, label]}<option {value}>{label}</option>{/each}
				</select>
			</div>
			<div>
				<label for="formPoints" class="mb-1.5 block text-sm font-semibold">Bobot (poin)</label>
				<input type="number" id="formPoints" bind:value={points} min="1" max="100" required disabled={locked} class="field" />
			</div>
		</div>

		<div>
			<p class="mb-1.5 text-sm font-semibold">Isi soal</p>
			{#key editor}<TiptapEditor {content} onUpdate={(html) => (content = html)} disabled={locked} />{/key}
		</div>

		{#if type === 'multiple_choice' || type === 'multiple_response'}
			{@const multiple = type === 'multiple_response'}
			<fieldset>
				<legend class="text-sm font-semibold">Pilihan jawaban</legend>
				<p class="mt-0.5 mb-2 text-xs text-muted-foreground">{multiple ? 'Tandai semua pilihan yang benar. Tiap pilihan salah mengurangi poin siswa.' : 'Tandai satu pilihan yang benar.'} Pilihan kosong tidak ikut disimpan.</p>
				<div class="space-y-2">
					{#each options as option (option.id)}
						<div class="flex items-center gap-2 sm:gap-3">
							<span class="bubble h-9 w-9 text-sm {multiple ? 'rounded-lg' : ''}" data-filled={option.isCorrect}>{option.label}</span>
							<input type="text" bind:value={option.text} disabled={locked} aria-label="Pilihan {option.label}" placeholder="Tuliskan jawaban untuk opsi {option.label}" class="field min-w-0 flex-1" />
							{#if !locked && !option.image}
								<label class="relative flex h-11 w-9 shrink-0 cursor-pointer items-center justify-center rounded-lg text-muted-foreground transition-ui hover:text-foreground" title="Gambar untuk pilihan {option.label}">
									{#if uploadingId === option.id}<LoaderCircle class="h-5 w-5 animate-spin" />{:else}<ImagePlus class="h-5 w-5" />{/if}
									<input type="file" accept="image/png,image/jpeg,image/gif,image/webp" class="sr-only" aria-label="Gambar untuk pilihan {option.label}" onchange={(e) => addImage(option, e.currentTarget)} />
								</label>
							{/if}
							<label class="flex h-11 shrink-0 cursor-pointer items-center gap-2 px-1 text-sm">
								<input type={multiple ? 'checkbox' : 'radio'} name="key" checked={option.isCorrect} onchange={(e) => (multiple ? (option.isCorrect = e.currentTarget.checked) : markOnly(option.id))} disabled={locked} class="h-5 w-5 accent-primary" /> Benar
							</label>
						</div>
						{#if option.image || hasMath(option.text)}
							<div class="ml-11 flex items-start gap-2 sm:ml-12">
								<RichText html={joinImage(option)} class="rounded-xl bg-muted/50 px-3 py-2 text-sm [&_img]:max-h-28" />
								{#if option.image && !locked}<Button variant="ghost" size="icon" aria-label="Hapus gambar pilihan {option.label}" onclick={() => (option.image = '')}><X /></Button>{/if}
							</div>
						{/if}
					{/each}
				</div>
			</fieldset>
		{:else if type === 'true_false'}
			<fieldset>
				<legend class="text-sm font-semibold">Pernyataan</legend>
				<p class="mt-0.5 mb-2 text-xs text-muted-foreground">Siswa menentukan benar atau salah untuk tiap pernyataan. Poin dibagi rata.</p>
				<div class="space-y-2">
					{#each statements as row, i (row.id)}
						<div class="flex flex-wrap items-center gap-2 sm:flex-nowrap">
							<input type="text" bind:value={row.text} disabled={locked} aria-label="Pernyataan {i + 1}" placeholder="Pernyataan {i + 1}" class="field min-w-0 flex-1 basis-full sm:basis-auto" />
							<div class="flex shrink-0 gap-2" role="group" aria-label="Kunci pernyataan {i + 1}">
								{#each [[true, 'Benar'], [false, 'Salah']] as [value, label]}
									<button type="button" aria-pressed={row.isCorrect === value} disabled={locked} onclick={() => (row.isCorrect = value as boolean)}
										class="flex h-11 items-center gap-2 rounded-xl border px-3 text-sm font-semibold transition-ui {row.isCorrect === value ? 'border-primary bg-primary/8 text-primary' : 'border-border hover:border-primary/50 hover:bg-muted/50'}">
										<span class="bubble h-6 w-6 text-xs" data-filled={row.isCorrect === value}>{String(label)[0]}</span>{label}
									</button>
								{/each}
							</div>
							{#if !locked}<Button variant="ghost" size="icon" aria-label="Hapus pernyataan {i + 1}" disabled={statements.length === 1} onclick={() => statements.splice(i, 1)}><X /></Button>{/if}
						</div>
					{/each}
				</div>
				{#if !locked}<Button variant="outline" size="sm" class="mt-3" disabled={statements.length >= 10} onclick={() => statements.push(blankOption(''))}><Plus /> Tambah pernyataan</Button>{/if}
			</fieldset>
		{:else if type === 'matching'}
			<fieldset>
				<legend class="mb-1.5 text-sm font-semibold">Pasangan yang benar</legend>
				<div class="space-y-2">
					{#each pairs as pair, i (pair.id)}
						<div class="flex items-center gap-2">
							<input type="text" bind:value={pair.leftText} disabled={locked} aria-label="Pasangan {i + 1} kiri" placeholder="Indonesia" class="field min-w-0 flex-1" />
							<ArrowRight class="h-4 w-4 shrink-0 text-muted-foreground" />
							<input type="text" bind:value={pair.rightText} disabled={locked} aria-label="Pasangan {i + 1} kanan" placeholder="Jakarta" class="field min-w-0 flex-1" />
							{#if !locked}<Button variant="ghost" size="icon" aria-label="Hapus pasangan {i + 1}" disabled={pairs.length === 1} onclick={() => pairs.splice(i, 1)}><X /></Button>{/if}
						</div>
					{/each}
				</div>
				{#if !locked}<Button variant="outline" size="sm" class="mt-3" onclick={() => pairs.push(blankPair())}><Plus /> Tambah pasangan</Button>{/if}
			</fieldset>
		{:else if type === 'short_answer'}
			<div>
				<label for="formAnswerKey" class="mb-1.5 block text-sm font-semibold">Kunci jawaban</label>
				<input type="text" id="formAnswerKey" bind:value={answerKey} disabled={locked} placeholder="Jakarta | DKI Jakarta" class="field" />
				<p class="mt-1.5 text-xs text-muted-foreground">Dinilai otomatis, huruf besar dan kecil dianggap sama. Pisahkan beberapa jawaban yang diterima dengan tanda |.</p>
			</div>
		{/if}

		<details class="group rounded-2xl border border-border" bind:open={explanationOpen}>
			<summary class="cursor-pointer rounded-2xl px-4 py-3 text-sm font-semibold transition-ui hover:bg-muted/50">Pembahasan <span class="font-normal text-muted-foreground">(opsional, tampil bersama kunci jawaban)</span></summary>
			<div class="px-4 pb-4" id="explanation-editor">
				{#key editor}<TiptapEditor content={explanation} onUpdate={(html) => (explanation = html)} disabled={locked} />{/key}
			</div>
		</details>

		<div class="grid gap-4 sm:grid-cols-2">
			<div>
				<label for="formCategoryId" class="mb-1.5 block text-sm font-semibold">Kategori</label>
				<select id="formCategoryId" bind:value={categoryId} disabled={locked} class="field">
					<option value={null}>Tanpa kategori</option>
					{#each categories as cat}<option value={cat.id}>{cat.name}</option>{/each}
				</select>
			</div>
			<div>
				<label for="formTagsString" class="mb-1.5 block text-sm font-semibold">Tag</label>
				<input type="text" id="formTagsString" bind:value={tags} disabled={locked} placeholder="aljabar, kelas 9" class="field" />
			</div>
		</div>
	</form>

	{#snippet footer()}
		<Button variant="outline" onclick={() => (open = false)}>{locked ? 'Tutup' : 'Batal'}</Button>
		{#if !locked}
			{#if !id}<Button variant="outline" disabled={saving} onclick={() => save(true)}>Simpan dan tambah lagi</Button>{/if}
			<Button disabled={saving} onclick={() => save()}>Simpan soal</Button>
		{/if}
	{/snippet}
</Modal>
