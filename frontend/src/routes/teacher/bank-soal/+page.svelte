<script lang="ts">
	import Pager from '#lib/components/Pager.svelte';
	import { onMount } from 'svelte';
	import { authStore, type QuestionType } from '#lib';
	import { getApiUrl } from '#lib/config.js';
	import { apiError, questionTypes } from '#lib/utils.js';
	import { toast } from 'svelte-sonner';
	import * as AlertDialog from '#lib/components/shadcn/ui/alert-dialog/index.ts';
	import { Skeleton } from '#lib/components/shadcn/ui/skeleton/index.ts';
	import { Button } from '#lib/components/shadcn/ui/button/index.js';
	import Modal from '#lib/components/Modal.svelte';
	import QuestionForm from '#lib/components/QuestionForm.svelte';
	import QuestionImport from '#lib/components/QuestionImport.svelte';
	import RichText from '#lib/components/RichText.svelte';
	import PageHeader from '#lib/components/PageHeader.svelte';
	import { Copy, Eye, Pencil, Plus, Search, Trash2, Upload } from 'lucide-svelte';

	type Question = {
		id: string;
		type: QuestionType;
		content: string;
		points: number;
		explanation: string;
		category_id?: string;
		options?: { id: string; text: string }[];
		pairs?: { id: string; leftText: string; rightText: string }[];
		tags?: string[];
		is_locked?: boolean;
		exam_count?: number;
	};

	type Category = {
		id: string;
		name: string;
		description: string;
		question_count: number;
		is_locked: boolean;
		created_at?: string;
		updated_at?: string;
	};

	// Local state
	let categories = $state<Category[]>([]);
	let currentCategory = $state<Category | null>(null);
	let questions = $state<Question[]>([]);
	let loading = $state(true);
	let form = $state<ReturnType<typeof QuestionForm>>();
	let importOpen = $state(false);

	// Filter and Search states
	let searchQuery = $state('');
	let selectedType = $state('all');
	let questionPage = $state(1);
	let selectedTag = $state('all');

	// Category Form state
	let categoryFormOpen = $state(false);
	let categoryFormEditing = $state(false);
	let categoryFormId = $state('');
	let categoryFormName = $state('');
	let categoryFormDescription = $state('');

	// Dialog state
	let deleteCategoryDialogOpen = $state(false);
	let categoryToDelete = $state<Category | null>(null);

	let deleteQuestionDialogOpen = $state(false);
	let questionToDelete = $state<string | null>(null);

	function promptCategoryDelete(cat: Category) {
		if (cat.is_locked) {
			showToast('Kategori ini tidak bisa dihapus karena soalnya dipakai ujian', 'error');
			return;
		}
		categoryToDelete = cat;
		deleteCategoryDialogOpen = true;
	}

	function promptQuestionDelete(id: string) {
		questionToDelete = id;
		deleteQuestionDialogOpen = true;
	}

	async function confirmCategoryDelete() {
		if (categoryToDelete) {
			await handleCategoryDelete(categoryToDelete);
			categoryToDelete = null;
			deleteCategoryDialogOpen = false;
		}
	}

	async function confirmQuestionDelete() {
		if (questionToDelete) {
			await handleDelete(questionToDelete);
			questionToDelete = null;
			deleteQuestionDialogOpen = false;
		}
	}


	// Derived filter helpers
	let allTags = $derived(['all', ...new Set(questions.flatMap(q => q.tags || []))]);

	let filteredQuestions = $derived(
		questions.filter(q => {
			const rawContent = q.content.toLowerCase();
			const rawExplanation = (q.explanation || '').toLowerCase();
			const rawTags = (q.tags || []).map(t => t.toLowerCase());
			
			const matchesSearch = rawContent.includes(searchQuery.toLowerCase()) || 
			                      rawExplanation.includes(searchQuery.toLowerCase()) ||
			                      rawTags.some(t => t.includes(searchQuery.toLowerCase()));
			
			const matchesType = selectedType === 'all' || q.type === selectedType;
			const matchesTag = selectedTag === 'all' || (q.tags && q.tags.includes(selectedTag));
			
			return matchesSearch && matchesType && matchesTag;
		})
	);

	onMount(async () => {
		await loadCategories();
		await loadQuestions();
	});

	// API Category CRUD helpers
	async function loadCategories() {
		try {
			const res = await authStore.authFetch(getApiUrl('/api/v1/question-categories'));
			if (res.ok) {
				categories = await res.json();
			} else {
				throw await apiError(res, 'Gagal memuat kategori');
			}
		} catch (err: any) {
			showToast(err.message, 'error');
		}
	}

	function openAddCategoryForm() {
		categoryFormEditing = false;
		categoryFormId = '';
		categoryFormName = '';
		categoryFormDescription = '';
		categoryFormOpen = true;
	}

	function openEditCategoryForm(cat: Category) {
		categoryFormEditing = true;
		categoryFormId = cat.id;
		categoryFormName = cat.name;
		categoryFormDescription = cat.description;
		categoryFormOpen = true;
	}

	async function handleCategorySubmit(e: Event) {
		e.preventDefault();
		if (!categoryFormName.trim()) {
			showToast('Nama kategori masih kosong', 'error');
			return;
		}

		const payload = {
			name: categoryFormName,
			description: categoryFormDescription
		};

		try {
			const url = categoryFormEditing 
				? getApiUrl(`/api/v1/question-categories/${categoryFormId}`)
				: getApiUrl('/api/v1/question-categories');
			const method = categoryFormEditing ? 'PUT' : 'POST';

			const res = await authStore.authFetch(url, {
				method,
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify(payload)
			});

			if (!res.ok) throw await apiError(res, 'Gagal menyimpan kategori');
			showToast(categoryFormEditing ? 'Kategori disimpan' : 'Kategori ditambahkan');
			await loadCategories();
			categoryFormOpen = false;
		} catch (err: any) {
			showToast(err.message, 'error');
		}
	}

	async function handleCategoryDelete(cat: Category) {

		try {
			const res = await authStore.authFetch(getApiUrl(`/api/v1/question-categories/${cat.id}`), {
				method: 'DELETE'
			});
			if (!res.ok) throw await apiError(res, 'Gagal menghapus kategori');
			showToast('Kategori dihapus');
			await loadCategories();
			if (currentCategory?.id === cat.id) {
				currentCategory = null;
			}
		} catch (err: any) {
			showToast(err.message, 'error');
		}
	}

	// Load questions of the open category
	async function loadQuestions() {
		loading = true;
		const cat = currentCategory;
		try {
			let url = getApiUrl('/api/v1/questions');
			if (cat) {
				url += `?category_id=${cat.id}`;
			}
			const res = await authStore.authFetch(url);
			if (res.ok) {
				const data = await res.json();
				questions = data;
			} else {
				throw await apiError(res, 'Gagal memuat soal');
			}
		} catch (err: any) {
			questions = [];
			showToast(err.message, 'error');
		} finally {
			loading = false;
		}
	}

	function showToast(message: string, type: 'success' | 'error' = 'success') {
		if (type === 'error') {
			toast.error(message);
		} else {
			toast.success(message);
		}
	}

	async function selectCategory(cat: Category | null) {
		currentCategory = cat;
		await loadQuestions();
	}

	async function reload() {
		await loadQuestions();
		await loadCategories(); // the cards show the number of questions
	}

	// Delete question action
	async function handleDelete(id: string) {

		try {
			const res = await authStore.authFetch(getApiUrl(`/api/v1/questions/${id}`), {
				method: 'DELETE'
			});
			if (!res.ok) throw await apiError(res, 'Gagal mengarsipkan soal');
			showToast('Soal diarsipkan');
			await loadQuestions();
			await loadCategories();
		} catch (err: any) {
			showToast(err.message, 'error');
		}
	}

