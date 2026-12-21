<script lang="ts">
	import Pager from '#lib/components/Pager.svelte';
	import { onMount } from 'svelte';
	import { TiptapEditor, authStore } from '#lib';
	import { getApiUrl } from '#lib/config.js';
	import { apiError } from '#lib/utils.js';
	import { toast } from 'svelte-sonner';
	import * as AlertDialog from '#lib/components/shadcn/ui/alert-dialog/index.ts';
	import { Skeleton } from '#lib/components/shadcn/ui/skeleton/index.ts';
	import { 
		Plus, 
		Edit2, 
		Trash2, 
		Check, 
		X, 
		ChevronLeft,
		BookOpen,
		HelpCircle,
		Save,
		AlertCircle,
		Sparkles,
		Search,
		Copy,
		FolderArchive,
		Info,
		ShieldAlert,
		Tag,
		Lock,
		Folder,
		FolderOpen,
		ArrowLeft,
		Upload,
		FileUp,
		Download
	} from 'lucide-svelte';

	// Question structures definition
	type QuestionType = 'multiple_choice' | 'matching' | 'essay' | 'short_answer';

	type Option = {
		id: string;
		label: string; // A, B, C, D, E
		text: string;
		isCorrect: boolean;
	};

	type MatchPair = {
		id: string;
		leftText: string;
		rightText: string;
	};

	type Question = {
		id: string;
		type: QuestionType;
		content: string;
		points: number;
		explanation: string;
		category_id?: string;
		options?: Option[];
		pairs?: MatchPair[];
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
	let isEditing = $state(false);
	let formOpen = $state(false);
	
	// Filter and Search states
	let searchQuery = $state('');
	let selectedType = $state('all');
	let questionPage = $state(1);
	let selectedTag = $state('all');

	// Form state
	let formId = $state('');
	let formType = $state<QuestionType>('multiple_choice');
	let formContent = $state('<p>Ketik soal di sini...</p>');
	let formPoints = $state(5);
	let formExplanation = $state('');
	let formTagsString = $state('');
	let formCategoryId = $state<string | null>(null);
	let formLocked = $state(false);
	let formAnswerKey = $state(''); // For short_answer type

	// CSV Import state (Feature 7)
	type CsvPreviewRow = {
		content: string;
		type: QuestionType;
		points: number;
		explanation: string;
		options?: Option[];
		pairs?: MatchPair[];
		answer_key?: string;
		summary?: string;
		status: 'pending' | 'ok' | 'error';
		error?: string;
	};

	let csvImportOpen = $state(false);
	let csvImportLoading = $state(false);
	let csvImportFile = $state<File | null>(null);
	let csvImportPreview = $state<CsvPreviewRow[]>([]);
	let csvImportProgress = $state(0);
	
	// Multiple choice form state (Options A-E)
	let formOptions = $state<Option[]>([
		{ id: '1', label: 'A', text: '', isCorrect: false },
		{ id: '2', label: 'B', text: '', isCorrect: false },
		{ id: '3', label: 'C', text: '', isCorrect: false },
		{ id: '4', label: 'D', text: '', isCorrect: false },
		{ id: '5', label: 'E', text: '', isCorrect: false }
	]);

	// Matching pairs state
	let formPairs = $state<MatchPair[]>([
		{ id: '1', leftText: '', rightText: '' }
	]);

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
			showToast('Kategori ini tidak dapat dihapus karena soal di dalamnya aktif di ujian!', 'error');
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
			showToast('Nama kategori wajib diisi!', 'error');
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
			showToast(categoryFormEditing ? 'Kategori berhasil diperbarui!' : 'Kategori berhasil ditambahkan!');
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
			showToast('Kategori berhasil dihapus!');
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

	function openAddForm() {
		isEditing = false;
		formId = '';
		formType = 'multiple_choice';
		formContent = '<p>Ketik soal di sini...</p>';
		formPoints = 5;
		formExplanation = '';
		formTagsString = '';
		formCategoryId = currentCategory ? currentCategory.id : null;
		formLocked = false;
		formOptions = [
			{ id: '1', label: 'A', text: '', isCorrect: false },
			{ id: '2', label: 'B', text: '', isCorrect: false },
			{ id: '3', label: 'C', text: '', isCorrect: false },
			{ id: '4', label: 'D', text: '', isCorrect: false },
			{ id: '5', label: 'E', text: '', isCorrect: false }
		];
		formPairs = [{ id: '1', leftText: '', rightText: '' }];
		formOpen = true;
	}

	function openEditForm(question: Question) {
		isEditing = true;
		formId = question.id;
		formType = question.type;
		formContent = question.content;
		formPoints = question.points;
		formExplanation = question.explanation || '';
		formTagsString = question.tags ? question.tags.join(', ') : '';
		formCategoryId = question.category_id || null;
		formLocked = !!question.is_locked;
		
		if ((question.type === 'multiple_choice' || question.type === 'short_answer') && question.options) {
			formOptions = JSON.parse(JSON.stringify(question.options));
		} else {
			formOptions = [
				{ id: '1', label: 'A', text: '', isCorrect: false },
				{ id: '2', label: 'B', text: '', isCorrect: false },
				{ id: '3', label: 'C', text: '', isCorrect: false },
				{ id: '4', label: 'D', text: '', isCorrect: false },
				{ id: '5', label: 'E', text: '', isCorrect: false }
			];
		}

		if (question.type === 'matching' && question.pairs) {
			formPairs = JSON.parse(JSON.stringify(question.pairs));
		} else {
			formPairs = [{ id: '1', leftText: '', rightText: '' }];
		}
		
		formOpen = true;
	}

	function addPairRow() {
		if (formLocked) return;
		formPairs = [...formPairs, { id: Math.random().toString(), leftText: '', rightText: '' }];
	}

	function removePairRow(index: number) {
		if (formLocked) return;
		if (formPairs.length > 1) {
			formPairs = formPairs.filter((_, i) => i !== index);
		}
	}

	// Submit Form Action
	async function handleSubmit(e: Event) {
		e.preventDefault();

		if (formLocked) {
			showToast('Soal ini terkunci dan tidak dapat diubah!', 'error');
			return;
		}
		
		if (!formContent || formContent === '<p></p>' || formContent === '<p>Ketik soal di sini...</p>') {
			showToast('Konten soal tidak boleh kosong!', 'error');
			return;
		}

		// Validation for Multiple Choice
		if (formType === 'multiple_choice') {
			const hasOptionText = formOptions.some(o => o.text.trim() !== '');
			if (!hasOptionText) {
				showToast('Minimal satu opsi jawaban harus diisi!', 'error');
				return;
			}
			const hasCorrect = formOptions.some(o => o.isCorrect);
			if (!hasCorrect) {
				showToast('Pilih salah satu opsi sebagai jawaban yang benar!', 'error');
				return;
			}
		}

		// Validation for Matching pairs
		if (formType === 'matching') {
			const hasValidPairs = formPairs.some(p => p.leftText.trim() !== '' && p.rightText.trim() !== '');
			if (!hasValidPairs) {
				showToast('Minimal harus ada satu pasangan jodoh yang valid!', 'error');
				return;
			}
		}

		// Parse tags from comma separated string
		const parsedTags = formTagsString.split(',')
			.map(t => t.trim())
			.filter(t => t !== '');

		const payload: Question = {
			id: formId || Math.random().toString(),
			type: formType,
			content: formContent,
			points: formPoints,
			explanation: formExplanation,
			category_id: formCategoryId || undefined,
			tags: parsedTags
		};

		if (formType === 'multiple_choice') {
			payload.options = formOptions.filter(o => o.text.trim() !== '');
		} else if (formType === 'matching') {
			payload.pairs = formPairs.filter(p => p.leftText.trim() !== '' && p.rightText.trim() !== '');
		} else if (formType === 'short_answer') {
			// Store answer key as option with label 'KEY' and is_correct = true
			if (!formAnswerKey.trim()) {
				showToast('Kunci jawaban tidak boleh kosong untuk tipe Jawaban Singkat!', 'error');
				return;
			}
			payload.options = [{
				id: Math.random().toString(),
				label: 'KEY',
				text: formAnswerKey.trim(),
				isCorrect: true
			}];
		}

		try {
			const url = formId ? getApiUrl(`/api/v1/questions/${formId}`) : getApiUrl('/api/v1/questions');
			const method = formId ? 'PUT' : 'POST';
			
			const res = await authStore.authFetch(url, {
				method,
				headers: { 
					'Content-Type': 'application/json'
				},
				body: JSON.stringify(payload)
			});

			if (!res.ok) throw await apiError(res, 'Gagal menyimpan soal');

			showToast(isEditing ? 'Soal berhasil diperbarui!' : 'Soal berhasil ditambahkan!');
			await loadQuestions();
			await loadCategories(); // Reload to update question counts
			formOpen = false;
		} catch (err: any) {
			// The form stays open so nothing typed is lost.
			showToast(err.message, 'error');
		}
	}

	// Clone question action
	async function handleClone(question: Question) {
		const clonedPayload: Question = {
			id: Math.random().toString(),
			type: question.type,
			content: question.content + ' <span class="text-xs text-muted-foreground font-semibold bg-muted px-1.5 py-0.5 rounded border border-border inline-block ml-1">Klon</span>',
			points: question.points,
			explanation: question.explanation || '',
			category_id: question.category_id,
			tags: question.tags ? [...question.tags] : []
		};

		if (question.type === 'multiple_choice' && question.options) {
			clonedPayload.options = question.options.map(o => ({ ...o, id: Math.random().toString() }));
		} else if (question.type === 'matching' && question.pairs) {
			clonedPayload.pairs = question.pairs.map(p => ({ ...p, id: Math.random().toString() }));
		}

		try {
			const res = await authStore.authFetch(getApiUrl('/api/v1/questions'), {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify(clonedPayload)
			});
			if (!res.ok) throw await apiError(res, 'Gagal menduplikasi soal');
			showToast('Soal berhasil diduplikasi!');
			await loadQuestions();
			await loadCategories();
		} catch (err: any) {
			showToast(err.message, 'error');
		}
	}

	// Delete question action
	async function handleDelete(id: string) {

		try {
			const res = await authStore.authFetch(getApiUrl(`/api/v1/questions/${id}`), {
				method: 'DELETE'
			});
			if (!res.ok) throw await apiError(res, 'Gagal mengarsipkan soal');
			showToast('Soal berhasil diarsipkan!');
			await loadQuestions();
			await loadCategories();
		} catch (err: any) {
			showToast(err.message, 'error');
		}
	}

	// Feature 7: CSV Import for Bank Soal
	// Feature 7: Robust CSV Parser for Bank Soal
	function parseCsvText(text: string): Array<Record<string, string>> {
		const rawLines = text.replace(/\r\n/g, '\n').replace(/\r/g, '\n').trim().split('\n').filter((l) => l.trim());
		if (rawLines.length < 2) return [];

		// Auto-detect delimiter: check first line for highest occurrence of comma, semicolon, or tab
		const firstLine = rawLines[0];
		const commaCount = (firstLine.match(/,/g) || []).length;
		const semiCount = (firstLine.match(/;/g) || []).length;
		const tabCount = (firstLine.match(/\t/g) || []).length;
		let delim = ',';
		if (semiCount > commaCount && semiCount > tabCount) delim = ';';
		else if (tabCount > commaCount && tabCount > semiCount) delim = '\t';

		// Helper to parse a single line into cells respecting quotes and escaped quotes
		const parseLine = (line: string): string[] => {
			const fields: string[] = [];
			let inQuotes = false;
			let cur = '';
			for (let i = 0; i < line.length; i++) {
				const ch = line[i];
				if (ch === '"') {
					if (inQuotes && i + 1 < line.length && line[i + 1] === '"') {
						cur += '"';
						i++; // Skip escaped quote
					} else {
						inQuotes = !inQuotes;
					}
				} else if (ch === delim && !inQuotes) {
					fields.push(cur.trim());
					cur = '';
				} else {
					cur += ch;
				}
			}
			fields.push(cur.trim());
			return fields.map(f => f.replace(/^"|"$/g, '').trim());
		};

		const headers = parseLine(rawLines[0]);
		return rawLines.slice(1).map((line) => {
			const fields = parseLine(line);
			return Object.fromEntries(headers.map((h, i) => [h, fields[i] ?? '']));
		});
	}

	function downloadCsvTemplate() {
		const templateContent = `type,content,points,option_a,option_b,option_c,option_d,option_e,correct_option,answer_key,pairs,explanation
multiple_choice,"<p>Siapakah presiden pertama Republik Indonesia?</p>",5,"Ir. Soekarno","Drs. Mohammad Hatta","Jenderal Soedirman","Sutan Sjahrir","Mr. Soepomo",A,,,"Ir. Soekarno adalah presiden pertama RI."
short_answer,"<p>Apakah nama ibukota negara Indonesia saat ini?</p>",5,,,,,,,Jakarta,,"Ibukota Indonesia adalah Jakarta."
essay,"<p>Jelaskan secara singkat proses fotosintesis pada tumbuhan hijau!</p>",10,,,,,,,,,"Fotosintesis mengubah CO2 dan air menjadi glukosa dan O2 menggunakan cahaya."
matching,"<p>Pasangkan nama negara di sebelah kiri dengan ibukotanya di sebelah kanan!</p>",10,,,,,,,,,"Indonesia|Jakarta;Jepang|Tokyo;Prancis|Paris","Pasangan: Indonesia-Jakarta, Jepang-Tokyo, Prancis-Paris."`;

		const blob = new Blob([templateContent], { type: 'text/csv;charset=utf-8;' });
		const url = URL.createObjectURL(blob);
		const link = document.createElement('a');
		link.href = url;
		link.setAttribute('download', 'template_import_bank_soal.csv');
		document.body.appendChild(link);
		link.click();
		document.body.removeChild(link);
		URL.revokeObjectURL(url);
		toast.success('Template CSV 4 jenis soal berhasil diunduh!');
	}

	async function handleCSVFileChange(e: Event) {
		const input = e.target as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;
		csvImportFile = file;
		const text = await file.text();
		const rows = parseCsvText(text);

		csvImportPreview = rows.map((rawRow) => {
			// Create normalized lowercase key mapping without spaces or underscores
			const normMap: Record<string, string> = {};
			for (const [k, v] of Object.entries(rawRow)) {
				const cleanKey = k.toLowerCase().replace(/[\s_-]+/g, '');
				normMap[cleanKey] = v;
			}

			const getVal = (...keys: string[]): string => {
				for (const k of keys) {
					const cleanKey = k.toLowerCase().replace(/[\s_-]+/g, '');
					if (normMap[cleanKey] !== undefined && normMap[cleanKey] !== '') {
						return normMap[cleanKey];
					}
				}
				return '';
			};

			const rawType = getVal('type', 'tipe', 'jenis', 'jenissoal') || 'multiple_choice';
			const normalizedType = rawType.toLowerCase().replace('-', '_');
			const type: QuestionType = (['multiple_choice', 'matching', 'essay', 'short_answer'].includes(normalizedType))
				? (normalizedType as QuestionType)
				: 'multiple_choice';

			const rawContent = getVal('content', 'soal', 'pertanyaan', 'question', 'isi') || '';
			const content = rawContent.trim().startsWith('<') ? rawContent.trim() : `<p>${rawContent.trim()}</p>`;
			const points = parseInt(getVal('points', 'poin', 'bobot', 'skor', 'point') || '5', 10) || 5;
			const explanation = getVal('explanation', 'penjelasan', 'pembahasan', 'keterangan');
			const answerKey = getVal('answer_key', 'kunci', 'jawaban', 'kuncijawaban');

			let options: Option[] | undefined = undefined;
			let pairs: MatchPair[] | undefined = undefined;
			let summary = '';

			if (type === 'multiple_choice') {
				const correctOpt = (getVal('correct_option', 'kunci', 'jawaban_benar', 'kuncijawaban', 'jawabanbenar') || 'A').trim().toUpperCase();
				const labels = ['A', 'B', 'C', 'D', 'E'];
				options = labels.map((lbl) => {
					const lLower = lbl.toLowerCase();
					const text = getVal(
						`option_${lLower}`,
						`opsi_${lLower}`,
						`pilihan_${lLower}`,
						`jawaban_${lLower}`,
						`opt_${lLower}`,
						`pilihan${lLower}`,
						`opsi${lLower}`,
						`option${lLower}`,
						lLower
					).trim();
					return {
						id: Math.random().toString(),
						label: lbl,
						text,
						isCorrect: correctOpt === lbl
					};
				}).filter((o) => o.text !== '');

				summary = `${options.length} pilihan (Kunci: ${correctOpt || 'Belum dipilih'})`;
			} else if (type === 'matching') {
				const rawPairs = getVal('pairs', 'pasangan', 'matching', 'jodoh', 'jodohkan');
				pairs = rawPairs.split(';').map((p) => {
					const [left, right] = p.split('|');
					return {
						id: Math.random().toString(),
						leftText: (left || '').trim(),
						rightText: (right || '').trim()
					};
				}).filter((p) => p.leftText && p.rightText);

				summary = `${pairs.length} pasangan terdeteksi`;
			} else if (type === 'short_answer') {
				summary = `Kunci: "${answerKey || '(kosong)'}"`;
			} else if (type === 'essay') {
				summary = 'Uraian / Esai Bebas';
			}

			return {
				content,
				type,
				points,
				explanation,
				options,
				pairs,
				answer_key: answerKey,
				summary,
				status: 'pending' as const
			};
		});
	}

	async function importCSVQuestions() {
		if (!csvImportPreview.length) return;
		csvImportLoading = true;
		csvImportProgress = 0;
		let succeeded = 0, failed = 0;

		for (let i = 0; i < csvImportPreview.length; i++) {
			const row = csvImportPreview[i];
			if (!row.content || row.content === '<p></p>') {
				csvImportPreview[i] = { ...row, status: 'error', error: 'Kolom content tidak boleh kosong' };
				failed++;
				continue;
			}

			const payload: Question = {
				id: Math.random().toString(),
				type: row.type,
				content: row.content,
				points: row.points,
				explanation: row.explanation || '',
				category_id: currentCategory?.id
			};

			if (row.type === 'multiple_choice') {
				if (!row.options || row.options.length < 2) {
					csvImportPreview[i] = { ...row, status: 'error', error: 'Minimal harus ada 2 opsi pilihan' };
					failed++;
					continue;
				}
				payload.options = row.options;
			} else if (row.type === 'matching') {
				if (!row.pairs || row.pairs.length < 1) {
					csvImportPreview[i] = { ...row, status: 'error', error: 'Minimal harus ada 1 pasangan valid (format: Kiri|Kanan)' };
					failed++;
					continue;
				}
				payload.pairs = row.pairs;
			} else if (row.type === 'short_answer') {
				if (!row.answer_key) {
					csvImportPreview[i] = { ...row, status: 'error', error: 'Kolom answer_key tidak boleh kosong untuk jawaban singkat' };
					failed++;
					continue;
				}
				payload.options = [{
					id: Math.random().toString(),
					label: 'KEY',
					text: row.answer_key.trim(),
					isCorrect: true
				}];
			}

			try {
				const res = await authStore.authFetch(getApiUrl('/api/v1/questions'), {
					method: 'POST',
					headers: { 'Content-Type': 'application/json' },
					body: JSON.stringify(payload)
				});
				if (res.ok) {
					csvImportPreview[i] = { ...row, status: 'ok' };
					succeeded++;
				} else {
					const msg = await res.text();
					csvImportPreview[i] = { ...row, status: 'error', error: msg || 'Gagal menyimpan ke server' };
					failed++;
				}
			} catch {
				csvImportPreview[i] = { ...row, status: 'error', error: 'Koneksi jaringan bermasalah' };
				failed++;
			}
			csvImportProgress = Math.round(((i + 1) / csvImportPreview.length) * 100);
		}

		await loadQuestions();
		await loadCategories();
		csvImportLoading = false;
		toast.success(`Import selesai: ${succeeded} soal berhasil, ${failed} gagal.`);
		if (failed === 0) {
			csvImportOpen = false;
			csvImportPreview = [];
			csvImportFile = null;
		}
	}
</script>

<svelte:head>
	<title>Question Bank - Examify</title>
</svelte:head>

<div class="space-y-6 w-full py-2">

	<!-- Header Banner -->
	<div class="bg-card border border-border rounded-2xl p-6 flex flex-col sm:flex-row sm:items-center justify-between gap-4 shadow-sm animate-fade-in">
		<div class="flex items-center space-x-4">
			<button 
				onclick={() => {
					if (currentCategory) {
						selectCategory(null);
					} else {
						window.history.back();
					}
				}}
				class="bg-muted hover:bg-muted/80 text-foreground p-2.5 rounded-xl border border-border transition-all cursor-pointer">
				<ChevronLeft class="h-5 w-5" />
			</button>
			<div class="space-y-0.5">
				<h1 class="text-xl font-bold text-foreground flex items-center">
					<BookOpen class="h-5.5 w-5.5 mr-2 text-primary" />
					{#if currentCategory}
						<span>Folder: {currentCategory.name}</span>
					{:else}
						<span>Question Bank</span>
					{/if}
				</h1>
				<p class="text-xs text-muted-foreground font-medium">
					{#if currentCategory}
						{currentCategory.description || 'Kelola daftar pertanyaan di dalam folder bank soal ini.'}
					{:else}
						Buat, edit, dan organisasikan bank pertanyaan berdasarkan kategori mata kuliah/pelajaran.
					{/if}
				</p>
			</div>
		</div>

		<div>
			{#if currentCategory}
				<div class="flex items-center gap-2">
					<button 
						onclick={() => { csvImportOpen = true; csvImportPreview = []; csvImportFile = null; }}
						class="bg-muted hover:bg-muted/80 text-foreground border border-border px-4 py-2.5 rounded-xl font-bold text-sm transition-all duration-300 flex items-center justify-center space-x-2 cursor-pointer">
						<FileUp class="h-4 w-4" />
						<span>Import CSV</span>
					</button>
					<button 
						onclick={openAddForm}
						class="bg-primary hover:bg-primary/95 text-primary-foreground px-5 py-2.5 rounded-xl font-bold text-sm transition-all duration-300 flex items-center justify-center space-x-2 shadow shadow-primary/20 cursor-pointer">
						<Plus class="h-4.5 w-4.5" />
						<span>Tambah Soal Baru</span>
					</button>
				</div>
			{:else}
				<button 
					onclick={openAddCategoryForm}
					class="bg-primary hover:bg-primary/95 text-primary-foreground px-5 py-2.5 rounded-xl font-bold text-sm transition-all duration-300 flex items-center justify-center space-x-2 shadow shadow-primary/20 cursor-pointer">
					<Plus class="h-4.5 w-4.5" />
					<span>Tambah Kategori Baru</span>
				</button>
			{/if}
		</div>
	</div>

	<!-- VIEW 1: CATEGORIES FOLDERS LIST -->
	{#if !currentCategory}
		<div class="bg-card border border-border rounded-2xl p-6 shadow-sm space-y-6">
			<div class="flex items-center justify-between border-b border-border pb-4">
				<span class="text-xs font-bold text-muted-foreground uppercase tracking-widest">Kategori Mata Kuliah</span>
				<span class="text-xs bg-muted border border-border px-2.5 py-0.5 rounded-full text-primary font-bold">{categories.length} Kategori</span>
			</div>

			{#if categories.length === 0}
				<div class="flex flex-col items-center justify-center py-16 text-muted-foreground text-center space-y-3">
					<FolderArchive class="h-10 w-10 text-muted-foreground/45" />
					<p class="text-sm">Belum ada kategori bank soal.</p>
					<button onclick={openAddCategoryForm} class="text-xs text-primary font-bold hover:underline">Buat Kategori Pertama Sekarang</button>
				</div>
			{:else}
				<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
					{#each categories as cat}
						<div class="bg-muted/10 hover:bg-muted/20 border border-border p-5 rounded-2xl flex flex-col justify-between space-y-4 transition-all duration-200 animate-fade-in group">
							<div class="space-y-2.5">
								<div class="flex items-center justify-between">
									<div class="p-2.5 bg-primary/10 rounded-xl text-primary group-hover:scale-110 transition-transform">
										<Folder class="h-6 w-6" />
									</div>
									
									<div class="flex items-center space-x-1.5">
										<!-- Active questions count -->
										<span class="px-2 py-0.5 rounded-full bg-muted border border-border text-xs font-extrabold uppercase tracking-wide text-foreground">
											{cat.question_count} Soal
										</span>

										<!-- Lock status badge -->
										{#if cat.is_locked}
											<span class="px-2 py-0.5 rounded-full bg-rose-500/10 text-rose-600 dark:text-rose-400 border border-rose-500/20 text-xs font-extrabold uppercase tracking-wide flex items-center space-x-1">
												<Lock class="h-2.5 w-2.5 text-rose-500" />
												<span>Terkunci</span>
											</span>
										{/if}
									</div>
								</div>

								<div class="space-y-1">
									<h3 class="text-sm font-bold text-foreground group-hover:text-primary transition-colors">{cat.name}</h3>
									<p class="text-xs text-muted-foreground leading-relaxed line-clamp-2">{cat.description || 'Tidak ada deskripsi.'}</p>
								</div>
							</div>

							<!-- Category Actions -->
							<div class="flex items-center justify-between pt-2 border-t border-border/60">
								<button 
									onclick={() => selectCategory(cat)}
									class="text-xs text-primary font-bold hover:underline flex items-center space-x-1 cursor-pointer">
									<span>Buka Soal</span>
									<ChevronLeft class="h-3 w-3 rotate-180" />
								</button>

								<div class="flex items-center space-x-1.5">
									<!-- Edit button -->
									<button 
										onclick={() => openEditCategoryForm(cat)}
										class="p-2 bg-muted hover:bg-muted/80 border border-border text-muted-foreground hover:text-foreground rounded-lg transition-colors cursor-pointer"
										title="Ubah Kategori">
										<Edit2 class="h-3.5 w-3.5" />
									</button>

									<!-- Delete button -->
									<button 
										onclick={() => promptCategoryDelete(cat)}
										disabled={cat.is_locked}
										class="p-2 bg-muted hover:bg-red-500/10 disabled:opacity-30 disabled:hover:bg-muted border border-border hover:border-red-500/30 text-muted-foreground hover:text-red-500 rounded-lg transition-colors cursor-pointer"
										title={cat.is_locked ? "Kategori tidak dapat dihapus karena soal aktif di ujian" : "Hapus Kategori"}>
										<Trash2 class="h-3.5 w-3.5" />
									</button>
								</div>
							</div>
						</div>
					{/each}
				</div>
			{/if}
		</div>
	{/if}

	<!-- VIEW 2: QUESTIONS LIST SCOPED TO CATEGORY -->
	{#if currentCategory}
		<div class="bg-card border border-border rounded-2xl p-6 shadow-sm">
			<div class="flex items-center justify-between border-b border-border pb-4 mb-4">
				<div class="flex items-center space-x-2">
					<button 
						onclick={() => selectCategory(null)}
						class="text-xs text-muted-foreground hover:text-foreground flex items-center space-x-1 cursor-pointer">
						<ChevronLeft class="h-4 w-4" />
						<span>Kembali ke Kategori</span>
					</button>
				</div>
				<span class="text-xs bg-muted border border-border px-2.5 py-0.5 rounded-full text-primary font-bold">{filteredQuestions.length} dari {questions.length} Soal</span>
			</div>

			{#if loading}
				<div class="space-y-4">
					{#each Array(3) as _}
						<div class="bg-muted/10 border border-border p-5 rounded-2xl flex flex-col md:flex-row md:items-center justify-between gap-4">
							<div class="space-y-2.5 flex-1">
								<div class="flex flex-wrap gap-2">
									<Skeleton class="h-4 w-16" />
									<Skeleton class="h-4 w-20" />
									<Skeleton class="h-4 w-24" />
								</div>
								<Skeleton class="h-4 w-3/4" />
								<Skeleton class="h-4 w-1/2" />
								<div class="flex gap-1 mt-2">
									<Skeleton class="h-4 w-12" />
									<Skeleton class="h-4 w-12" />
								</div>
							</div>
							<div class="flex gap-2">
								<Skeleton class="h-8 w-8" />
								<Skeleton class="h-8 w-8" />
								<Skeleton class="h-8 w-8" />
							</div>
						</div>
					{/each}
				</div>
			{:else if questions.length === 0}
				<div class="flex flex-col items-center justify-center py-16 text-muted-foreground text-center space-y-3">
					<HelpCircle class="h-10 w-10 text-muted-foreground/45" />
					<p class="text-sm">Belum ada soal dalam folder ini.</p>
					<button onclick={openAddForm} class="text-xs text-primary font-bold hover:underline">Buat Soal Pertama Sekarang</button>
				</div>
			{:else}
				<!-- Search & Filter Bar -->
				<div class="grid grid-cols-1 md:grid-cols-12 gap-4 mb-6 pb-4 border-b border-border">
					<!-- Search Box -->
					<div class="md:col-span-6 relative">
						<Search class="absolute left-3.5 top-3.5 h-4 w-4 text-muted-foreground" />
						<input 
							type="text" 
							bind:value={searchQuery}
							placeholder="Cari konten soal, penjelasan, atau tag..."
							class="w-full pl-10 pr-4 py-2.5 bg-muted border border-border rounded-xl text-foreground text-xs focus:outline-none focus:border-primary transition-all"
						/>
					</div>

					<!-- Type Filter -->
					<div class="md:col-span-3">
						<select 
							bind:value={selectedType}
							class="w-full px-3.5 py-2.5 bg-muted border border-border rounded-xl text-foreground text-xs focus:outline-none focus:border-primary transition-all">
							<option value="all">Semua Tipe Soal</option>
							<option value="multiple_choice">Objektif (Pilihan Ganda)</option>
							<option value="matching">Menjodohkan (Matching)</option>
							<option value="essay">Uraian / Esai</option>
						</select>
					</div>

					<!-- Tag Filter -->
					<div class="md:col-span-3">
						<select 
							bind:value={selectedTag}
							class="w-full px-3.5 py-2.5 bg-muted border border-border rounded-xl text-foreground text-xs focus:outline-none focus:border-primary transition-all">
							<option value="all">Semua Tag</option>
							{#each allTags.filter(t => t !== 'all') as tag}
								<option value={tag}>Tag: {tag}</option>
							{/each}
						</select>
					</div>
				</div>

				{#if filteredQuestions.length === 0}
					<div class="flex flex-col items-center justify-center py-16 text-muted-foreground text-center space-y-2.5">
						<Search class="h-10 w-10 text-muted-foreground/45" />
						<p class="text-sm">Tidak ada soal yang cocok dengan filter pencarian.</p>
						<button onclick={() => { searchQuery = ''; selectedType = 'all'; selectedTag = 'all'; }} class="text-xs text-primary font-bold hover:underline">Reset Semua Filter</button>
					</div>
				{:else}
					<div class="space-y-4">
						{#each filteredQuestions.slice((questionPage - 1) * 25, questionPage * 25) as question, pageIndex (question.id)}
							{@const index = (questionPage - 1) * 25 + pageIndex}
							<div class="bg-muted/10 hover:bg-muted/30 border border-border p-5 rounded-2xl flex flex-col md:flex-row md:items-center justify-between gap-4 transition-all duration-200 animate-fade-in">
								<div class="space-y-2.5 min-w-0 flex-1">
									<div class="flex flex-wrap items-center gap-2">
										<span class="text-xs font-bold text-muted-foreground uppercase tracking-wide">SOAL #{index + 1}</span>
										
										<!-- Question Type Badge -->
										<span class="px-2 py-0.5 rounded text-xs font-extrabold uppercase tracking-widest border
											{question.type === 'multiple_choice' ? 'bg-primary/10 text-primary border-primary/20' : ''}
											{question.type === 'matching' ? 'bg-fuchsia-500/10 text-fuchsia-600 dark:text-fuchsia-400 border-fuchsia-500/20' : ''}
											{question.type === 'essay' ? 'bg-amber-500/10 text-amber-600 dark:text-amber-400 border-amber-500/20' : ''}
										">
											{question.type === 'multiple_choice' ? 'Objektif' : question.type === 'matching' ? 'Menjodohkan' : 'Esai'}
										</span>
										
										<span class="text-xs text-muted-foreground font-semibold">• Bobot: {question.points} Poin</span>
										
										<!-- Exam usage Badge -->
										<span class="px-2.5 py-0.5 rounded-full text-xs font-extrabold uppercase tracking-widest border
											{question.exam_count && question.exam_count > 0
												? 'bg-blue-500/10 text-blue-600 dark:text-blue-400 border-blue-500/20' 
												: 'bg-muted text-muted-foreground border-border'}">
											Dipakai di {question.exam_count || 0} Ujian
										</span>

										<!-- Locked Badge -->
										{#if question.is_locked}
											<span class="px-2.5 py-0.5 rounded-full text-xs font-extrabold uppercase tracking-widest border bg-rose-500/10 text-rose-600 dark:text-rose-400 border-rose-500/20 flex items-center space-x-1">
												<ShieldAlert class="h-3 w-3 text-rose-500" />
												<span>Terkunci</span>
											</span>
										{/if}
									</div>

									<!-- Question HTML render snippet -->
									<div class="html-content prose prose-sm max-w-none text-foreground leading-normal text-xs pr-4 line-clamp-2">
										{@html question.content}
									</div>

									<!-- Tags Badges list -->
									{#if question.tags && question.tags.length > 0}
										<div class="flex flex-wrap items-center gap-1.5 pt-0.5">
											{#each question.tags as tag}
												<span class="flex items-center space-x-1 px-2 py-0.5 rounded-lg bg-secondary text-secondary-foreground border border-border text-xs font-semibold">
													<Tag class="h-2.5 w-2.5 text-muted-foreground" />
													<span>{tag}</span>
												</span>
											{/each}
										</div>
									{/if}

									<!-- Display items counts -->
									{#if question.type === 'multiple_choice' && question.options}
										<div class="flex items-center space-x-1.5 text-xs text-muted-foreground pt-1">
											<span class="font-semibold text-muted-foreground">Opsi Terpasang:</span>
											{#each question.options as opt}
												<span class="px-1.5 py-0.5 rounded bg-muted border border-border {opt.isCorrect ? 'border-emerald-500/40 text-emerald-600 dark:text-emerald-400' : ''}">
													{opt.label}
												</span>
											{/each}
										</div>
									{:else if question.type === 'matching' && question.pairs}
										<span class="text-xs text-primary bg-primary/10 border border-primary/20 px-2 py-0.5 rounded-full font-medium inline-block pt-1">
											Terintegrasi: {question.pairs.length} Pasangan Drag & Drop
										</span>
									{/if}
								</div>

								<!-- Actions buttons -->
								<div class="flex items-center space-x-2 shrink-0 md:border-l md:border-border md:pl-5">
									<!-- Clone Button -->
									<button 
										onclick={() => handleClone(question)}
										class="bg-muted hover:bg-muted/80 text-foreground p-2.5 rounded-xl border border-border transition-all cursor-pointer"
										title="Duplikasi (Clone)">
										<Copy class="h-4 w-4 text-emerald-600 dark:text-emerald-400" />
									</button>
									
									<!-- Edit Button -->
									<button 
										onclick={() => openEditForm(question)}
										class="bg-muted hover:bg-muted/80 text-foreground p-2.5 rounded-xl border border-border transition-all cursor-pointer"
										title={question.is_locked ? "Lihat Detail (Terkunci)" : "Ubah (Edit)"}>
										{#if question.is_locked}
											<Info class="h-4 w-4 text-amber-600" />
										{:else}
											<Edit2 class="h-4 w-4 text-primary" />
										{/if}
									</button>
									
									<!-- Delete Button -->
									<button 
										onclick={() => promptQuestionDelete(question.id)}
										disabled={question.is_locked}
										class="bg-muted hover:bg-red-500/10 disabled:opacity-30 disabled:hover:bg-muted text-foreground p-2.5 rounded-xl border border-border hover:border-red-500/30 transition-all cursor-pointer"
										title={question.is_locked ? "Tidak dapat diarsipkan karena aktif di ujian" : "Arsipkan Soal (Soft-Delete)"}>
										<Trash2 class="h-4 w-4 text-red-500" />
									</button>
								</div>
							</div>
						{/each}
						<Pager total={filteredQuestions.length} bind:page={questionPage} />
					</div>
				{/if}
			{/if}
		</div>
	{/if}

	<!-- Modal Form Layer (Create/Edit Drawer overlay) -->
	{#if formOpen}
		<div class="fixed inset-0 bg-black/60 backdrop-blur-sm z-50 flex items-center justify-center p-4">
			<div class="bg-background border border-border rounded-3xl w-full max-w-4xl max-h-[90vh] overflow-hidden flex flex-col shadow-2xl animate-scale-in">
				
				<!-- Form Header -->
				<div class="p-6 border-b border-border bg-card/50 flex items-center justify-between">
					<div class="flex items-center space-x-3">
						<div class="bg-primary/10 p-2 rounded-xl text-primary">
							{#if formLocked}
								<Lock class="h-5 w-5 text-rose-500" />
							{:else}
								<Sparkles class="h-5 w-5" />
							{/if}
						</div>
						<h2 class="text-md font-bold text-foreground">
							{formLocked ? 'Detail Soal (Terkunci)' : isEditing ? 'Ubah Deskripsi Soal' : 'Buat Item Soal Ujian Baru'}
						</h2>
					</div>
					<button 
						onclick={() => formOpen = false}
						class="text-muted-foreground hover:text-foreground p-2 rounded-xl hover:bg-muted transition-all cursor-pointer">
						<X class="h-5 w-5" />
					</button>
				</div>

				<!-- Form Fields Viewport -->
				<form onsubmit={handleSubmit} class="flex-grow overflow-y-auto p-6 space-y-6">
					
					<!-- Warning notice if form is locked -->
					{#if formLocked}
						<div class="flex items-start space-x-3 p-4 bg-rose-500/10 dark:bg-rose-950/40 border border-rose-500/20 dark:border-rose-900/40 text-rose-600 dark:text-rose-400 rounded-2xl animate-fade-in">
							<ShieldAlert class="h-5 w-5 shrink-0 mt-0.5" />
							<div class="space-y-1">
								<p class="text-xs font-bold">Soal Terkunci (Read-Only)</p>
								<p class="text-xs text-rose-600/90 dark:text-rose-400/90 leading-normal font-medium">
									Soal ini sudah digunakan pada ujian yang telah dipublikasikan atau selesai. Untuk menjaga integritas data ujian, perubahan isi soal tidak diizinkan. Silakan gunakan tombol <strong>Clone</strong> untuk menduplikasi soal ini jika ingin membuat versi baru.
								</p>
							</div>
						</div>
					{/if}

					<!-- Type, Points, Category, Tags Grid -->
					<div class="grid grid-cols-1 md:grid-cols-2 gap-5">
						
						<!-- Question Type selection -->
						<div class="space-y-2">
							<label for="formType" class="block text-xs font-bold text-muted-foreground uppercase tracking-wide">Tipe Pertanyaan</label>
							<select 
								id="formType"
								bind:value={formType}
								disabled={formLocked}
								class="block w-full px-3.5 py-3 bg-muted disabled:opacity-50 disabled:cursor-not-allowed border border-border rounded-xl text-foreground text-xs focus:outline-none focus:border-primary transition-all">
								<option value="multiple_choice">Objektif (Pilihan Ganda A-E)</option>
								<option value="matching">Menjodohkan (Matching DND)</option>
								<option value="essay">Uraian / Esai Bebas</option>
								<option value="short_answer">Jawaban Singkat (Auto-Grade)</option>
							</select>
						</div>

						<!-- Points score -->
						<div class="space-y-2">
							<label for="formPoints" class="block text-xs font-bold text-muted-foreground uppercase tracking-wide">Bobot Skor Poin</label>
							<input 
								type="number"
								id="formPoints"
								bind:value={formPoints}
								min="1"
								max="100"
								required
								disabled={formLocked}
								class="block w-full px-3.5 py-2.5 bg-muted disabled:opacity-50 disabled:cursor-not-allowed border border-border rounded-xl text-foreground text-xs focus:outline-none focus:border-primary transition-all"
							/>
						</div>

						<!-- Category Selector -->
						<div class="space-y-2">
							<label for="formCategoryId" class="block text-xs font-bold text-muted-foreground uppercase tracking-wide">Kategori Bank Soal</label>
							<select 
								id="formCategoryId"
								bind:value={formCategoryId}
								disabled={formLocked}
								class="block w-full px-3.5 py-3 bg-muted disabled:opacity-50 disabled:cursor-not-allowed border border-border rounded-xl text-foreground text-xs focus:outline-none focus:border-primary transition-all">
								<option value={null}>Tanpa Kategori</option>
								{#each categories as cat}
									<option value={cat.id}>{cat.name}</option>
								{/each}
							</select>
						</div>

						<!-- Tags input -->
						<div class="space-y-2">
							<label for="formTagsString" class="block text-xs font-bold text-muted-foreground uppercase tracking-wide">Tag Kategori (pisahkan dengan koma)</label>
							<input 
								type="text"
								id="formTagsString"
								bind:value={formTagsString}
								disabled={formLocked}
								placeholder="misal: matematika, aljabar, sbmptn"
								class="block w-full px-3.5 py-2.5 bg-muted disabled:opacity-50 disabled:cursor-not-allowed border border-border rounded-xl text-foreground text-xs focus:outline-none focus:border-primary transition-all"
							/>
						</div>

						<!-- Short Answer key input (Feature 6a) -->
						{#if formType === 'short_answer'}
							<div class="space-y-2">
								<label for="formAnswerKey" class="block text-xs font-bold text-muted-foreground uppercase tracking-wide">Kunci Jawaban Singkat</label>
								<input
									type="text"
									id="formAnswerKey"
									bind:value={formAnswerKey}
									disabled={formLocked}
									placeholder="Masukkan jawaban yang benar (case-insensitive)"
									class="block w-full px-3.5 py-2.5 bg-muted disabled:opacity-50 disabled:cursor-not-allowed border border-primary/40 rounded-xl text-foreground text-xs focus:outline-none focus:border-primary transition-all"
								/>
								<p class="text-xs text-muted-foreground">💡 Jawaban siswa akan dicocokkan secara case-insensitive. Sistem otomatis memberi nilai penuh jika cocok.</p>
							</div>
						{/if}

					</div>

					<!-- Explanation label -->
					<div class="space-y-2">
						<label for="formExplanation" class="block text-xs font-bold text-muted-foreground uppercase tracking-wide">Kunci Penjelasan</label>
						<input 
							type="text"
							id="formExplanation"
							bind:value={formExplanation}
							disabled={formLocked}
							placeholder="Feedback pembahasan..."
							class="block w-full px-3.5 py-2.5 bg-muted disabled:opacity-50 disabled:cursor-not-allowed border border-border rounded-xl text-foreground text-xs focus:outline-none focus:border-primary transition-all"
						/>
					</div>

					<!-- Rich text editor wrapper -->
					<div class="space-y-2">
						<span class="block text-xs font-bold text-muted-foreground uppercase tracking-wide">Isi Konten Soal (Rich Text & HTML Editor)</span>
						<TiptapEditor content={formContent} onUpdate={html => formContent = html} disabled={formLocked} />
					</div>

					<!-- Question Types Specific Layouts -->
					
					<!-- TYPE: OBJECTIVE A-E OPTIONS -->
					{#if formType === 'multiple_choice'}
						<div class="space-y-4 border-t border-border pt-5">
							<div class="flex items-center space-x-1.5 text-xs font-bold text-muted-foreground uppercase tracking-wide">
								<span>Konfigurasi Opsi Pilihan Ganda (A - E)</span>
							</div>

							<div class="space-y-3.5">
								{#each formOptions as opt, i}
									<div class="flex items-center space-x-4 bg-muted/20 p-3 rounded-xl border border-border">
										<!-- Label (A, B, C...) -->
										<span class="w-7 h-7 bg-muted border border-border text-foreground rounded-lg text-xs font-bold flex items-center justify-center shrink-0">
											{opt.label}
										</span>
										
										<!-- Input text option -->
										<input 
											type="text"
											bind:value={opt.text}
											disabled={formLocked}
											placeholder="Tuliskan jawaban untuk opsi {opt.label}..."
											class="flex-1 px-3.5 py-2 bg-background disabled:opacity-50 disabled:cursor-not-allowed border border-border rounded-lg text-foreground text-xs focus:outline-none focus:border-primary transition-all"
										/>

										<!-- Correct answer check -->
										<label class="flex items-center space-x-1.5 cursor-pointer shrink-0 select-none {formLocked ? 'pointer-events-none opacity-50' : ''}">
											<input 
												type="checkbox"
												bind:checked={opt.isCorrect}
												disabled={formLocked}
												class="accent-emerald-500 rounded bg-background border-border text-emerald-600"
											/>
											<span class="text-xs uppercase font-bold tracking-wider text-muted-foreground">Correct</span>
										</label>
									</div>
								{/each}
							</div>
						</div>
					{/if}

					<!-- TYPE: MATCHING PAIRS EDITOR -->
					{#if formType === 'matching'}
						<div class="space-y-4 border-t border-border pt-5">
							<div class="flex items-center justify-between border-b border-border pb-2">
								<span class="text-xs font-bold text-muted-foreground uppercase tracking-wide">Pasangan Menjodohkan (Matching Pairs)</span>
								
								{#if !formLocked}
									<button 
										type="button"
										onclick={addPairRow}
										class="px-3 py-1 bg-primary hover:bg-primary/95 rounded-lg text-xs font-bold text-primary-foreground transition-all cursor-pointer">
										+ Baris Pasangan
									</button>
								{/if}
							</div>

							<div class="space-y-3">
								{#each formPairs as pair, i}
									<div class="flex items-center space-x-4 bg-muted/20 p-3 rounded-xl border border-border">
										<span class="text-xs text-muted-foreground font-bold w-5">#{i+1}</span>
										
										<!-- Left Card Input -->
										<div class="flex-1 space-y-1">
											<input 
												type="text"
												bind:value={pair.leftText}
												disabled={formLocked}
												placeholder="Item Kiri (Pertanyaan)..."
												class="w-full px-3.5 py-2 bg-background disabled:opacity-50 disabled:cursor-not-allowed border border-border rounded-lg text-foreground text-xs focus:outline-none focus:border-primary transition-all"
											/>
										</div>

										<!-- Match connection indicator -->
										<span class="text-primary font-bold font-mono">===</span>

										<!-- Right Card Input -->
										<div class="flex-1 space-y-1">
											<input 
												type="text"
												bind:value={pair.rightText}
												disabled={formLocked}
												placeholder="Item Kanan (Pasangan)..."
												class="w-full px-3.5 py-2 bg-background disabled:opacity-50 disabled:cursor-not-allowed border border-border rounded-lg text-foreground text-xs focus:outline-none focus:border-primary transition-all"
											/>
										</div>

										<!-- Delete Row -->
										{#if !formLocked}
											<button 
												type="button"
												onclick={() => removePairRow(i)}
												disabled={formPairs.length === 1}
												class="text-muted-foreground hover:text-red-500 disabled:opacity-30 p-1 rounded-lg transition-colors cursor-pointer shrink-0">
												<X class="h-4 w-4" />
											</button>
										{/if}
									</div>
								{/each}
							</div>
						</div>
					{/if}

				</form>

				<!-- Form Actions Footer -->
				<div class="p-6 border-t border-border bg-card/50 flex items-center justify-end space-x-3">
					{#if formLocked}
						<button 
							type="button" 
							onclick={() => formOpen = false}
							class="px-5 py-2.5 bg-muted hover:bg-muted/80 text-foreground rounded-xl text-xs font-bold transition-all cursor-pointer">
							Tutup
						</button>
					{:else}
						<button 
							type="button" 
							onclick={() => formOpen = false}
							class="px-5 py-2.5 bg-muted border border-border hover:bg-muted/80 text-foreground rounded-xl text-xs font-bold transition-all cursor-pointer">
							Batal
						</button>
						<button 
							type="button"
							onclick={handleSubmit}
							class="px-5 py-2.5 bg-primary hover:bg-primary/95 text-primary-foreground rounded-xl text-xs font-bold transition-all flex items-center space-x-1.5 cursor-pointer animate-pulse-slow">
							<Save class="h-4 w-4" />
							<span>Simpan Soal</span>
						</button>
					{/if}
				</div>

			</div>
		</div>
	{/if}

	<!-- Modal Category Form Overlay -->
	{#if categoryFormOpen}
		<div class="fixed inset-0 bg-black/60 backdrop-blur-sm z-50 flex items-center justify-center p-4">
			<div class="bg-background border border-border rounded-3xl w-full max-w-lg overflow-hidden flex flex-col shadow-2xl animate-scale-in">
				
				<!-- Header -->
				<div class="p-6 border-b border-border bg-card/50 flex items-center justify-between">
					<div class="flex items-center space-x-3">
						<div class="bg-primary/10 p-2 rounded-xl text-primary">
							<Folder class="h-5 w-5" />
						</div>
						<h2 class="text-md font-bold text-foreground">
							{categoryFormEditing ? 'Ubah Kategori Bank Soal' : 'Tambah Kategori Bank Soal Baru'}
						</h2>
					</div>
					<button 
						onclick={() => categoryFormOpen = false}
						class="text-muted-foreground hover:text-foreground p-2 rounded-xl hover:bg-muted transition-all cursor-pointer">
						<X class="h-5 w-5" />
					</button>
				</div>

				<!-- Form body -->
				<form onsubmit={handleCategorySubmit} class="p-6 space-y-4">
					<div class="space-y-2">
						<label for="catName" class="block text-xs font-bold text-muted-foreground uppercase tracking-wide">Nama Kategori / Mata Kuliah</label>
						<input 
							type="text"
							id="catName"
							bind:value={categoryFormName}
							placeholder="misal: Matematika (MTK), Bahasa Inggris..."
							required
							class="block w-full px-3.5 py-2.5 bg-muted border border-border rounded-xl text-foreground text-xs focus:outline-none focus:border-primary transition-all"
						/>
					</div>

					<div class="space-y-2">
						<label for="catDesc" class="block text-xs font-bold text-muted-foreground uppercase tracking-wide">Deskripsi Kategori</label>
						<textarea 
							id="catDesc"
							bind:value={categoryFormDescription}
							placeholder="Tuliskan keterangan/penjelasan singkat tentang bank soal ini..."
							rows="3"
							class="block w-full px-3.5 py-2.5 bg-muted border border-border rounded-xl text-foreground text-xs focus:outline-none focus:border-primary transition-all"
						></textarea>
					</div>

					<!-- Actions -->
					<div class="pt-4 flex items-center justify-end space-x-3 border-t border-border/60">
						<button 
							type="button"
							onclick={() => categoryFormOpen = false}
							class="px-4 py-2 bg-muted hover:bg-muted/80 text-foreground rounded-xl text-xs font-bold transition-all cursor-pointer">
							Batal
						</button>
						<button 
							type="submit"
							class="px-4 py-2 bg-primary hover:bg-primary/95 text-primary-foreground rounded-xl text-xs font-bold transition-all flex items-center space-x-1.5 cursor-pointer">
							<Save class="h-4 w-4" />
							<span>Simpan Kategori</span>
						</button>
					</div>
				</form>
			</div>
		</div>
	{/if}

	<!-- AlertDialogs -->
	<AlertDialog.Root bind:open={deleteCategoryDialogOpen}>
		<AlertDialog.Content>
			<AlertDialog.Header>
				<AlertDialog.Title>Hapus Kategori</AlertDialog.Title>
				<AlertDialog.Description>
					Apakah Anda yakin ingin menghapus kategori "{categoryToDelete?.name}"? Semua soal di dalam kategori ini juga akan diarsipkan.
				</AlertDialog.Description>
			</AlertDialog.Header>
			<AlertDialog.Footer>
				<AlertDialog.Cancel onclick={() => deleteCategoryDialogOpen = false}>Batal</AlertDialog.Cancel>
				<AlertDialog.Action onclick={confirmCategoryDelete} class="bg-red-600 hover:bg-red-700 text-white">Hapus</AlertDialog.Action>
			</AlertDialog.Footer>
		</AlertDialog.Content>
	</AlertDialog.Root>

	<AlertDialog.Root bind:open={deleteQuestionDialogOpen}>
		<AlertDialog.Content>
			<AlertDialog.Header>
				<AlertDialog.Title>Arsipkan Soal</AlertDialog.Title>
				<AlertDialog.Description>
					Apakah Anda yakin ingin mengarsipkan (soft-delete) soal ini dari bank soal?
				</AlertDialog.Description>
			</AlertDialog.Header>
			<AlertDialog.Footer>
				<AlertDialog.Cancel onclick={() => deleteQuestionDialogOpen = false}>Batal</AlertDialog.Cancel>
				<AlertDialog.Action onclick={confirmQuestionDelete} class="bg-red-600 hover:bg-red-700 text-white">Arsipkan</AlertDialog.Action>
			</AlertDialog.Footer>
		</AlertDialog.Content>
	</AlertDialog.Root>

	<!-- Feature 7: CSV Import Modal -->
	{#if csvImportOpen}
		<div class="fixed inset-0 bg-black/60 backdrop-blur-sm z-50 flex items-center justify-center p-4" role="dialog" aria-modal="true" aria-label="Import soal dari CSV" tabindex="-1" onclick={(e) => { if (e.target === e.currentTarget) csvImportOpen = false; }} onkeydown={(e) => { if (e.key === 'Escape') csvImportOpen = false; }}>
			<div class="bg-background border border-border rounded-3xl w-full max-w-3xl max-h-[90vh] flex flex-col shadow-2xl animate-scale-in">
				<!-- Modal Header -->
				<div class="p-6 border-b border-border flex items-center justify-between">
					<div class="flex items-center gap-3">
						<div class="bg-primary/10 p-2.5 rounded-xl text-primary"><FileUp class="h-6 w-6" /></div>
						<div>
							<h2 class="text-base font-bold text-foreground">Import Soal dari File CSV</h2>
							<p class="text-xs text-muted-foreground">Satu file CSV dapat memuat sekaligus ke-4 jenis soal.</p>
						</div>
					</div>
					<div class="flex items-center gap-2">
						<button 
							type="button"
							onclick={downloadCsvTemplate}
							class="flex items-center gap-1.5 px-3 py-1.5 bg-primary/10 hover:bg-primary/20 text-primary border border-primary/20 rounded-xl text-xs font-bold transition-all cursor-pointer">
							<Download class="h-3.5 w-3.5" />
							<span>Unduh Template CSV</span>
						</button>
						<button onclick={() => { csvImportOpen = false; }} class="text-muted-foreground hover:text-foreground p-1.5 rounded-lg hover:bg-muted transition-all cursor-pointer">
							<X class="h-4 w-4" />
						</button>
					</div>
				</div>

				<div class="p-6 overflow-y-auto space-y-5 flex-1">
					<!-- Format Guide Cards -->
					<div class="bg-muted/30 border border-border rounded-2xl p-4 space-y-3">
						<div class="flex items-center justify-between">
							<span class="font-bold text-foreground text-xs flex items-center gap-1.5">
								<span>📋 Panduan Kolom Header CSV</span>
							</span>
							<span class="text-xs bg-primary/10 text-primary border border-primary/20 px-2 py-0.5 rounded-full font-semibold">Mendukung 4 Jenis Soal</span>
						</div>

						<div class="grid grid-cols-1 md:grid-cols-2 gap-2 text-xs">
							<div class="bg-background p-2.5 rounded-xl border border-border space-y-1">
								<span class="font-bold text-primary flex items-center gap-1">
									<span class="w-2 h-2 rounded-full bg-primary"></span>
									<span>Pilihan Ganda (multiple_choice)</span>
								</span>
								<p class="text-muted-foreground text-xs">Isi kolom: <code>option_a</code> s/d <code>option_e</code> & <code>correct_option</code> (A/B/C/D/E).</p>
							</div>

							<div class="bg-background p-2.5 rounded-xl border border-border space-y-1">
								<span class="font-bold text-emerald-600 dark:text-emerald-400 flex items-center gap-1">
									<span class="w-2 h-2 rounded-full bg-emerald-500"></span>
									<span>Jawaban Singkat (short_answer)</span>
								</span>
								<p class="text-muted-foreground text-xs">Isi kolom: <code>answer_key</code> (teks kunci jawaban pencocokan otomatis).</p>
							</div>

							<div class="bg-background p-2.5 rounded-xl border border-border space-y-1">
								<span class="font-bold text-amber-600 dark:text-amber-400 flex items-center gap-1">
									<span class="w-2 h-2 rounded-full bg-amber-500"></span>
									<span>Uraian / Esai (essay)</span>
								</span>
								<p class="text-muted-foreground text-xs">Cukup isi <code>content</code>, <code>points</code>, dan <code>explanation</code>.</p>
							</div>

							<div class="bg-background p-2.5 rounded-xl border border-border space-y-1">
								<span class="font-bold text-fuchsia-600 dark:text-fuchsia-400 flex items-center gap-1">
									<span class="w-2 h-2 rounded-full bg-fuchsia-500"></span>
									<span>Menjodohkan (matching)</span>
								</span>
								<p class="text-muted-foreground text-xs">Isi kolom: <code>pairs</code> dengan format: <code>Kiri 1|Kanan 1;Kiri 2|Kanan 2</code></p>
							</div>
						</div>
					</div>

					<!-- File Input Drag-and-Drop Area -->
					<div class="space-y-2">
						<span class="block text-xs font-bold text-muted-foreground uppercase tracking-wide">Pilih File CSV Anda</span>
						<label class="flex flex-col items-center justify-center border-2 border-dashed border-border hover:border-primary/50 rounded-2xl p-6 cursor-pointer bg-muted/10 hover:bg-muted/30 transition-all">
							<Upload class="h-8 w-8 text-primary/60 mb-2" />
							<span class="text-xs text-foreground font-bold">{csvImportFile ? csvImportFile.name : 'Klik atau seret file CSV ke sini'}</span>
							<span class="text-xs text-muted-foreground mt-0.5">Mendukung format UTF-8 CSV</span>
							<input type="file" accept=".csv,text/csv" class="hidden" onchange={handleCSVFileChange} />
						</label>
					</div>

					<!-- Preview -->
					{#if csvImportPreview.length > 0}
						<div class="space-y-2.5">
							<div class="flex items-center justify-between border-b border-border pb-2">
								<p class="text-xs font-bold text-foreground flex items-center gap-2">
									<span>Pratinjau Hasil Parsing:</span>
									<span class="bg-primary/15 text-primary text-xs px-2 py-0.5 rounded-full">{csvImportPreview.length} Soal Terdeteksi</span>
								</p>
								{#if csvImportLoading}
									<div class="flex items-center gap-2 text-xs text-muted-foreground">
										<div class="h-2 w-32 bg-muted rounded-full overflow-hidden">
											<div class="h-full bg-primary rounded-full transition-all" style="width: {csvImportProgress}%"></div>
										</div>
										<span class="font-mono">{csvImportProgress}%</span>
									</div>
								{/if}
							</div>
							<div class="max-h-60 overflow-y-auto space-y-2 pr-1">
								{#each csvImportPreview as row, i}
									<div class="flex items-start gap-3 p-3 rounded-xl border text-xs transition-colors
										{row.status === 'ok' ? 'bg-emerald-500/5 border-emerald-500/30' : row.status === 'error' ? 'bg-rose-500/5 border-rose-500/30' : 'bg-card border-border'}">
										<span class="shrink-0 w-6 h-6 rounded-full flex items-center justify-center font-bold text-xs
											{row.status === 'ok' ? 'bg-emerald-500 text-white' : row.status === 'error' ? 'bg-rose-500 text-white' : 'bg-muted text-muted-foreground'}">
											{row.status === 'ok' ? '✓' : row.status === 'error' ? '✗' : i + 1}
										</span>
										<div class="flex-1 min-w-0 space-y-1">
											<div class="flex flex-wrap items-center gap-1.5">
												<span class="px-2 py-0.5 rounded text-xs font-extrabold uppercase tracking-wider border
													{row.type === 'multiple_choice' ? 'bg-primary/10 text-primary border-primary/20' : ''}
													{row.type === 'matching' ? 'bg-fuchsia-500/10 text-fuchsia-600 dark:text-fuchsia-400 border-fuchsia-500/20' : ''}
													{row.type === 'short_answer' ? 'bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 border-emerald-500/20' : ''}
													{row.type === 'essay' ? 'bg-amber-500/10 text-amber-600 dark:text-amber-400 border-amber-500/20' : ''}">
													{row.type === 'multiple_choice' ? 'Pilihan Ganda' : row.type === 'matching' ? 'Menjodohkan' : row.type === 'short_answer' ? 'Jawaban Singkat' : 'Esai'}
												</span>
												<span class="text-xs text-muted-foreground font-semibold">• {row.points} poin</span>
												{#if row.summary}
													<span class="text-xs bg-muted px-2 py-0.5 rounded border border-border text-foreground font-medium">• {row.summary}</span>
												{/if}
											</div>
											<div class="html-content text-foreground text-xs line-clamp-2 leading-relaxed">
												{row.content}
											</div>
											{#if row.error}
												<p class="text-rose-500 text-xs font-semibold flex items-center gap-1">
													<span>⚠ {row.error}</span>
												</p>
											{/if}
										</div>
									</div>
								{/each}
							</div>
						</div>
					{/if}
				</div>

				<!-- Modal Footer -->
				<div class="p-6 border-t border-border flex items-center justify-between">
					<span class="text-xs text-muted-foreground">
						{#if currentCategory}
							Kategori Target: <strong class="text-foreground">{currentCategory.name}</strong>
						{:else}
							Target: <span class="italic text-muted-foreground">Folder Aktif</span>
						{/if}
					</span>
					<div class="flex items-center gap-3">
						<button
							onclick={() => { csvImportOpen = false; csvImportPreview = []; csvImportFile = null; }}
							disabled={csvImportLoading}
							class="px-4 py-2 bg-muted hover:bg-muted/80 text-foreground text-xs font-bold rounded-xl transition-all cursor-pointer disabled:opacity-50">
							Batal
						</button>
						<button
							onclick={importCSVQuestions}
							disabled={csvImportLoading || csvImportPreview.length === 0}
							class="flex items-center gap-2 px-6 py-2 bg-primary hover:bg-primary/90 text-primary-foreground text-xs font-bold rounded-xl transition-all cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed shadow-sm">
							<Upload class="h-3.5 w-3.5" />
							<span>{csvImportLoading ? `Mengimport... ${csvImportProgress}%` : `Import ${csvImportPreview.length} Soal`}</span>
						</button>
					</div>
				</div>
			</div>
		</div>
	{/if}
</div>

<style>
	@keyframes scaleIn {
		from {
			transform: scale(0.95);
			opacity: 0;
		}
		to {
			transform: scale(1);
			opacity: 1;
		}
	}
	.animate-scale-in {
		animation: scaleIn 0.3s cubic-bezier(0.16, 1, 0.3, 1) forwards;
	}
</style>