</script>

<svelte:head>
	<title>Bank soal | cuyexam</title>
</svelte:head>

<div class="space-y-6">
	{#if !currentCategory}
		<PageHeader title="Bank soal" description="Kumpulan soal per mata pelajaran. Soal di sini bisa dipakai ulang di banyak ujian.">
			{#snippet actions()}<Button onclick={openAddCategoryForm}><Plus /> Tambah kategori</Button>{/snippet}
		</PageHeader>

		{#if categories.length === 0}
			<section class="flex flex-col items-start justify-between gap-4 rounded-3xl border border-dashed border-input p-6 sm:flex-row sm:items-center">
				<div>
					<h2 class="font-semibold">Belum ada kategori</h2>
					<p class="mt-1 text-sm text-muted-foreground">Mulai dengan satu kategori, misalnya Matematika kelas 9, lalu isi soalnya.</p>
				</div>
				<Button onclick={openAddCategoryForm}>Tambah kategori</Button>
			</section>
		{:else}
			<ul class="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
				{#each categories as cat (cat.id)}
					<li class="relative flex flex-col justify-between gap-6 rounded-3xl border border-border bg-card p-6 shadow-sm transition-ui hover:border-primary/50">
						<div>
							<!-- The whole card opens the category; the icon buttons sit above the link area. -->
							<h2 class="font-semibold">
								<button type="button" onclick={() => selectCategory(cat)} class="text-left after:absolute after:inset-0 after:rounded-3xl">{cat.name}</button>
							</h2>
							<p class="mt-1 line-clamp-2 text-sm text-muted-foreground">{cat.description || 'Tanpa keterangan'}</p>
						</div>
						<div class="flex items-center justify-between">
							<p class="text-sm"><span class="text-2xl font-bold tabular-nums">{cat.question_count}</span> <span class="text-muted-foreground">soal</span>{#if cat.is_locked}<span class="ml-3 text-xs text-muted-foreground">Dipakai ujian</span>{/if}</p>
							<div class="relative z-10 -mr-2 flex">
								<Button variant="ghost" size="icon" aria-label="Ubah kategori {cat.name}" title="Ubah kategori" onclick={() => openEditCategoryForm(cat)}><Pencil /></Button>
								<Button variant="ghost" size="icon" class="hover:text-destructive" disabled={cat.is_locked} aria-label="Hapus kategori {cat.name}" title={cat.is_locked ? 'Tidak bisa dihapus: soalnya dipakai ujian' : 'Hapus kategori'} onclick={() => promptCategoryDelete(cat)}><Trash2 /></Button>
							</div>
						</div>
					</li>
				{/each}
			</ul>
		{/if}
	{:else}
		<PageHeader title={currentCategory.name} description={currentCategory.description || ''} onBack={() => selectCategory(null)}>
			{#snippet actions()}
				<Button variant="outline" onclick={() => (importOpen = true)}><Upload /> Impor soal</Button>
				<Button onclick={() => form?.show({ category_id: currentCategory?.id })}><Plus /> Tambah soal</Button>
			{/snippet}
		</PageHeader>

		{#if loading}
			<div class="space-y-4">
				{#each Array(3) as _}<Skeleton class="h-24 w-full rounded-3xl" />{/each}
			</div>
		{:else if questions.length === 0}
			<section class="flex flex-col items-start justify-between gap-4 rounded-3xl border border-dashed border-input p-6 sm:flex-row sm:items-center">
				<div>
					<h2 class="font-semibold">Kategori ini masih kosong</h2>
					<p class="mt-1 text-sm text-muted-foreground">Tulis soal satu per satu, atau tempel banyak soal sekaligus dari Word.</p>
				</div>
				<Button onclick={() => form?.show({ category_id: currentCategory?.id })}>Tambah soal</Button>
			</section>
		{:else}
			<section class="rounded-3xl border border-border bg-card shadow-sm" aria-label="Daftar soal">
				<div class="grid gap-3 border-b border-border p-4 sm:grid-cols-[minmax(0,1fr)_13rem_11rem]">
					<div class="relative">
						<Search class="pointer-events-none absolute top-3.5 left-3.5 h-4 w-4 text-muted-foreground" />
						<input type="search" aria-label="Cari soal" bind:value={searchQuery} placeholder="Cari isi soal, pembahasan, atau tag" class="field pl-10" />
					</div>
					<select aria-label="Jenis soal" bind:value={selectedType} class="field">
						<option value="all">Semua jenis soal</option>
						{#each Object.entries(questionTypes) as [value, label]}<option {value}>{label}</option>{/each}
					</select>
					<select aria-label="Tag" bind:value={selectedTag} class="field">
						<option value="all">Semua tag</option>
						{#each allTags.filter((t) => t !== 'all') as tag}<option value={tag}>{tag}</option>{/each}
					</select>
				</div>

				{#if filteredQuestions.length === 0}
					<div class="px-6 py-14 text-center text-sm text-muted-foreground">
						<p>Tidak ada soal yang cocok.</p>
						<Button variant="link" onclick={() => { searchQuery = ''; selectedType = 'all'; selectedTag = 'all'; }}>Hapus filter</Button>
					</div>
				{:else}
					<ol class="divide-y divide-border">
						{#each filteredQuestions.slice((questionPage - 1) * 25, questionPage * 25) as question, pageIndex (question.id)}
							<li class="flex flex-col gap-3 px-6 py-4 sm:flex-row sm:items-center sm:gap-5">
								<span class="hidden w-7 shrink-0 text-sm font-semibold text-muted-foreground tabular-nums sm:block">{(questionPage - 1) * 25 + pageIndex + 1}</span>
								<div class="min-w-0 flex-1">
									<RichText compact html={question.content} class="line-clamp-2 font-medium" />
									<p class="mt-1 text-xs text-muted-foreground tabular-nums">
										{questionTypes[question.type]}, {question.points} poin{question.exam_count ? `, dipakai di ${question.exam_count} ujian` : ''}{question.is_locked ? ' (terkunci)' : ''}
										{#each question.tags ?? [] as tag}<span class="ml-2 inline-block rounded-md bg-muted px-1.5 py-0.5 font-medium text-foreground">{tag}</span>{/each}
									</p>
								</div>
								<div class="-ml-3 flex shrink-0 sm:-mr-2 sm:ml-0">
									{#if question.is_locked}
										<Button variant="ghost" size="icon" aria-label="Lihat soal" title="Lihat soal (terkunci)" onclick={() => form?.show(question)}><Eye /></Button>
									{:else}
										<Button variant="ghost" size="icon" aria-label="Ubah soal" title="Ubah soal" onclick={() => form?.show(question)}><Pencil /></Button>
									{/if}
									<Button variant="ghost" size="icon" aria-label="Duplikat soal" title="Duplikat soal" onclick={() => form?.show({ ...question, id: '' })}><Copy /></Button>
									<Button variant="ghost" size="icon" class="hover:text-destructive" disabled={question.is_locked} aria-label="Arsipkan soal" title={question.is_locked ? 'Tidak bisa diarsipkan: dipakai ujian' : 'Arsipkan soal'} onclick={() => promptQuestionDelete(question.id)}><Trash2 /></Button>
								</div>
							</li>
						{/each}
					</ol>
					<Pager total={filteredQuestions.length} bind:page={questionPage} />
				{/if}
			</section>
		{/if}
	{/if}
</div>

<QuestionForm bind:this={form} {categories} onsaved={reload} />
<QuestionImport bind:open={importOpen} category={currentCategory} onimported={reload} />

<Modal bind:open={categoryFormOpen} title={categoryFormEditing ? 'Ubah kategori' : 'Tambah kategori'}>
	<form id="category-form" onsubmit={handleCategorySubmit} class="space-y-4">
		<div>
			<label for="catName" class="mb-1.5 block text-sm font-semibold">Nama</label>
			<input type="text" id="catName" bind:value={categoryFormName} placeholder="Matematika kelas 9" required class="field" />
		</div>
		<div>
			<label for="catDesc" class="mb-1.5 block text-sm font-semibold">Keterangan</label>
			<textarea id="catDesc" bind:value={categoryFormDescription} rows="3" class="field"></textarea>
		</div>
	</form>
	{#snippet footer()}
		<Button variant="outline" onclick={() => (categoryFormOpen = false)}>Batal</Button>
		<Button type="submit" form="category-form">Simpan kategori</Button>
	{/snippet}
</Modal>

{#snippet confirmDialog(title: string, text: string, action: string, run: () => void)}
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title>{title}</AlertDialog.Title>
			<AlertDialog.Description>{text}</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel>Batal</AlertDialog.Cancel>
			<AlertDialog.Action onclick={run} class="bg-destructive text-destructive-foreground hover:bg-destructive/90">{action}</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
{/snippet}

<AlertDialog.Root bind:open={deleteCategoryDialogOpen}>
	{@render confirmDialog(`Hapus kategori ${categoryToDelete?.name ?? ''}?`, 'Semua soal di dalamnya ikut diarsipkan.', 'Hapus', confirmCategoryDelete)}
</AlertDialog.Root>
<AlertDialog.Root bind:open={deleteQuestionDialogOpen}>
	{@render confirmDialog('Arsipkan soal ini?', 'Soal hilang dari bank soal, tapi tetap ada di ujian yang sudah memakainya.', 'Arsipkan', confirmQuestionDelete)}
</AlertDialog.Root>
