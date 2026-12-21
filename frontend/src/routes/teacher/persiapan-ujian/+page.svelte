<script lang="ts">
	let studentPage = $state(1);
	let examPage = $state(1);
	import Pager from '#lib/components/Pager.svelte';
	import { onMount } from 'svelte';
	import { authStore, exportToExcel } from '#lib';
	import { getApiUrl } from '#lib/config.js';
	import { apiError, toLocalInput, copyText, parseStored } from '#lib/utils.js';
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
		Users,
		CheckCircle2,
		Lock,
		FileSpreadsheet,
		Upload,
		Search,
		ArrowRight,
		Clock,
		Award,
		Shuffle,
		ShieldCheck,
		Send,
		Key,
		RotateCcw,
		ShieldAlert,
		Download,
		PenLine,
		Copy,
		RefreshCw,
		CheckSquare,
		ArrowLeftRight,
		FileText
	} from 'lucide-svelte';

	// Structures
	type Question = {
		id: string;
		type: string;
		content: string;
		points: number;
		category_id?: string;
	};

	type Student = {
		id: string;
		email: string;
		name: string;
	};

	type Exam = {
		id: string;
		title: string;
		description: string;
		duration: number;
		passing_score: number;
		max_grade?: number;
		shuffle: boolean;
		shuffle_options: boolean;
		show_score: boolean;
		show_explanation: boolean;
		lockdown: boolean;
		is_published: boolean;
		results_published?: boolean;
		token?: string;
		questions: { question_id: string; points: number | null }[]; 
		participants: string[]; 
		start_time?: string;
		end_time?: string;
		max_attempts?: number;
		show_result_after?: string;
		result_visibility?: string;
		created_by?: string;
		created_at?: string;
	};

	function getGroupedQuestions(questions: any[]) {
		const qList = questions || [];
		const mc = qList.filter((q: any) => q.type === 'multiple_choice');
		const match = qList.filter((q: any) => q.type === 'matching');
		const essay = qList.filter((q: any) => q.type === 'essay' || q.type === 'short_answer');
		return {
			mc,
			match,
			essay,
			mcEarned: mc.reduce((s: number, q: any) => s + (q.student_score || 0), 0),
			mcTotal: mc.reduce((s: number, q: any) => s + (q.points || 0), 0),
			matchEarned: match.reduce((s: number, q: any) => s + (q.student_score || 0), 0),
			matchTotal: match.reduce((s: number, q: any) => s + (q.points || 0), 0),
			essayEarned: essay.reduce((s: number, q: any) => s + (q.student_score || 0), 0),
			essayTotal: essay.reduce((s: number, q: any) => s + (q.points || 0), 0),
			ungradedEssays: essay.filter((q: any) => q.student_score == null).length
		};
	}

	// Local State Runes (Svelte 5)
	let exams = $state<Exam[]>([]);
	type Category = {
		id: string;
		name: string;
		description: string;
		question_count: number;
		is_locked: boolean;
	};

	let categories = $state<Category[]>([]);
	let expandedCategories = $state(new Set<string>());

	let questions = $state<Question[]>([]);
	let students = $state<Student[]>([]);
	let loading = $state(true);
	let modalOpen = $state(false);
	let isEditing = $state(false);

	// Grading & Detailed view state
	let activeExamView = $state<Exam | null>(null);
	let activeSubmissions = $state<any[]>([]);
	let selectedSubmissionUser = $state<any | null>(null);
	let submissionResultDetails = $state<any | null>(null);
	let detailedReviewLoading = $state(false);
	let gradingLoading = $state(false);
	let submissionsLoading = $state(false);

	// Essay Grading Queue state (Feature 3)
	let showEssayQueue = $state(false);
	let essayQueue = $state<any[]>([]);
	let essayQueueLoading = $state(false);
	let essayScoreInputs = $state<Record<string, string>>({});
	let essaySubmitLoading = $state<Record<string, boolean>>({});

	let totalRegistered = $derived(activeSubmissions.length);
	let totalStarted = $derived(activeSubmissions.filter(s => s.status === 'started').length);
	let totalSubmitted = $derived(activeSubmissions.filter(s => s.status === 'submitted').length);
	let totalGraded = $derived(activeSubmissions.filter(s => s.status === 'graded').length);

	let questionPoints = $state<Record<string, number>>({});
	let csvPreview = $state<{ success: any[], not_found: string[], duplicate: string[] } | null>(null);

	// Form State Runes
	let formId = $state('');
	let formTitle = $state('');
	let formDescription = $state('');
	let formDuration = $state(90);
	let formPassingScore = $state(70);
	let formMaxGrade = $state(100);
	let formShuffle = $state(false);
	let formShuffleOptions = $state(false);
	let formShowScore = $state(false);
	let formShowExplanation = $state(false);
	let formStartTime = $state('');
	let formEndTime = $state('');
	let formToken = $state('');

	$effect(() => {
		if (formShowResultAfter === 'never') {
			formShowScore = false;
			formShowExplanation = false;
		} else {
			formShowScore = true;
			if (formResultVisibility === 'full_review') {
				formShowExplanation = true;
			} else {
				formShowExplanation = false;
			}
		}
	});
	let formLockdown = $state(true);
	let formMaxAttempts = $state(1);
	let formShowResultAfter = $state('published');
	let formResultVisibility = $state('score_only');
	
	// Selections
	let selectedQuestions = $state<Set<string>>(new Set());
	let selectedParticipants = $state<Set<string>>(new Set());

	// Filter and Search states
	let questionSearch = $state('');
	let studentSearch = $state('');
	let activeTab = $state<'meta' | 'questions' | 'participants'>('meta');

	// Dialog State
	let deleteDialogOpen = $state(false);
	let examToDelete = $state<string | null>(null);

	let publishDialogOpen = $state(false);
	let examToPublish = $state<string | null>(null);

	let unpublishDialogOpen = $state(false);
	let examToUnpublish = $state<string | null>(null);

	function promptDelete(id: string) {
		examToDelete = id;
		deleteDialogOpen = true;
	}

	async function handleDeleteConfirm() {
		if (examToDelete) {
			await handleDeleteExam(examToDelete);
			examToDelete = null;
			deleteDialogOpen = false;
		}
	}

	function promptPublish(id: string) {
		examToPublish = id;
		publishDialogOpen = true;
	}

	async function handlePublishConfirm() {
		if (examToPublish) {
			const id = examToPublish;
			examToPublish = null;
			publishDialogOpen = false;
			await handlePublish(id);
		}
	}

	function promptUnpublish(id: string) {
		examToUnpublish = id;
		unpublishDialogOpen = true;
	}

	async function handleUnpublishConfirm() {
		if (examToUnpublish) {
			const id = examToUnpublish;
			examToUnpublish = null;
			unpublishDialogOpen = false;
			await handleUnpublish(id);
		}
	}

	async function loadSubmissions() {
		if (!activeExamView) return;
		submissionsLoading = true;
		try {
			const res = await authStore.authFetch(getApiUrl(`/api/v1/exams/${activeExamView.id}/submissions`));
			if (res.ok) {
				activeSubmissions = await res.json();
			} else {
				throw new Error('Gagal memuat peserta ujian');
			}
		} catch (err: any) {
			showToast(err.message || 'Terjadi kesalahan sistem', 'error');
		} finally {
			submissionsLoading = false;
		}
	}

	// Feature 3: Load Essay Grading Queue
	async function loadEssayQueue() {
		if (!activeExamView) return;
		essayQueueLoading = true;
		try {
			const res = await authStore.authFetch(
				getApiUrl(`/api/v1/exams/grading/essays?exam_id=${activeExamView.id}`)
			);
			if (res.ok) {
				essayQueue = await res.json();
				// Pre-populate score inputs
				essayQueue.forEach((item: any) => {
					if (item.answer_id && essayScoreInputs[item.answer_id] === undefined) {
						essayScoreInputs[item.answer_id] = item.current_score != null ? String(item.current_score) : '';
					}
				});
			} else {
				throw new Error('Gagal memuat antrian koreksi essay');
			}
		} catch (err: any) {
			showToast(err.message || 'Terjadi kesalahan', 'error');
		} finally {
			essayQueueLoading = false;
		}
	}

	async function submitEssayScore(item: any) {
		const scoreStr = essayScoreInputs[item.answer_id];
		const score = Number(scoreStr || NaN);
		if (!Number.isInteger(score) || score < 0 || score > item.max_points) {
			showToast(`Skor harus bilangan bulat 0 sampai ${item.max_points}`, 'error');
			return;
		}
		essaySubmitLoading[item.answer_id] = true;
		try {
			const res = await authStore.authFetch(getApiUrl('/api/v1/exams/grading/submit'), {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ answer_id: item.answer_id, score })
			});
			if (res.ok) {
				showToast(`Nilai ${score}/${item.max_points} berhasil disimpan`);
				// Mark as graded in local list
				essayQueue = essayQueue.map((e) =>
					e.answer_id === item.answer_id ? { ...e, current_score: score } : e
				);
			} else {
				throw await apiError(res, 'Gagal menyimpan nilai esai');
			}
		} catch (err: any) {
			showToast(err.message || 'Terjadi kesalahan', 'error');
		} finally {
			essaySubmitLoading[item.answer_id] = false;
		}
	}

	// Feature 4a: Export submissions to Excel
	let subPage = $state(1);

	async function staffAction(path: string, done: string) {
		try {
			const res = await authStore.authFetch(getApiUrl(path), { method: 'POST' });
			if (!res.ok) throw await apiError(res, 'Permintaan gagal');
			showToast(done, 'success');
			await loadSubmissions();
		} catch (err: any) {
			showToast(err.message, 'error');
		}
	}

	function reopenAttempt(sub: any) {
		if (!confirm(`Buka kembali ujian ${sub.student_name}? Tanda curang dan nilainya dihapus, jawaban tetap, sisa waktu dikembalikan.`)) return;
		staffAction(`/api/v1/exams/${activeExamView!.id}/participants/${sub.user_id}/reopen`, 'Ujian dibuka kembali');
	}

	function regrade() {
		if (!confirm('Hitung ulang nilai semua peserta? Nilai yang diisi guru tetap dipakai.')) return;
		staffAction(`/api/v1/exams/${activeExamView!.id}/regrade`, 'Nilai dihitung ulang');
	}

	function exportSubmissions() {
		if (!activeSubmissions.length) {
			toast.warning('Tidak ada data submissions untuk diekspor.');
			return;
		}
		exportToExcel(
			activeSubmissions.map((s) => ({
				'Nama': s.student_name ?? '-',
				'Email': s.student_email ?? '-',
				'Status': s.status ?? '-',
				'Skor': s.total_score ?? '-',
				'Persentase': s.percentage != null ? `${s.percentage.toFixed(1)}%` : '-',
				'Lulus': s.is_passed ? 'Ya' : 'Tidak',
				'Curang': s.cheated ? 'Ya' : 'Tidak',
				'Pelanggaran': s.cheat_count ?? 0,
				'Waktu Submit': s.submitted_at ? new Date(s.submitted_at).toLocaleString('id-ID') : '-'
			})),
			[
				{ header: 'Nama', key: 'Nama', width: 28 },
				{ header: 'Email', key: 'Email', width: 32 },
				{ header: 'Status', key: 'Status', width: 14 },
				{ header: 'Skor', key: 'Skor', width: 10 },
				{ header: 'Persentase', key: 'Persentase', width: 14 },
				{ header: 'Lulus', key: 'Lulus', width: 10 },
				{ header: 'Curang', key: 'Curang', width: 10 },
				{ header: 'Pelanggaran', key: 'Pelanggaran', width: 14 },
				{ header: 'Waktu Submit', key: 'Waktu Submit', width: 24 }
			],
			`rekap_nilai_${activeExamView?.title?.replace(/\s+/g, '_') ?? 'ujian'}_${new Date().toISOString().slice(0, 10)}.xlsx`
		);
		toast.success('Rekap nilai berhasil diekspor ke Excel.');
	}

	async function viewSubmissions(exam: Exam) {
		activeExamView = exam;
		subPage = 1;
		selectedSubmissionUser = null;
		submissionResultDetails = null;
		await loadSubmissions();
	}

	async function viewStudentReview(sub: any) {
		if (!activeExamView) return;
		selectedSubmissionUser = sub;
		detailedReviewLoading = true;
		try {
			const res = await authStore.authFetch(getApiUrl(`/api/v1/exams/${activeExamView.id}/result?student_id=${sub.user_id}`));
			if (res.ok) {
				const data = await res.json();
				// Pre-populate grading inputs for essay type questions
				if (data.questions) {
					data.questions.forEach((q: any) => {
						if (q.type === 'essay' || q.type === 'short_answer') {
							q.gradeInput = q.student_score !== null ? q.student_score : 0;
						}
					});
				}
				submissionResultDetails = data;
			} else {
				throw new Error('Gagal memuat ulasan jawaban');
			}
		} catch (err: any) {
			showToast(err.message || 'Terjadi kesalahan', 'error');
		} finally {
			detailedReviewLoading = false;
		}
	}

	async function submitEssayGrade(question: any) {
		const score = Number(question.gradeInput);
		if (!Number.isInteger(score) || score < 0 || score > question.points) {
			showToast(`Skor harus bilangan bulat 0 sampai ${question.points}`, 'error');
			return;
		}
		if (!question.student_answer_id) {
			showToast(`Siswa tidak menjawab soal ini, tidak dapat dinilai.`, 'error');
			return;
		}

		gradingLoading = true;
		try {
			const res = await authStore.authFetch(getApiUrl(`/api/v1/exams/grading/submit`), {
				method: 'POST',
				headers: {
					'Content-Type': 'application/json'
				},
				body: JSON.stringify({
					answer_id: question.student_answer_id,
					score: score
				})
			});
			if (res.ok) {
				showToast(`Berhasil memberikan nilai ${score}/${question.points}`);
				// Reload student review to update scores
				if (selectedSubmissionUser) {
					await viewStudentReview(selectedSubmissionUser);
				}
				// Reload submissions list
				await loadSubmissions();
			} else {
				const errData = await res.json().catch(() => null);
				throw new Error((errData && errData.message) || 'Gagal menyimpan nilai');
			}
		} catch (err: any) {
			showToast(`Error: ${err.message}`, 'error');
		} finally {
			gradingLoading = false;
		}
	}

	onMount(async () => {
		await loadData();
		
		if (typeof window !== 'undefined') {
			const urlParams = new URLSearchParams(window.location.search);
			const examIdParam = urlParams.get('exam_id');
			if (examIdParam) {
				const foundExam = exams.find(e => e.id === examIdParam);
				if (foundExam) {
					await viewSubmissions(foundExam);
				}
			}
		}
	});

	async function loadData() {
		loading = true;
				// 0. Fetch Categories
		try {
			const res = await authStore.authFetch(getApiUrl('/api/v1/question-categories'));
			if (res.ok) {
				categories = await res.json();
			}
		} catch {
			console.warn('Failed to fetch categories');
		}

		const load = async (path: string, label: string) => {
			try {
				const res = await authStore.authFetch(getApiUrl(path));
				if (!res.ok) throw await apiError(res, `Gagal memuat ${label}`);
				return await res.json();
			} catch (err: any) {
				showToast(err.message, 'error');
				return null;
			}
		};
		const [e, qs, st] = await Promise.all([load('/api/v1/exams', 'ujian'), load('/api/v1/questions', 'soal'), load('/api/v1/students', 'siswa')]);
		// Keep what is on screen when a reload fails.
		if (e) exams = e;
		if (qs) questions = qs;
		if (st) students = st;
		loading = false;
	}

	function showToast(message: string, type: 'success' | 'error' = 'success') {
		if (type === 'error') {
			toast.error(message);
		} else {
			toast.success(message);
		}
	}

	// Filtered lists for the pickers
	let filteredQuestions = $derived(
		questions.filter(q => {
			const rawContent = q.content.toLowerCase();
			return rawContent.includes(questionSearch.toLowerCase()) || q.type.includes(questionSearch.toLowerCase());
		})
	);

	let filteredStudents = $derived(
		students.filter(s => 
			s.name.toLowerCase().includes(studentSearch.toLowerCase()) || 
			s.email.toLowerCase().includes(studentSearch.toLowerCase())
		)
	);

	// Toggles selection helper
	function toggleQuestionSelection(id: string) {
		if (selectedQuestions.has(id)) {
			selectedQuestions.delete(id);
		} else {
			selectedQuestions.add(id);
		}
		selectedQuestions = new Set(selectedQuestions); // Trigger Svelte reactivity
	}

	function toggleStudentSelection(id: string) {
		if (selectedParticipants.has(id)) {
			selectedParticipants.delete(id);
		} else {
			selectedParticipants.add(id);
		}
		selectedParticipants = new Set(selectedParticipants);
	}

		function toggleCategoryExpansion(categoryId: string) {
		if (expandedCategories.has(categoryId)) {
			expandedCategories.delete(categoryId);
		} else {
			expandedCategories.add(categoryId);
		}
		expandedCategories = new Set(expandedCategories);
	}

	function toggleCategorySelection(categoryId: string, e: Event) {
		e.stopPropagation();
		const catQuestions = questions.filter(q => q.category_id === categoryId);
		const allSelected = catQuestions.length > 0 && catQuestions.every(q => selectedQuestions.has(q.id));
		
		if (allSelected) {
			catQuestions.forEach(q => selectedQuestions.delete(q.id));
		} else {
			catQuestions.forEach(q => selectedQuestions.add(q.id));
		}
		selectedQuestions = new Set(selectedQuestions);
	}

	// CSV File Upload Participant Parser
		async function handleCsvUpload(e: Event) {
		const target = e.target as HTMLInputElement;
		const file = target.files?.[0];
		if (!file) return;

		if (!formId) {
			showToast("Harap 'Simpan Sesi Ujian' terlebih dahulu sebelum upload CSV.", "error");
			target.value = '';
			return;
		}

		const formData = new FormData();
		formData.append('file', file);

		try {
			const res = await authStore.authFetch(getApiUrl(`/api/v1/exams/${formId}/import-csv`), {
				method: 'PATCH',
				body: formData
			});
			if (!res.ok) {
				const txt = await res.text();
				throw new Error(txt);
			}
			csvPreview = await res.json();
			csvPreview?.success.forEach((u: any) => selectedParticipants.add(u.id));
			selectedParticipants = new Set(selectedParticipants);
			target.value = '';
		} catch (err: any) {
			showToast(`Gagal mengimpor CSV: ${err.message}`, "error");
			target.value = '';
		}
	}

	function openCreateForm() {
		isEditing = false;
		formId = '';
		formTitle = '';
		formDescription = '';
		formDuration = 90;
		formPassingScore = 70;
		formMaxGrade = 100;
		formShuffle = false;
		formShuffleOptions = false;
		formShowScore = false;
		formShowExplanation = false;
		formStartTime = '';
		formEndTime = '';
		formLockdown = true;
		formMaxAttempts = 1;
		formShowResultAfter = 'published';
		formResultVisibility = 'score_only';
		formToken = '';
		selectedQuestions = new Set();
		questionPoints = {};
		selectedParticipants = new Set();
		activeTab = 'meta';
		modalOpen = true;
	}

	function openEditForm(exam: Exam) {

		isEditing = true;
		formId = exam.id;
		formTitle = exam.title;
		formDescription = exam.description;
		formDuration = exam.duration;
		formPassingScore = exam.passing_score;
		formMaxGrade = exam.max_grade ?? 100;
		formShuffle = exam.shuffle || false;
		formShuffleOptions = exam.shuffle_options || false;
		formShowScore = exam.show_score || false;
		formShowExplanation = exam.show_explanation || false;
		
		// Format to datetime-local expected string YYYY-MM-DDThh:mm if possible
		formStartTime = exam.start_time ? toLocalInput(exam.start_time) : '';
		formEndTime = exam.end_time ? toLocalInput(exam.end_time) : '';

		formLockdown = !!exam.lockdown;
		formMaxAttempts = exam.max_attempts || 1;
		formShowResultAfter = exam.show_result_after || 'published';
		formResultVisibility = exam.result_visibility || 'score_only';
		formToken = exam.token || '';
		selectedQuestions = new Set((exam.questions || []).map(q => q.question_id));
		questionPoints = {};
		(exam.questions || []).forEach(q => {
			if (q.points != null) questionPoints[q.question_id] = q.points;
		});
		selectedParticipants = new Set(exam.participants || []);
		activeTab = 'meta';
		modalOpen = true;
	}

	// Submit Exam Session Save (Create/Update)
	async function handleSaveExam(e: Event) {
		e.preventDefault();
		if (!formTitle.trim()) {
			showToast('Judul ujian tidak boleh kosong!', 'error');
			return;
		}

		const payload = {
			title: formTitle,
			description: formDescription,
			duration: formDuration,
			passing_score: formPassingScore,
			max_grade: formMaxGrade,
			shuffle: formShuffle,
			shuffle_options: formShuffleOptions,
			show_score: formShowScore,
			show_explanation: formShowExplanation,
			lockdown: formLockdown,
			max_attempts: formMaxAttempts,
			show_result_after: formShowResultAfter,
			result_visibility: formResultVisibility,
			token: formToken.trim() ? formToken.trim().toUpperCase() : null,
			start_time: formStartTime ? new Date(formStartTime).toISOString() : null,
			end_time: formEndTime ? new Date(formEndTime).toISOString() : null,
			questions: [...selectedQuestions].map(id => ({ question_id: id, points: questionPoints[id] || null })),
			participants: [...selectedParticipants]
		};

		try {
			const url = isEditing ? getApiUrl(`/api/v1/exams/${formId}`) : getApiUrl('/api/v1/exams');
			const method = isEditing ? 'PUT' : 'POST';

			const res = await authStore.authFetch(url, {
				method,
				headers: {
					'Content-Type': 'application/json'
				},
				body: JSON.stringify(payload)
			});

			if (!res.ok) throw await apiError(res, 'Gagal menyimpan ujian');
			showToast(isEditing ? 'Sesi ujian diperbarui!' : 'Sesi ujian baru ditambahkan!');
			await loadData();
			modalOpen = false;
		} catch (err: any) {
			// The form stays open so nothing typed is lost.
			showToast(err.message, 'error');
		}
	}

	// Publish action: Lock editing forever
	async function handlePublish(examId: string) {
		try {
			const res = await authStore.authFetch(getApiUrl(`/api/v1/exams/${examId}/publish`), {
				method: 'PATCH'
			});

			if (!res.ok) throw await apiError(res, 'Gagal mempublikasikan ujian');
			showToast('Ujian berhasil dipublikasikan!', 'success');
			await loadData();
		} catch (err: any) {
			showToast(err.message, 'error');
		}
	}

	async function handleUnpublish(examId: string) {
		try {
			const res = await authStore.authFetch(getApiUrl(`/api/v1/exams/${examId}/unpublish`), {
				method: 'PATCH'
			});
			if (!res.ok) throw await apiError(res, 'Permintaan gagal');
			showToast('Ujian kembali ke Draft!', 'success');
			await loadData();
		} catch (err: any) {
			showToast(`Gagal: ${err.message}`, 'error');
		}
	}

	function generateRandomToken(length = 6): string {
		const chars = 'ABCDEFGHJKLMNPQRSTUVWXYZ23456789';
		let res = '';
		for (let i = 0; i < length; i++) {
			res += chars.charAt(Math.floor(Math.random() * chars.length));
		}
		return res;
	}

	async function copyToken(token: string) {
		try {
			await copyText(token);
			showToast(`Token "${token}" disalin ke clipboard!`, 'success');
		} catch (err) {
			showToast('Gagal menyalin token ke clipboard', 'error');
		}
	}

	async function handleRegenerateToken(examId: string, customToken?: string) {
		try {
			const res = await authStore.authFetch(getApiUrl(`/api/v1/exams/${examId}/regenerate-token`), {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ token: customToken || '' })
			});
			if (!res.ok) throw await apiError(res, 'Permintaan gagal');
			const data = await res.json();
			showToast(`Token ujian berhasil diperbarui: ${data.token}`, 'success');
			await loadData();
			if (activeExamView && activeExamView.id === examId) {
				activeExamView = { ...activeExamView, token: data.token };
			}
		} catch (err: any) {
			showToast(`Gagal memperbarui token: ${err.message}`, 'error');
		}
	}

	async function handlePublishResults(examId: string) {
		try {
			const res = await authStore.authFetch(getApiUrl(`/api/v1/exams/${examId}/publish-results`), {
				method: 'PATCH'
			});
			if (!res.ok) throw await apiError(res, 'Permintaan gagal');
			showToast('Hasil ujian berhasil dipublikasikan!', 'success');
			await loadData();
		} catch (err: any) {
			showToast(`Gagal mempublikasikan hasil: ${err.message}`, 'error');
		}
	}

	// Delete draft exam
	async function handleDeleteExam(examId: string) {

		try {
			const res = await authStore.authFetch(getApiUrl(`/api/v1/exams/${examId}`), {
				method: 'DELETE'
			});

			if (!res.ok) throw await apiError(res, 'Gagal menghapus ujian');
			showToast('Sesi ujian dihapus!');
			await loadData();
		} catch (err: any) {
			showToast(err.message, 'error');
		}
	}
</script>

<svelte:head>
	<title>Exam Preparation - Examify</title>
</svelte:head>

<div class="space-y-6 w-full py-2">

	{#if !activeExamView}
	<!-- Header Panel -->
	<div class="bg-card border border-border rounded-2xl p-6 flex flex-col sm:flex-row sm:items-center justify-between gap-4 shadow-sm animate-fade-in">
		<div class="flex items-center space-x-4">
			<button 
				onclick={() => window.history.back()}
				class="bg-muted hover:bg-muted/80 text-foreground p-2.5 rounded-xl border border-border transition-all cursor-pointer">
				<ChevronLeft class="h-5 w-5" />
			</button>
			<div class="space-y-0.5">
				<h1 class="text-xl font-bold text-foreground flex items-center">
					<Sparkles class="h-5.5 w-5.5 mr-2 text-primary" />
					<span>Exam Preparation</span>
				</h1>
				<p class="text-xs text-muted-foreground font-medium">Buat sesi ujian baru, hubungkan soal dari bank soal, dan tentukan peserta ujian.</p>
			</div>
		</div>

		<button 
			onclick={openCreateForm}
			class="bg-primary hover:bg-primary/95 text-primary-foreground px-5 py-2.5 rounded-xl font-bold text-sm transition-all duration-300 flex items-center justify-center space-x-2 shadow shadow-primary/20 cursor-pointer">
			<Plus class="h-4.5 w-4.5" />
			<span>Add Exam Session</span>
		</button>
	</div>

	<!-- Exam Session Lists Grid -->
	<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
		{#if loading}
			{#each Array(3) as _}
				<div class="bg-card border border-border rounded-2xl p-5 shadow-sm space-y-4">
					<div class="flex items-center justify-between">
						<Skeleton class="h-3 w-[100px] rounded-full" />
						<Skeleton class="h-4 w-[60px] rounded-full" />
					</div>
					<div class="space-y-2">
						<Skeleton class="h-5 w-[200px] rounded" />
						<Skeleton class="h-3 w-full rounded" />
					</div>
					<div class="grid grid-cols-2 gap-2.5 py-3 my-1">
						<Skeleton class="h-8 w-full rounded" />
						<Skeleton class="h-8 w-full rounded" />
						<Skeleton class="h-8 w-full rounded" />
						<Skeleton class="h-8 w-full rounded" />
					</div>
					<div class="pt-2 flex gap-2">
						<Skeleton class="h-8 w-full rounded" />
						<Skeleton class="h-8 w-8 rounded" />
						<Skeleton class="h-8 w-8 rounded" />
					</div>
				</div>
			{/each}
		{:else if exams.length === 0}
			<div class="col-span-full bg-card border border-border rounded-2xl p-12 text-center flex flex-col items-center justify-center space-y-3 shadow-sm">
				<BookOpen class="h-10 w-10 text-muted-foreground/30" />
				<h3 class="text-sm font-bold text-foreground">Belum ada Sesi Ujian</h3>
				<p class="text-xs text-muted-foreground max-w-sm">Klik tombol "Tambah Sesi Ujian" untuk mempersiapkan modul ujian Anda.</p>
				<button onclick={openCreateForm} class="text-xs font-bold text-primary hover:underline">Siapkan Sesi Pertama</button>
			</div>
		{:else}
			{#each exams.slice((examPage - 1) * 24, examPage * 24) as exam}
				<div class="bg-card border border-border rounded-2xl p-5 shadow-sm hover:shadow-md transition-all duration-200 flex flex-col justify-between space-y-4">
					
					<div class="space-y-3">
						<!-- Card Top badge status -->
						<div class="flex items-center justify-between">
							<span class="text-xs font-bold text-muted-foreground uppercase tracking-widest">ID: {exam.id.slice(0, 8)}</span>
							<span class="px-2.5 py-0.5 rounded-full text-xs font-extrabold uppercase tracking-widest border
								{exam.is_published 
									? 'bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 border-emerald-500/20' 
									: 'bg-amber-500/10 text-amber-600 dark:text-amber-400 border-amber-500/20'}">
								{exam.is_published ? 'Published (Locked)' : 'Draft (Editable)'}
							</span>
						</div>

						<!-- Highlighted Token Banner -->
						{#if exam.token}
							<div class="flex items-center justify-between bg-primary/10 border border-primary/25 rounded-xl px-3 py-2">
								<div class="flex items-center gap-2 min-w-0">
									<Key class="w-4 h-4 text-primary shrink-0" />
									<div class="flex flex-col">
										<span class="text-xs font-bold text-muted-foreground uppercase tracking-wider">Token Ujian</span>
										<span class="font-mono font-black text-sm text-primary tracking-widest leading-none">{exam.token}</span>
									</div>
								</div>
								<div class="flex items-center gap-1 shrink-0">
									<button 
										type="button" 
										onclick={() => copyToken(exam.token!)}
										class="p-1.5 hover:bg-primary/20 text-primary rounded-lg transition-all cursor-pointer"
										title="Salin Token">
										<Copy class="w-3.5 h-3.5" />
									</button>
									{#if exam.is_published}
										<button 
											type="button" 
											onclick={() => handleRegenerateToken(exam.id)}
											class="p-1.5 hover:bg-primary/20 text-muted-foreground hover:text-primary rounded-lg transition-all cursor-pointer"
											title="Acak Ulang Token">
											<RefreshCw class="w-3.5 h-3.5" />
										</button>
									{/if}
								</div>
							</div>
						{:else}
							<div class="flex items-center justify-between bg-muted/40 border border-border rounded-xl px-3 py-2 text-xs">
								<div class="flex items-center gap-2">
									<Key class="w-3.5 h-3.5 text-muted-foreground shrink-0" />
									<span class="text-muted-foreground">
										{exam.is_published ? 'Ujian Terbuka (Tanpa Token)' : 'Token di-generate otomatis saat Publish'}
									</span>
								</div>
								{#if exam.is_published}
									<button 
										type="button" 
										onclick={() => handleRegenerateToken(exam.id)}
										class="px-2 py-0.5 bg-primary/10 hover:bg-primary/20 text-primary font-bold rounded-md transition-all cursor-pointer">
										+ Buat Token
									</button>
								{/if}
							</div>
						{/if}

						<!-- Exam Title -->
						<div>
							<h3 class="text-sm font-bold text-foreground leading-normal line-clamp-1">{exam.title}</h3>
							<p class="text-xs text-muted-foreground line-clamp-2 mt-1">{exam.description || 'Tidak ada deskripsi.'}</p>
						</div>

						<!-- Core Parameters -->
						<div class="grid grid-cols-2 gap-2.5 border-y border-border py-3 my-1 text-xs">
							<div class="space-y-0.5 text-muted-foreground">
								<span>Durasi Waktu</span>
								<p class="font-bold text-foreground flex items-center"><Clock class="h-3.5 w-3.5 mr-1 text-muted-foreground" /> {exam.duration} mnt</p>
							</div>
							<div class="space-y-0.5 text-muted-foreground">
								<span>Kriteria Lulus</span>
								<p class="font-bold text-foreground flex items-center"><Award class="h-3.5 w-3.5 mr-1 text-muted-foreground" /> >= {exam.passing_score}%</p>
							</div>
							<div class="space-y-0.5 text-muted-foreground">
								<span>Soal Diacak</span>
								<p class="font-bold text-foreground flex items-center"><Shuffle class="h-3.5 w-3.5 mr-1 text-muted-foreground" /> {exam.shuffle ? 'Ya' : 'Tidak'}</p>
							</div>
							<div class="space-y-0.5 text-muted-foreground">
								<span>Mode Terkunci</span>
								<p class="font-bold text-foreground flex items-center"><ShieldCheck class="h-3.5 w-3.5 mr-1 text-muted-foreground" /> {exam.lockdown ? 'Ya' : 'Tidak'}</p>
							</div>
							<div class="space-y-0.5 text-muted-foreground col-span-2 pt-1.5 border-t border-border/40">
								<span>Percobaan & Visibilitas Hasil</span>
								<p class="font-bold text-foreground flex items-center gap-1">
									<RotateCcw class="h-3 w-3 text-muted-foreground" />
									<span>Batas {exam.max_attempts || 1}x Ujian • </span>
									<span class="text-primary capitalize">
										{exam.show_result_after === 'never' ? 'Hasil Ditutup' : (exam.result_visibility === 'score_only' ? 'Hanya Skor' : (exam.result_visibility === 'answers' ? 'Ulasan Jawaban' : 'Ulasan Lengkap'))}
									</span>
								</p>
							</div>
						</div>

						<!-- Summary counts linked -->
						<div class="flex items-center justify-between text-xs bg-muted/40 border border-border p-2 rounded-xl">
							<span class="text-muted-foreground font-semibold flex items-center"><BookOpen class="h-3.5 w-3.5 mr-1 text-muted-foreground" /> {exam.questions?.length || 0} Soal</span>
							<span class="text-muted-foreground font-semibold flex items-center"><Users class="h-3.5 w-3.5 mr-1 text-muted-foreground" /> {exam.participants?.length || 0} Siswa</span>
						</div>
					</div>

					<!-- Bottom actions panel -->
					<div class="pt-2 border-t border-border flex items-center justify-between gap-2">
						{#if !exam.is_published}
							<button 
								onclick={() => promptPublish(exam.id)}
								class="flex-1 py-2 bg-emerald-600 hover:bg-emerald-500 text-white text-xs font-bold rounded-xl shadow-md transition-all flex items-center justify-center space-x-1 cursor-pointer">
								<CheckCircle2 class="h-3.5 w-3.5" />
								<span>Publish</span>
							</button>

							<button 
								onclick={() => openEditForm(exam)}
								class="bg-muted hover:bg-muted/80 text-foreground p-2 rounded-xl border border-border transition-all cursor-pointer"
								title="Edit">
								<Edit2 class="h-3.5 w-3.5 text-primary" />
							</button>

							<button 
								onclick={() => promptDelete(exam.id)}
								class="bg-muted hover:bg-red-500/10 text-foreground p-2 rounded-xl border border-border hover:border-red-500/30 transition-all cursor-pointer"
								title="Hapus">
								<Trash2 class="h-3.5 w-3.5 text-red-500" />
							</button>
						{:else}
							<div class="flex flex-col gap-1.5 w-full">
								<div class="flex items-center gap-2 w-full">
									<button 
										onclick={() => viewSubmissions(exam)}
										class="flex-1 py-2 bg-primary hover:bg-primary/90 text-primary-foreground text-xs font-bold rounded-xl shadow-md transition-all flex items-center justify-center space-x-1 cursor-pointer">
										<Users class="h-3.5 w-3.5 mr-1" />
										<span>Detail & Penilaian</span>
									</button>
									
									{#if !exam.results_published}
										<button 
											onclick={() => handlePublishResults(exam.id)}
											class="flex-1 py-2 bg-indigo-600 hover:bg-indigo-500 text-white text-xs font-bold rounded-xl shadow-md transition-all flex items-center justify-center space-x-1 cursor-pointer">
											<Send class="h-3.5 w-3.5 mr-1" />
											<span>Publikasi Hasil</span>
										</button>
									{:else}
										<div class="flex-1 bg-indigo-500/10 border border-indigo-500/20 py-2 rounded-xl flex items-center justify-center space-x-1 text-xs text-indigo-600 dark:text-indigo-400 font-bold uppercase tracking-wider">
											<CheckCircle2 class="h-3.5 w-3.5 mr-1" />
											<span>Hasil Rilis</span>
										</div>
									{/if}
								</div>
								
								<div class="flex items-center gap-2 w-full">
									<button 
										onclick={() => openEditForm(exam)}
										class="flex-1 bg-muted hover:bg-muted/80 text-foreground py-2 rounded-xl border border-border transition-all cursor-pointer text-xs font-bold flex items-center justify-center gap-1"
										title="Edit Metadata">
										<Edit2 class="h-3 w-3 text-primary" />
										<span>Edit Meta</span>
									</button>

									<button 
										onclick={() => promptUnpublish(exam.id)}
										class="bg-muted hover:bg-amber-500/10 text-foreground p-2 rounded-xl border border-border transition-all cursor-pointer flex items-center justify-center"
										title="Batalkan Publish">
										<X class="h-3.5 w-3.5 text-amber-600" />
									</button>
								</div>
							</div>
						{/if}
					</div>

				</div>
			{/each}
		{/if}
	</div>
			<Pager total={exams.length} bind:page={examPage} size={24} />
	{:else}
		<!-- Detail Sesi & Penilaian Views -->
		{#if selectedSubmissionUser}
			<!-- Sub-view 2: Student complete response history/review & essay grading -->
			<div class="space-y-6 w-full">
				<!-- Header Panel -->
				<div class="bg-card border border-border rounded-2xl p-6 flex flex-col sm:flex-row sm:items-center justify-between gap-4 shadow-sm animate-fade-in">
					<div class="flex items-center space-x-4">
						<button 
							onclick={() => {
								selectedSubmissionUser = null;
								submissionResultDetails = null;
							}}
							class="bg-muted hover:bg-muted/80 text-foreground p-2.5 rounded-xl border border-border transition-all cursor-pointer">
							<ChevronLeft class="h-5 w-5" />
						</button>
						<div class="space-y-0.5">
							<span class="text-xs font-bold text-primary uppercase tracking-widest">Lembar Riwayat Jawaban</span>
							<h1 class="text-xl font-bold text-foreground">
								Ulasan Jawaban: {selectedSubmissionUser.student_name}
							</h1>
							<p class="text-xs text-muted-foreground font-medium">
								Sesi: <span class="text-foreground font-semibold">{activeExamView.title}</span> • Berikan penilaian manual untuk jawaban esai siswa.
							</p>
						</div>
					</div>
				</div>

				{#if detailedReviewLoading}
					<div class="text-center py-20 text-muted-foreground font-medium">Memuat rincian jawaban siswa...</div>
				{:else if !submissionResultDetails}
					<div class="text-center py-20 text-muted-foreground font-medium">Gagal memuat detail lembar jawaban.</div>
				{:else}
					<!-- Score Metrics Card -->
					{@const resVal = submissionResultDetails.result}
					{@const maxGradeVal = submissionResultDetails.max_grade || activeExamView.max_grade || 100}
					<div class="grid grid-cols-1 sm:grid-cols-3 gap-5">
						<div class="bg-card border border-border rounded-2xl p-5 shadow-sm space-y-1">
							<span class="text-xs font-bold text-muted-foreground uppercase tracking-wider">Total Skor Akhir</span>
							<div class="flex items-baseline gap-2">
								<p class="text-3xl font-extrabold text-foreground">{resVal.total_score}</p>
								<p class="text-xs font-semibold text-muted-foreground">/ {maxGradeVal} Poin Maksimal</p>
							</div>
						</div>

						<div class="bg-card border border-border rounded-2xl p-5 shadow-sm space-y-1">
							<span class="text-xs font-bold text-muted-foreground uppercase tracking-wider">Persentase Nilai</span>
							<p class="text-3xl font-extrabold text-primary">{resVal.percentage}%</p>
						</div>

						<div class="bg-card border border-border rounded-2xl p-5 shadow-sm space-y-1 flex flex-col justify-between">
							<span class="text-xs font-bold text-muted-foreground uppercase tracking-wider">Status Kelulusan</span>
							<div class="flex items-center justify-between">
								<span class="px-3 py-1 rounded-lg text-xs font-bold border uppercase tracking-wider
									{resVal.is_passed 
										? 'bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 border-emerald-500/20' 
										: 'bg-red-500/10 text-red-600 dark:text-red-400 border-red-500/20'}">
									{resVal.is_passed ? 'LULUS (PASS)' : 'TIDAK LULUS (FAIL)'}
								</span>
								<span class="text-xs text-muted-foreground">KKM: &gt;= {submissionResultDetails.passing_score}%</span>
							</div>
						</div>
					</div>

					<!-- Audit Logs Section -->
					<div class="bg-card border border-border rounded-2xl p-6 shadow-sm space-y-4">
						<h2 class="text-sm font-bold text-foreground uppercase tracking-wider border-b border-border pb-2 flex items-center">
							<ShieldAlert class="h-4.5 w-4.5 mr-2 text-primary" />
							<span>Log Pengawasan & Keamanan (Historical Audit Logs)</span>
						</h2>

						{#if !submissionResultDetails.audit_logs || submissionResultDetails.audit_logs.length === 0}
							<p class="text-xs text-muted-foreground italic py-2">Tidak ada catatan kecurangan atau pelanggaran yang terekam di database untuk siswa ini.</p>
						{:else}
							<div class="space-y-2.5 max-h-[250px] overflow-y-auto pr-1">
								{#each submissionResultDetails.audit_logs as log}
									<div class="p-3 bg-muted/20 border border-border rounded-xl text-xs flex items-start gap-3">
										<span class="text-muted-foreground font-mono font-medium shrink-0">
											[{new Date(log.occurred_at).toLocaleTimeString('id-ID')}]
										</span>
										<div class="space-y-1">
											<div class="flex items-center gap-2">
												<span class="px-2 py-0.5 rounded text-xs font-bold uppercase tracking-wider border
													{log.event_type === 'clipboard_paste' ? 'bg-amber-500/10 text-amber-600 border-amber-500/20' : ''}
													{log.event_type === 'devtools_open' ? 'bg-red-500/10 text-red-600 border-red-500/20' : ''}
													{log.event_type === 'tab_hidden' ? 'bg-rose-500/10 text-rose-600 border-rose-500/20' : ''}
													{log.event_type === 'window_blur' ? 'bg-zinc-500/10 text-zinc-600 border-zinc-500/20' : ''}
													{log.event_type === 'cheat_alert' ? 'bg-orange-500/10 text-orange-600 border-orange-500/20' : ''}
												">
													{log.event_type}
												</span>
												<span class="text-xs text-muted-foreground">
													{new Date(log.occurred_at).toLocaleDateString('id-ID')}
												</span>
											</div>
											<p class="font-medium text-foreground">
												{log.event_data?.message || (typeof log.event_data === 'string' ? log.event_data : log.event_data?.event || 'Aktivitas mencurigakan terdeteksi')}
											</p>
										</div>
									</div>
								{/each}
							</div>
						{/if}
					</div>

					<!-- Grouped Questions by Type Details -->
					{@const grouped = getGroupedQuestions(submissionResultDetails.questions)}
					{@const mcQuestions = grouped.mc}
					{@const matchingQuestions = grouped.match}
					{@const essayQuestions = grouped.essay}
					{@const mcEarned = grouped.mcEarned}
					{@const mcTotal = grouped.mcTotal}
					{@const matchingEarned = grouped.matchEarned}
					{@const matchingTotal = grouped.matchTotal}
					{@const essayEarned = grouped.essayEarned}
					{@const essayTotal = grouped.essayTotal}
					{@const ungradedEssays = grouped.ungradedEssays}

					<!-- Information banner -->
					<div class="p-4 bg-muted/40 border border-border rounded-2xl flex flex-col md:flex-row md:items-center justify-between gap-4 shadow-sm">
						<div class="flex items-start md:items-center gap-3">
							<div class="p-2.5 bg-primary/10 text-primary rounded-xl shrink-0">
								<Sparkles class="w-5 h-5" />
							</div>
							<div>
								<h3 class="text-xs font-bold text-foreground flex items-center gap-2">
									<span>Pengelompokan & Penilaian Lembar Jawaban</span>
									<span class="px-2 py-0.5 rounded-full text-xs bg-primary/10 text-primary border border-primary/20">
										Maks Grade: {maxGradeVal}
									</span>
								</h3>
								<p class="text-xs text-muted-foreground mt-0.5">
									Jawaban telah dikelompokkan berdasarkan tipe soal. Soal <strong>Objektif (Pilihan Ganda)</strong> dan <strong>Menjodohkan</strong> dinilai otomatis oleh sistem. Guru hanya perlu menilai soal <strong>Esai</strong>.
								</p>
							</div>
						</div>
						<div class="flex items-center gap-2 flex-wrap shrink-0">
							{#if ungradedEssays > 0}
								<span class="px-3 py-1.5 rounded-xl text-xs font-bold bg-amber-500/10 text-amber-600 dark:text-amber-400 border border-amber-500/20 flex items-center gap-1.5 animate-pulse">
									<PenLine class="w-3.5 h-3.5" />
									<span>{ungradedEssays} Soal Esai Perlu Dinilai</span>
								</span>
							{:else if essayQuestions.length > 0}
								<span class="px-3 py-1.5 rounded-xl text-xs font-bold bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 border border-emerald-500/20 flex items-center gap-1.5">
									<CheckCircle2 class="w-3.5 h-3.5" />
									<span>Semua Soal Esai Telah Dinilai</span>
								</span>
							{/if}
						</div>
					</div>

					<div class="space-y-8">
						<!-- 1. GROUP PILIHAN GANDA (OBJEKTIF) -->
						{#if mcQuestions.length > 0}
							<div class="space-y-4">
								<div class="flex items-center justify-between border-b border-border pb-3">
									<div class="flex items-center gap-2.5">
										<div class="p-1.5 bg-blue-500/10 text-blue-600 dark:text-blue-400 rounded-lg border border-blue-500/20">
											<CheckSquare class="w-4 h-4" />
										</div>
										<div>
											<h2 class="text-sm font-bold text-foreground uppercase tracking-wider">
												Bagian I: Pilihan Ganda (Objektif)
											</h2>
											<p class="text-xs text-muted-foreground">
												{mcQuestions.length} Soal • Dikoreksi Otomatis oleh Sistem Berdasarkan Kunci
											</p>
										</div>
									</div>
									<div class="flex items-center gap-2">
										<span class="px-3 py-1 rounded-xl text-xs font-bold border bg-blue-500/10 text-blue-600 dark:text-blue-400 border-blue-500/20">
											Subtotal: {mcEarned} / {mcTotal} Poin
										</span>
									</div>
								</div>

								<div class="space-y-4">
									{#each mcQuestions as question, index}
										<div class="bg-card border border-border rounded-2xl p-6 shadow-sm space-y-4 animate-fade-in">
											<!-- Top row: Index & Box Nilai Otomatis Sistem -->
											<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 border-b border-border pb-3">
												<div class="flex items-center gap-2">
													<span class="px-2.5 py-1 rounded-lg bg-muted text-xs font-bold text-foreground">
														No. {index + 1}
													</span>
													<span class="text-xs text-muted-foreground font-semibold">
														Pilihan Ganda ({question.points} Poin)
													</span>
												</div>

												<!-- Box Nilai Otomatis -->
												<div class="flex items-center gap-2">
													<div class="flex items-center gap-1.5 px-3 py-1.5 rounded-xl border bg-muted/40">
														<span class="text-xs uppercase font-bold text-muted-foreground">Nilai:</span>
														<span class="font-mono font-bold text-sm text-foreground">{question.student_score ?? 0}</span>
														<span class="text-xs text-muted-foreground font-semibold">/ {question.points} Max</span>
													</div>
													<span class="px-2.5 py-1 rounded-lg text-xs font-bold border flex items-center gap-1
														{question.student_is_correct 
															? 'bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 border-emerald-500/20' 
															: 'bg-red-500/10 text-red-600 dark:text-red-400 border-red-500/20'}">
														<Sparkles class="w-3 h-3" />
														<span>{question.student_is_correct ? 'Benar (Sistem)' : 'Salah (Sistem)'}</span>
													</span>
												</div>
											</div>

											<!-- Behavioral Insights -->
											<div class="flex flex-wrap gap-x-4 gap-y-1.5 text-xs text-muted-foreground bg-muted/20 border border-border/40 px-3.5 py-2.5 rounded-xl font-medium">
												<span class="flex items-center gap-1.5">
													⏱️ Durasi pengerjaan: <strong class="text-foreground">{question.student_time_spent_seconds || 0} detik</strong>
												</span>
												<span class="text-muted-foreground/30">•</span>
												<span class="flex items-center gap-1.5">
													🚩 Ragu-ragu: <strong class="{question.student_flagged ? 'text-amber-600 font-bold' : 'text-foreground'}">{question.student_flagged ? 'Ya' : 'Tidak'}</strong>
												</span>
												{#if question.student_answered_at}
													<span class="text-muted-foreground/30">•</span>
													<span class="flex items-center gap-1.5">
														📅 Terakhir dijawab: <strong class="text-foreground">{new Date(question.student_answered_at).toLocaleString('id-ID')}</strong>
													</span>
												{/if}
											</div>

											<!-- Question Content -->
											<div class="text-xs text-foreground prose prose-sm dark:prose-invert leading-relaxed">
												{@html question.content}
											</div>

											<!-- Options -->
											<div class="grid grid-cols-1 gap-2.5 pt-2">
												{#each question.options as opt}
													{@const isStudentChosen = question.student_answer === opt.id}
													{@const isCorrectOption = opt.is_correct}
													<div class="p-3.5 border rounded-xl text-xs flex items-center justify-between
														{isCorrectOption 
															? 'bg-emerald-500/15 border-emerald-500 text-emerald-800 dark:text-emerald-300 font-medium' 
															: isStudentChosen 
																? 'bg-red-500/15 border-red-500 text-red-800 dark:text-red-300 font-medium'
																: 'bg-muted/15 border-border text-foreground'}">
														<div class="flex items-center space-x-3">
															<span class="font-bold border border-current rounded h-5 w-5 flex items-center justify-center text-xs shrink-0">{opt.label}</span>
															<span>{@html opt.text}</span>
														</div>

														<div class="text-xs uppercase font-bold tracking-wide">
															{#if isCorrectOption && isStudentChosen}
																<span class="text-emerald-600 dark:text-emerald-400">✓ Pilihan Siswa & Benar</span>
															{:else if isCorrectOption}
																<span class="text-emerald-600 dark:text-emerald-400">Kunci Jawaban</span>
															{:else if isStudentChosen}
																<span class="text-red-600 dark:text-red-400">✗ Pilihan Siswa & Salah</span>
															{/if}
														</div>
													</div>
												{/each}
											</div>
										</div>
									{/each}
								</div>
							</div>
						{/if}

						<!-- 2. GROUP MENJODOHKAN (MATCHING) -->
						{#if matchingQuestions.length > 0}
							<div class="space-y-4">
								<div class="flex items-center justify-between border-b border-border pb-3">
									<div class="flex items-center gap-2.5">
										<div class="p-1.5 bg-purple-500/10 text-purple-600 dark:text-purple-400 rounded-lg border border-purple-500/20">
											<ArrowLeftRight class="w-4 h-4" />
										</div>
										<div>
											<h2 class="text-sm font-bold text-foreground uppercase tracking-wider">
												Bagian II: Menjodohkan (Matching)
											</h2>
											<p class="text-xs text-muted-foreground">
												{matchingQuestions.length} Soal • Dikoreksi Otomatis oleh Sistem Berdasarkan Pasangan
											</p>
										</div>
									</div>
									<div class="flex items-center gap-2">
										<span class="px-3 py-1 rounded-xl text-xs font-bold border bg-purple-500/10 text-purple-600 dark:text-purple-400 border-purple-500/20">
											Subtotal: {matchingEarned} / {matchingTotal} Poin
										</span>
									</div>
								</div>

								<div class="space-y-4">
									{#each matchingQuestions as question, index}
										<div class="bg-card border border-border rounded-2xl p-6 shadow-sm space-y-4 animate-fade-in">
											<!-- Top row: Index & Box Nilai Otomatis Sistem -->
											<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 border-b border-border pb-3">
												<div class="flex items-center gap-2">
													<span class="px-2.5 py-1 rounded-lg bg-muted text-xs font-bold text-foreground">
														No. {index + 1}
													</span>
													<span class="text-xs text-muted-foreground font-semibold">
														Menjodohkan ({question.points} Poin)
													</span>
												</div>

												<!-- Box Nilai Otomatis -->
												<div class="flex items-center gap-2">
													<div class="flex items-center gap-1.5 px-3 py-1.5 rounded-xl border bg-muted/40">
														<span class="text-xs uppercase font-bold text-muted-foreground">Nilai:</span>
														<span class="font-mono font-bold text-sm text-foreground">{question.student_score ?? 0}</span>
														<span class="text-xs text-muted-foreground font-semibold">/ {question.points} Max</span>
													</div>
													<span class="px-2.5 py-1 rounded-lg text-xs font-bold border flex items-center gap-1
														{question.student_score === question.points
															? 'bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 border-emerald-500/20' 
															: question.student_score > 0
																? 'bg-amber-500/10 text-amber-600 dark:text-amber-400 border-amber-500/20'
																: 'bg-red-500/10 text-red-600 dark:text-red-400 border-red-500/20'}">
														<Sparkles class="w-3 h-3" />
														<span>{question.student_score === question.points ? 'Sempurna (Sistem)' : question.student_score > 0 ? 'Sebagian Benar' : 'Salah (Sistem)'}</span>
													</span>
												</div>
											</div>

											<!-- Behavioral Insights -->
											<div class="flex flex-wrap gap-x-4 gap-y-1.5 text-xs text-muted-foreground bg-muted/20 border border-border/40 px-3.5 py-2.5 rounded-xl font-medium">
												<span class="flex items-center gap-1.5">
													⏱️ Durasi pengerjaan: <strong class="text-foreground">{question.student_time_spent_seconds || 0} detik</strong>
												</span>
												<span class="text-muted-foreground/30">•</span>
												<span class="flex items-center gap-1.5">
													🚩 Ragu-ragu: <strong class="{question.student_flagged ? 'text-amber-600 font-bold' : 'text-foreground'}">{question.student_flagged ? 'Ya' : 'Tidak'}</strong>
												</span>
												{#if question.student_answered_at}
													<span class="text-muted-foreground/30">•</span>
													<span class="flex items-center gap-1.5">
														📅 Terakhir dijawab: <strong class="text-foreground">{new Date(question.student_answered_at).toLocaleString('id-ID')}</strong>
													</span>
												{/if}
											</div>

											<!-- Question Content -->
											<div class="text-xs text-foreground prose prose-sm dark:prose-invert leading-relaxed">
												{@html question.content}
											</div>

											<!-- Match Pairs Comparison -->
											<div class="space-y-2.5 pt-2">
												<span class="text-xs font-bold text-muted-foreground uppercase">Pasangan yang Benar & Jawaban Siswa:</span>
												{#each question.match_pairs as pair}
													{@const studentMatchedRight = question.student_answer ? parseStored(question.student_answer)?.[pair.left_text] : undefined}
													{@const isMatchCorrect = studentMatchedRight === pair.right_text}
													<div class="flex flex-col sm:flex-row sm:items-center justify-between bg-muted/20 border border-border p-3.5 rounded-xl text-xs gap-3">
														<div class="space-y-0.5 sm:w-1/3">
															<span class="font-medium text-muted-foreground uppercase text-xs">Item Kiri</span>
															<p class="font-bold">{pair.left_text}</p>
														</div>
														
														<div class="space-y-0.5 sm:w-1/3">
															<span class="font-medium text-muted-foreground uppercase text-xs">Kunci Pasangan</span>
															<p class="font-bold text-emerald-600 dark:text-emerald-400">{pair.right_text}</p>
														</div>

														<div class="space-y-0.5 sm:w-1/3 text-right sm:text-left">
															<span class="font-medium text-muted-foreground uppercase text-xs">Jawaban Siswa</span>
															<p class="font-bold {isMatchCorrect ? 'text-emerald-600 dark:text-emerald-400' : 'text-red-500'}">
																{studentMatchedRight || '[Tidak dipilih]'}
															</p>
														</div>
													</div>
												{/each}
											</div>
										</div>
									{/each}
								</div>
							</div>
						{/if}

						<!-- 3. GROUP SOAL URAIAN / ESAI -->
						{#if essayQuestions.length > 0}
							<div class="space-y-4">
								<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 border-b border-border pb-3">
									<div class="flex items-center gap-2.5">
										<div class="p-1.5 bg-amber-500/10 text-amber-600 dark:text-amber-400 rounded-lg border border-amber-500/20">
											<FileText class="w-4 h-4" />
										</div>
										<div>
											<h2 class="text-sm font-bold text-foreground uppercase tracking-wider">
												Bagian III: Soal Uraian / Esai
											</h2>
											<p class="text-xs text-muted-foreground">
												{essayQuestions.length} Soal • Penilaian Manual oleh Guru (Maksimal Sesuai Bobot Soal)
											</p>
										</div>
									</div>
									<div class="flex items-center gap-2 flex-wrap">
										<span class="px-3 py-1 rounded-xl text-xs font-bold border bg-amber-500/10 text-amber-600 dark:text-amber-400 border-amber-500/20">
											Subtotal Esai: {essayEarned} / {essayTotal} Poin
										</span>
									</div>
								</div>

								<div class="space-y-4">
									{#each essayQuestions as question, index}
										<div class="bg-card border border-border rounded-2xl p-6 shadow-sm space-y-4 animate-fade-in">
											<!-- Top row: Index & Box Nilai Input Aktif Guru -->
											<div class="flex flex-col md:flex-row md:items-center justify-between gap-3 border-b border-border pb-3">
												<div class="flex items-center gap-2">
													<span class="px-2.5 py-1 rounded-lg bg-muted text-xs font-bold text-foreground">
														No. {index + 1}
													</span>
													<span class="text-xs text-muted-foreground font-semibold">
														Soal Esai ({question.points} Poin)
													</span>
												</div>

												<!-- Box Nilai Input Aktif Guru -->
												<div class="flex items-center gap-2.5 flex-wrap">
													<div class="flex items-center gap-2 bg-primary/5 border border-primary/20 px-3 py-1.5 rounded-xl">
														<label for="grade_{question.id}" class="text-xs uppercase font-bold text-primary flex items-center gap-1">
															<Award class="w-3.5 h-3.5" />
															<span>Input Nilai:</span>
														</label>
														<input 
															id="grade_{question.id}"
															type="number" 
															min="0" 
															max={question.points}
															bind:value={question.gradeInput}
															placeholder="0"
															class="w-16 px-2 py-0.5 bg-background border border-border rounded-lg text-xs font-bold text-center text-foreground focus:outline-none focus:border-primary"
														/>
														<span class="text-xs text-muted-foreground font-semibold">/ {question.points} Max</span>
													</div>

													<button 
														onclick={() => submitEssayGrade(question)}
														disabled={gradingLoading}
														class="px-4 py-1.5 rounded-xl bg-primary hover:bg-primary/90 text-primary-foreground text-xs font-bold transition-all shadow-sm cursor-pointer flex items-center gap-1.5 disabled:opacity-50"
													>
														<CheckCircle2 class="h-3.5 w-3.5" />
														<span>{gradingLoading ? 'Menyimpan...' : 'Simpan Nilai'}</span>
													</button>

													{#if question.student_score != null}
														<span class="px-2.5 py-1 rounded-lg text-xs font-bold bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 border border-emerald-500/20">
															Tersimpan: {question.student_score} Poin
														</span>
													{:else}
														<span class="px-2.5 py-1 rounded-lg text-xs font-bold bg-amber-500/10 text-amber-600 dark:text-amber-400 border border-amber-500/20 animate-pulse">
															Belum Dinilai
														</span>
													{/if}
												</div>
											</div>

											<!-- Behavioral Insights -->
											<div class="flex flex-wrap gap-x-4 gap-y-1.5 text-xs text-muted-foreground bg-muted/20 border border-border/40 px-3.5 py-2.5 rounded-xl font-medium">
												<span class="flex items-center gap-1.5">
													⏱️ Durasi pengerjaan: <strong class="text-foreground">{question.student_time_spent_seconds || 0} detik</strong>
												</span>
												<span class="text-muted-foreground/30">•</span>
												<span class="flex items-center gap-1.5">
													🚩 Ragu-ragu: <strong class="{question.student_flagged ? 'text-amber-600 font-bold' : 'text-foreground'}">{question.student_flagged ? 'Ya' : 'Tidak'}</strong>
												</span>
												{#if question.student_answered_at}
													<span class="text-muted-foreground/30">•</span>
													<span class="flex items-center gap-1.5">
														📅 Terakhir dijawab: <strong class="text-foreground">{new Date(question.student_answered_at).toLocaleString('id-ID')}</strong>
													</span>
												{/if}
											</div>

											<!-- Question Content -->
											<div class="text-xs text-foreground prose prose-sm dark:prose-invert leading-relaxed">
												{@html question.content}
											</div>

											<!-- Student Answer Box -->
											<div class="space-y-1.5 pt-2">
												<span class="text-xs font-bold text-primary uppercase tracking-wider">Jawaban Siswa:</span>
												<div class="bg-primary/5 border border-primary/15 p-4 rounded-xl">
													<p class="text-xs font-normal text-foreground whitespace-pre-wrap leading-relaxed">
														{question.student_answer || '[Siswa tidak memberikan jawaban untuk soal ini]'}
													</p>
												</div>
											</div>
										</div>
									{/each}
								</div>
							</div>
						{/if}

						{#if !submissionResultDetails.questions || submissionResultDetails.questions.length === 0}
							<div class="text-center py-12 text-muted-foreground text-xs font-medium">
								Tidak ada butir soal dalam lembar ujian ini.
							</div>
						{/if}
					</div>
				{/if}
			</div>
		{:else}
			<!-- Sub-view 1: Session submissions & stats -->
			<div class="space-y-6 w-full animate-fade-in">
				<!-- Header Panel -->
				<div class="bg-card border border-border rounded-2xl p-6 flex flex-col sm:flex-row sm:items-center justify-between gap-4 shadow-sm">
					<div class="flex items-center space-x-4">
						<button 
							onclick={() => activeExamView = null}
							class="bg-muted hover:bg-muted/80 text-foreground p-2.5 rounded-xl border border-border transition-all cursor-pointer">
							<ChevronLeft class="h-5 w-5" />
						</button>
						<div class="space-y-0.5">
							<span class="text-xs font-bold text-primary uppercase tracking-widest">Detail Sesi</span>
							<h1 class="text-xl font-bold text-foreground">
								Detail Hasil & Penilaian
							</h1>
							<p class="text-xs text-muted-foreground font-medium">
								Sesi: <span class="text-foreground font-semibold">{activeExamView.title}</span> • Monitor status ujian dan lakukan penilaian esai.
							</p>
						</div>
					</div>

					<!-- Token Indicator in Session Detail Header -->
					<div class="flex items-center gap-2">
						{#if activeExamView.token}
							<div class="flex items-center gap-2.5 bg-primary/10 border border-primary/25 px-3.5 py-2 rounded-xl">
								<Key class="w-4 h-4 text-primary shrink-0" />
								<div class="flex flex-col">
									<span class="text-xs font-bold uppercase tracking-wider text-muted-foreground">Token Masuk Siswa</span>
									<span class="font-mono font-black text-sm text-primary tracking-widest leading-none">{activeExamView.token}</span>
								</div>
								<button 
									type="button" 
									onclick={() => copyToken(activeExamView!.token!)}
									class="ml-1 p-1.5 hover:bg-primary/20 rounded-lg text-primary transition-all cursor-pointer"
									title="Salin Token">
									<Copy class="w-4 h-4" />
								</button>
								<button 
									type="button" 
									onclick={() => handleRegenerateToken(activeExamView!.id)}
									class="p-1.5 hover:bg-primary/20 rounded-lg text-muted-foreground hover:text-primary transition-all cursor-pointer"
									title="Acak Ulang Token">
									<RefreshCw class="w-4 h-4" />
								</button>
							</div>
						{:else}
							<div class="flex items-center gap-2 bg-muted/60 border border-border px-3.5 py-2 rounded-xl text-xs">
								<Key class="w-4 h-4 text-muted-foreground" />
								<span class="text-muted-foreground">Tanpa Token</span>
								<button 
									type="button" 
									onclick={() => handleRegenerateToken(activeExamView!.id)}
									class="ml-1 text-primary font-bold hover:underline cursor-pointer">
									+ Buat Token
								</button>
							</div>
						{/if}
					</div>
				</div>

				<!-- Statistics Summary Grid -->
				<div class="grid grid-cols-2 md:grid-cols-4 gap-4">
					<div class="bg-card border border-border rounded-2xl p-4 shadow-sm space-y-1">
						<span class="text-xs font-bold text-muted-foreground uppercase tracking-wider">Terdaftar</span>
						<p class="text-2xl font-extrabold text-foreground">{totalRegistered} Siswa</p>
					</div>
					<div class="bg-card border border-border rounded-2xl p-4 shadow-sm space-y-1">
						<span class="text-xs font-bold text-muted-foreground uppercase tracking-wider font-semibold text-blue-500">Mengerjakan</span>
						<p class="text-2xl font-extrabold text-blue-500">{totalStarted} Siswa</p>
					</div>
					<div class="bg-card border border-border rounded-2xl p-4 shadow-sm space-y-1">
						<span class="text-xs font-bold text-muted-foreground uppercase tracking-wider font-semibold text-amber-600">Submitted</span>
						<p class="text-2xl font-extrabold text-amber-600">{totalSubmitted} Siswa</p>
					</div>
					<div class="bg-card border border-border rounded-2xl p-4 shadow-sm space-y-1">
						<span class="text-xs font-bold text-muted-foreground uppercase tracking-wider font-semibold text-emerald-600">Sudah Dinilai</span>
						<p class="text-2xl font-extrabold text-emerald-600">{totalGraded} Siswa</p>
					</div>
				</div>

				<!-- Submissions List Table Card -->
				<div class="bg-card border border-border rounded-2xl shadow-sm overflow-hidden">
					<div class="p-5 border-b border-border bg-muted/10 flex flex-wrap justify-between items-center gap-3">
						<h3 class="text-xs font-bold uppercase tracking-wider text-foreground">Daftar Hasil & Partisipan</h3>
						<div class="flex items-center gap-2">
							<!-- Essay Queue Toggle Button -->
							<button
								onclick={async () => { showEssayQueue = !showEssayQueue; if (showEssayQueue) await loadEssayQueue(); }}
								class="flex items-center gap-1.5 px-3.5 py-1.5 rounded-lg border text-xs font-bold transition-all cursor-pointer
									{showEssayQueue ? 'bg-amber-500/10 text-amber-600 dark:text-amber-400 border-amber-500/30' : 'border-border hover:bg-muted'}"
							>
								<PenLine class="h-3 w-3" />
								<span>Koreksi Essay</span>
							</button>
							<button type="button" onclick={regrade} class="px-3.5 py-1.5 rounded-lg border border-border hover:bg-muted text-xs font-bold cursor-pointer">Hitung Ulang Nilai</button>
							<!-- Export Excel Button -->
							<button
								onclick={exportSubmissions}
								class="flex items-center gap-1.5 px-3.5 py-1.5 rounded-lg border border-emerald-500/30 bg-emerald-500/10 hover:bg-emerald-500/20 text-emerald-600 dark:text-emerald-400 text-xs font-bold transition-all cursor-pointer"
							>
								<Download class="h-3 w-3" />
								<span>Export Excel</span>
							</button>
							<button onclick={loadSubmissions} disabled={submissionsLoading} class="px-3.5 py-1.5 rounded-lg border border-border hover:bg-muted text-xs font-bold transition-all cursor-pointer">
								{submissionsLoading ? 'Memuat ulang...' : 'Muat Ulang Data'}
							</button>
						</div>
					</div>

					<div class="overflow-x-auto w-full">
						<table class="w-full text-left border-collapse text-xs">
							<thead>
								<tr class="border-b border-border bg-muted/20 text-muted-foreground font-bold uppercase tracking-wider select-none">
									<th class="p-4">Nama / Email</th>
									<th class="p-4 text-center">Status</th>
									<th class="p-4">Anti-Cheat Insight</th>
									<th class="p-4">Nilai Akhir</th>
									<th class="p-4 text-right">Aksi</th>
								</tr>
							</thead>
							<tbody class="divide-y divide-border/60">
								{#if submissionsLoading}
									<tr>
										<td colspan="5" class="p-8 text-center text-muted-foreground font-medium">Memuat data peserta...</td>
									</tr>
								{:else if activeSubmissions.length === 0}
									<tr>
										<td colspan="5" class="p-8 text-center text-muted-foreground font-medium">Belum ada peserta yang terdaftar pada sesi ini.</td>
									</tr>
								{:else}
									{#each activeSubmissions.slice((subPage - 1) * 25, subPage * 25) as sub (sub.user_id)}
										<tr class="hover:bg-muted/10 transition-colors">
											<!-- Student Info -->
											<td class="p-4 font-medium">
												<div class="font-bold text-foreground text-sm">{sub.student_name}</div>
												<div class="text-xs text-muted-foreground mt-0.5 font-mono">{sub.student_email}</div>
											</td>

											<!-- Status Badge -->
											<td class="p-4 text-center">
												<span class="px-2.5 py-1 rounded-full text-xs font-extrabold uppercase tracking-widest border shrink-0
													{sub.status === 'registered' ? 'bg-muted text-muted-foreground' : ''}
													{sub.status === 'started' ? 'bg-blue-500/10 text-blue-600 dark:text-blue-400 border-blue-500/20 animate-pulse' : ''}
													{sub.status === 'submitted' ? 'bg-amber-500/10 text-amber-600 dark:text-amber-400 border-amber-500/20' : ''}
													{sub.status === 'graded' ? 'bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 border-emerald-500/20' : ''}
												">
													{sub.status === 'registered' ? 'Terdaftar' : ''}
													{sub.status === 'started' ? 'Mengerjakan' : ''}
													{sub.status === 'submitted' ? 'Submitted' : ''}
													{sub.status === 'graded' ? 'Sudah Dinilai' : ''}
												</span>
											</td>

											<!-- Proctoring Info -->
											<td class="p-4">
												{#if sub.status !== 'registered'}
													<div class="flex flex-col gap-1 text-xs text-muted-foreground">
														<div class="flex items-center gap-1.5">
															<span class="relative flex h-2 w-2">
																<!-- Active heartbeat (within 1 min) -->
																{#if sub.last_heartbeat_at && (new Date().getTime() - new Date(sub.last_heartbeat_at).getTime()) < 60000}
																	<span class="animate-ping absolute inline-flex h-full w-full rounded-full bg-emerald-400 opacity-75"></span>
																	<span class="relative inline-flex rounded-full h-2 w-2 bg-emerald-500"></span>
																{:else}
																	<span class="relative inline-flex rounded-full h-2 w-2 bg-muted-foreground/40"></span>
																{/if}
															</span>
															<span>HB: {sub.last_heartbeat_at ? new Date(sub.last_heartbeat_at).toLocaleTimeString('id-ID') : 'Tidak ada'}</span>
														</div>
														{#if sub.ip_address || sub.user_agent}
															<div class="font-mono text-xs text-muted-foreground line-clamp-1 max-w-[200px]" title="{sub.user_agent}">
																IP: {sub.ip_address || '-'} | {sub.user_agent || '-'}
															</div>
														{/if}
														{#if sub.cheated}
															<span class="px-2 py-0.5 rounded bg-destructive text-destructive-foreground font-black w-fit text-xs">CURANG</span>
														{/if}
														{#if sub.cheat_count > 0}
															<span class="px-2 py-0.5 rounded bg-rose-500/10 text-rose-600 dark:text-rose-400 font-bold border border-rose-500/20 w-fit text-xs mt-0.5">
																⚠️ {sub.cheat_count} Pelanggaran
															</span>
														{/if}
													</div>
												{:else}
													<span class="text-muted-foreground">-</span>
												{/if}
											</td>

											<!-- Final Grade details -->
											<td class="p-4">
												{#if sub.status === 'submitted' || sub.status === 'graded'}
													{#if sub.ungraded_essays > 0}
														<span class="px-2.5 py-1 rounded-full text-xs font-bold bg-amber-500/10 text-amber-600 dark:text-amber-400 border border-amber-500/20 animate-pulse animate-duration-1000">
															Perlu Penilaian Esai ({sub.ungraded_essays})
														</span>
													{:else if sub.total_score !== null}
														<div class="flex items-center gap-2">
															<span class="text-sm font-extrabold text-foreground">{sub.total_score} Poin ({sub.percentage}%)</span>
															<span class="px-1.5 py-0.5 rounded text-xs font-bold border uppercase tracking-wider
																{sub.is_passed 
																	? 'bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 border-emerald-500/20' 
																	: 'bg-red-500/10 text-red-600 dark:text-red-400 border-red-500/20'}">
																{sub.is_passed ? 'Lulus' : 'Gagal'}
															</span>
														</div>
													{:else}
														<span class="text-muted-foreground">Memproses nilai...</span>
													{/if}
												{:else}
													<span class="text-muted-foreground select-none">-</span>
												{/if}
											</td>

											<!-- Actions -->
											<td class="p-4 text-right">
												{#if sub.status === 'submitted' || sub.status === 'graded' || sub.status === 'started'}
													{#if sub.status === 'submitted' || sub.status === 'graded'}
														<button type="button" onclick={() => reopenAttempt(sub)} class="mr-2 px-3 py-2 rounded-xl border border-border text-xs font-bold cursor-pointer hover:bg-muted">Buka Kembali</button>
													{/if}
													<button 
														onclick={() => viewStudentReview(sub)}
														class="px-4 py-2 bg-primary hover:bg-primary/95 text-primary-foreground text-xs font-bold rounded-xl shadow transition-all cursor-pointer">
														{sub.ungraded_essays > 0 ? 'Beri Nilai' : 'Ulas Jawaban'}
													</button>
												{:else}
													<button disabled class="px-4 py-2 bg-muted text-muted-foreground text-xs font-bold rounded-xl border border-border cursor-not-allowed opacity-50">
														Ulas Jawaban
													</button>
												{/if}
											</td>
										</tr>
									{/each}
								{/if}
							</tbody>
						</table>
					</div>
					<Pager total={activeSubmissions.length} bind:page={subPage} />
				</div>

				<!-- Feature 3: Essay Grading Queue Panel -->
				{#if showEssayQueue}
					<div class="bg-card border border-amber-500/30 rounded-2xl shadow-sm overflow-hidden mt-4">
						<div class="p-5 border-b border-amber-500/20 bg-amber-500/5 flex items-center justify-between">
							<div class="flex items-center gap-2">
								<PenLine class="h-4 w-4 text-amber-600" />
								<h3 class="text-xs font-bold uppercase tracking-wider text-foreground">Antrean Koreksi Essay</h3>
								{#if essayQueue.length > 0}
									<span class="px-2 py-0.5 rounded-full text-xs font-bold bg-amber-500/10 text-amber-600 dark:text-amber-400 border border-amber-500/30">
										{essayQueue.filter((e) => e.current_score == null).length} belum dinilai
									</span>
								{/if}
							</div>
							<button onclick={loadEssayQueue} disabled={essayQueueLoading} class="px-3 py-1 rounded-lg border border-border hover:bg-muted text-xs font-bold transition-all cursor-pointer">
								{essayQueueLoading ? 'Memuat...' : 'Refresh'}
							</button>
						</div>

						<div class="p-4 space-y-3">
							{#if essayQueueLoading}
								<p class="text-center text-muted-foreground text-xs py-6">Memuat jawaban essay...</p>
							{:else if essayQueue.length === 0}
								<div class="text-center py-8 text-muted-foreground">
									<CheckCircle2 class="h-8 w-8 mx-auto mb-2 text-emerald-500/50" />
									<p class="text-sm font-semibold">Semua essay sudah dinilai</p>
									<p class="text-xs text-muted-foreground">Tidak ada jawaban essay yang perlu koreksi untuk ujian ini.</p>
								</div>
							{:else}
								{#each essayQueue as item}
									<div class="bg-muted/30 border border-border rounded-xl p-4 space-y-3">
										<div class="flex items-start justify-between gap-4">
											<div class="flex-1 min-w-0">
												<p class="text-xs font-bold text-foreground">{item.student_name ?? '-'} <span class="font-normal text-muted-foreground">({item.student_email ?? '-'})</span></p>
												<p class="text-xs text-muted-foreground mt-0.5">Pertanyaan: <span class="font-semibold text-foreground">{item.question_content ?? '-'}</span></p>
											</div>
											<span class="shrink-0 px-2 py-0.5 rounded text-xs font-bold uppercase
												{item.current_score != null ? 'bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 border border-emerald-500/20' : 'bg-amber-500/10 text-amber-600 dark:text-amber-400 border border-amber-500/20'}">
												{item.current_score != null ? `Dinilai: ${item.current_score}/${item.max_points}` : 'Belum Dinilai'}
											</span>
										</div>

										<!-- Student Answer -->
										<div class="bg-background border border-border rounded-lg p-3">
											<p class="text-xs font-semibold text-muted-foreground mb-1">Jawaban Siswa:</p>
											<p class="text-xs text-foreground whitespace-pre-wrap leading-relaxed">{item.answer_text ?? '(tidak menjawab)'}</p>
										</div>

										<!-- Score Input -->
										<div class="flex items-center gap-3">
											<div class="flex items-center gap-2 flex-1">
												<label for="essay_{item.answer_id}" class="text-xs font-bold text-muted-foreground whitespace-nowrap">Nilai (0–{item.max_points}):</label>
												<input
													type="number"
													id="essay_{item.answer_id}"
													min="0"
													max={item.max_points}
													step="1"
													bind:value={essayScoreInputs[item.answer_id]}
													class="w-24 px-3 py-1.5 rounded-lg border border-border bg-background text-xs font-bold text-center focus:outline-none focus:ring-2 focus:ring-primary/50"
													placeholder="0"
												/>
												<span class="text-xs text-muted-foreground">/ {item.max_points} poin</span>
											</div>
											<button
												onclick={() => submitEssayScore(item)}
												disabled={essaySubmitLoading[item.answer_id]}
												class="flex items-center gap-1.5 px-4 py-1.5 rounded-lg bg-primary hover:bg-primary/90 text-primary-foreground text-xs font-bold transition-all cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed"
											>
												<Save class="h-3 w-3" />
												<span>{essaySubmitLoading[item.answer_id] ? 'Menyimpan...' : 'Simpan Nilai'}</span>
											</button>
										</div>
									</div>
								{/each}
							{/if}
						</div>
					</div>
				{/if}
			</div>
		{/if}
	{/if}
	<!-- CREATION / EDIT MODAL DRAWER OVERLAY -->
	{#if modalOpen}
		<div class="fixed inset-0 bg-black/60 backdrop-blur-sm z-50 flex items-center justify-center p-4">
			<div class="bg-background border border-border rounded-3xl w-full max-w-4xl max-h-[90vh] overflow-hidden flex flex-col shadow-2xl animate-scale-in">
				
				<!-- Header -->
				<div class="p-6 border-b border-border bg-card/50 flex items-center justify-between">
					<div class="flex items-center space-x-3">
						<div class="bg-primary/10 p-2 rounded-xl text-primary">
							<Sparkles class="h-5 w-5" />
						</div>
						<h2 class="text-md font-bold text-foreground">
							{isEditing ? 'Ubah Persiapan Sesi Ujian' : 'Siapkan Sesi Ujian Baru'}
						</h2>
					</div>
					<button 
						onclick={() => modalOpen = false}
						class="text-muted-foreground hover:text-foreground p-2 rounded-xl hover:bg-muted transition-all cursor-pointer">
						<X class="h-5 w-5" />
					</button>
				</div>

				<!-- Navigation Tab Steps -->
				<div class="px-6 border-b border-border bg-card/20 flex space-x-6 text-xs font-bold text-muted-foreground">
					<button 
						onclick={() => activeTab = 'meta'}
						class="py-3.5 border-b-2 transition-all cursor-pointer {activeTab === 'meta' ? 'border-primary text-foreground' : 'border-transparent hover:text-foreground'}">
						1. Parameters & Info
					</button>
					<button 
						onclick={() => activeTab = 'questions'}
						class="py-3.5 border-b-2 transition-all cursor-pointer {activeTab === 'questions' ? 'border-primary text-foreground' : 'border-transparent hover:text-foreground'}">
						2. Select Questions ({selectedQuestions.size})
					</button>
					<button 
						onclick={() => activeTab = 'participants'}
						class="py-3.5 border-b-2 transition-all cursor-pointer {activeTab === 'participants' ? 'border-primary text-foreground' : 'border-transparent hover:text-foreground'}">
						3. Student Registration ({selectedParticipants.size})
					</button>
				</div>

				<!-- Form Content Steps -->
				<div class="flex-grow overflow-y-auto p-6">
					
					<!-- TAB 1: METADATA & INFO -->
					{#if activeTab === 'meta'}
						<div class="space-y-5">
							
							<div class="space-y-4">
								<div class="space-y-1.5">
									<label for="formTitle" class="text-xs font-bold text-muted-foreground uppercase tracking-wide">Judul Sesi Ujian</label>
									<input 
										type="text" 
										id="formTitle"
										bind:value={formTitle}
										placeholder="Contoh: Ujian Tengah Semester Kimia"
										class="w-full px-3.5 py-2.5 bg-muted border border-border rounded-xl text-foreground text-xs focus:outline-none focus:border-primary transition-all"
										required
									/>
								</div>
								
								<div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
									<div class="space-y-1.5">
										<label for="formDuration" class="text-xs font-bold text-muted-foreground uppercase tracking-wide">Durasi (Menit)</label>
										<input 
											type="number" 
											id="formDuration"
											bind:value={formDuration}
											min="10"
											max="300"
											class="w-full px-3.5 py-2.5 bg-muted border border-border rounded-xl text-foreground text-xs focus:outline-none focus:border-primary transition-all"
											required
										/>
									</div>
									
									<div class="space-y-1.5">
										<label for="formPassingScore" class="text-xs font-bold text-muted-foreground uppercase tracking-wide">KKM Kelulusan (%)</label>
										<input 
											type="number" 
											id="formPassingScore"
											bind:value={formPassingScore}
											min="0"
											max="100"
											class="w-full px-3.5 py-2.5 bg-muted border border-border rounded-xl text-foreground text-xs focus:outline-none focus:border-primary transition-all"
											required
										/>
									</div>

									<div class="space-y-1.5">
										<label for="formMaxGrade" class="text-xs font-bold text-muted-foreground uppercase tracking-wide flex items-center justify-between">
											<span>Maksimal Grade</span>
											<span class="text-xs text-primary font-bold lowercase">skor max</span>
										</label>
										<input 
											type="number" 
											id="formMaxGrade"
											bind:value={formMaxGrade}
											min="1"
											max="1000"
											placeholder="100"
											class="w-full px-3.5 py-2.5 bg-muted border border-border rounded-xl text-foreground text-xs font-bold focus:outline-none focus:border-primary transition-all text-primary"
											required
										/>
									</div>
								</div>
								<p class="text-xs text-muted-foreground italic">
									* Nilai akhir = (poin diperoleh ÷ total bobot soal) × Maksimal Grade. KKM dibandingkan sebagai persentase.
								</p>
							</div>

								<div class="grid grid-cols-2 gap-4 pt-3">
									<div class="space-y-1.5">
										<label for="formStartTime" class="text-xs font-bold text-muted-foreground uppercase tracking-wide">Waktu Mulai</label>
										<input 
											type="datetime-local" 
											id="formStartTime"
											bind:value={formStartTime}
											class="w-full px-3.5 py-2.5 bg-muted border border-border rounded-xl text-foreground text-xs focus:outline-none focus:border-primary transition-all"
										/>
									</div>
									<div class="space-y-1.5">
										<label for="formEndTime" class="text-xs font-bold text-muted-foreground uppercase tracking-wide">Waktu Selesai</label>
										<input 
											type="datetime-local" 
											id="formEndTime"
											bind:value={formEndTime}
											class="w-full px-3.5 py-2.5 bg-muted border border-border rounded-xl text-foreground text-xs focus:outline-none focus:border-primary transition-all"
										/>
									</div>
								</div>

								<div class="space-y-1.5 pt-3">
								<label for="formDescription" class="text-xs font-bold text-muted-foreground uppercase tracking-wide">Deskripsi / Petunjuk Ujian</label>
								<textarea 
									id="formDescription"
									bind:value={formDescription}
									rows="3"
									placeholder="Tuliskan petunjuk pengerjaan ujian untuk siswa di sini..."
									class="w-full px-3.5 py-2.5 bg-muted border border-border rounded-xl text-foreground text-xs focus:outline-none focus:border-primary transition-all"
								></textarea>
							</div>

							<!-- Token Setting in Form -->
							<div class="p-4 bg-muted/30 border border-border rounded-2xl space-y-2.5">
								<div class="flex items-center justify-between">
									<div class="space-y-0.5">
										<label for="formToken" class="text-xs font-bold text-foreground flex items-center gap-1.5">
											<Key class="w-3.5 h-3.5 text-primary" />
											<span>Token Akses Ujian (Opsional / Custom)</span>
										</label>
										<p class="text-xs text-muted-foreground">
											Token yang harus dimasukkan siswa saat hendak memulai ujian. Kosongkan jika ingin sistem mengacak otomatis saat publikasi.
										</p>
									</div>
									{#if formToken}
										<span class="px-2 py-0.5 rounded text-xs font-bold bg-primary/10 text-primary border border-primary/20">
											Token Aktif
										</span>
									{/if}
								</div>
								<div class="flex items-center gap-2">
									<div class="relative flex-1">
										<input 
											type="text" 
											id="formToken"
											bind:value={formToken}
											placeholder="Contoh: UTS2026 atau A7B9KZ (kosong = auto)"
											maxlength="10"
											class="w-full px-3.5 py-2.5 bg-muted border border-border rounded-xl text-foreground text-xs font-mono font-bold tracking-widest uppercase focus:outline-none focus:border-primary transition-all"
											oninput={(e) => {
												formToken = (e.currentTarget.value || '').toUpperCase().replace(/[^A-Z0-9]/g, '');
											}}
										/>
									</div>
									<button 
										type="button" 
										onclick={() => formToken = generateRandomToken(6)} 
										class="px-3 py-2.5 bg-secondary hover:bg-secondary/80 text-secondary-foreground text-xs font-bold rounded-xl border border-border flex items-center gap-1.5 transition-all cursor-pointer shrink-0"
										title="Acak 6 digit token">
										<Sparkles class="w-3.5 h-3.5 text-primary" />
										<span>Acak Token</span>
									</button>
									{#if formToken}
										<button 
											type="button" 
											onclick={() => formToken = ''} 
											class="px-3 py-2.5 bg-muted hover:bg-muted/80 text-muted-foreground hover:text-foreground text-xs font-bold rounded-xl border border-border transition-all cursor-pointer shrink-0"
											title="Kosongkan token">
											<span>Kosongkan</span>
										</button>
									{/if}
								</div>
							</div>

							<!-- Integrity Toggles -->
							<div class="grid grid-cols-1 md:grid-cols-2 gap-5 pt-3">
								<!-- Shuffle questions -->
								<div class="flex items-center justify-between p-4 bg-muted/30 border border-border rounded-2xl">
									<div class="space-y-0.5">
										<span class="text-xs font-bold text-foreground">Acak Urutan Soal (Shuffle)</span>
										<p class="text-xs text-muted-foreground">Urutan soal akan diacak berbeda untuk setiap peserta ujian.</p>
									</div>
									<label class="relative inline-flex items-center cursor-pointer">
										<input type="checkbox" bind:checked={formShuffle} class="sr-only peer" />
										<div class="w-9 h-5 bg-muted peer-focus:outline-none rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-border after:border after:rounded-full after:h-4 after:w-4 after:transition-all peer-checked:bg-primary"></div>
									</label>
								</div>

								<!-- Shuffle Options -->
								<div class="flex items-center justify-between p-4 bg-muted/30 border border-border rounded-2xl">
									<div class="space-y-0.5">
										<span class="text-xs font-bold text-foreground">Acak Urutan Jawaban</span>
										<p class="text-xs text-muted-foreground">Urutan pilihan A, B, C, D, E akan diacak untuk setiap peserta.</p>
									</div>
									<label class="relative inline-flex items-center cursor-pointer">
										<input type="checkbox" bind:checked={formShuffleOptions} class="sr-only peer" />
										<div class="w-9 h-5 bg-muted peer-focus:outline-none rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-border after:border after:rounded-full after:h-4 after:w-4 after:transition-all peer-checked:bg-primary"></div>
									</label>
								</div>

								<!-- Lockdown -->
								<div class="flex items-center justify-between p-4 bg-muted/30 border border-border rounded-2xl">
									<div class="space-y-0.5">
										<span class="text-xs font-bold text-foreground">Mode Ujian Terkunci</span>
										<p class="text-xs text-muted-foreground">Layar penuh; keluar 3 kali menutup ujian dan menandai siswa curang.</p>
									</div>
									<label class="relative inline-flex items-center cursor-pointer">
										<input type="checkbox" bind:checked={formLockdown} class="sr-only peer" />
										<div class="w-9 h-5 bg-muted peer-focus:outline-none rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-border after:border after:rounded-full after:h-4 after:w-4 after:transition-all peer-checked:bg-primary"></div>
									</label>
								</div>

								<!-- Max Attempts -->
								<div class="flex flex-col p-4 bg-muted/30 border border-border rounded-2xl gap-2">
									<div class="space-y-0.5">
										<span class="text-xs font-bold text-foreground">Batas Percobaan Ulang</span>
										<p class="text-xs text-muted-foreground">Jumlah maksimal siswa dapat mencoba/mengerjakan kembali ujian ini.</p>
									</div>
									<input 
										type="number" 
										min="1" 
										bind:value={formMaxAttempts} 
										class="w-full px-3 py-1.5 bg-muted border border-border rounded-xl text-foreground text-xs focus:outline-none focus:border-primary transition-all font-mono" 
									/>
								</div>

								<!-- Show Result After -->
								<div class="flex flex-col p-4 bg-muted/30 border border-border rounded-2xl gap-2">
									<div class="space-y-0.5">
										<span class="text-xs font-bold text-foreground">Tampilkan Hasil Ujian Setelah</span>
										<p class="text-xs text-muted-foreground">Kapan siswa diperbolehkan untuk melihat hasil nilai ujian.</p>
									</div>
									<select 
										bind:value={formShowResultAfter} 
										class="w-full px-3 py-1.5 bg-muted border border-border rounded-xl text-foreground text-xs focus:outline-none focus:border-primary transition-all"
									>
										<option value="submit">Siswa Menyelesaikan Ujian (Submit)</option>
										<option value="published">Hasil Dipublikasikan Guru (When Published)</option>
										<option value="never">Jangan Pernah Tampilkan Hasil (Never)</option>
									</select>
								</div>

								<!-- Result Visibility -->
								<div class="flex flex-col p-4 bg-muted/30 border border-border rounded-2xl gap-2 md:col-span-2">
									<div class="space-y-0.5">
										<span class="text-xs font-bold text-foreground">Detail Ulasan Hasil Siswa</span>
										<p class="text-xs text-muted-foreground">Seberapa detail ulasan/lembar pembahasan yang dapat diakses oleh siswa.</p>
									</div>
									<select 
										bind:value={formResultVisibility} 
										class="w-full px-3 py-1.5 bg-muted border border-border rounded-xl text-foreground text-xs focus:outline-none focus:border-primary transition-all"
									>
										<option value="score_only">Hanya Skor Akhir & Status Kelulusan (Score Only)</option>
										<option value="answers">Daftar Pertanyaan & Jawaban Siswa Tanpa Kunci (Questions & Answers)</option>
										<option value="full_review">Ulasan Pembahasan Lengkap Dengan Kunci Jawaban (Full Review)</option>
									</select>
								</div>
							</div>

						</div>
					{/if}

					<!-- TAB 2: SELECT QUESTIONS FROM BANK -->
					{#if activeTab === 'questions'}
						{@const totalSelectedPoints = [...selectedQuestions].reduce((sum, qId) => {
							const override = questionPoints[qId];
							if (override != null && !isNaN(Number(override)) && Number(override) > 0) return sum + Number(override);
							const q = questions.find(item => item.id === qId);
							return sum + (q?.points || 1);
						}, 0)}
						<div class="space-y-4">
							<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
								<div class="relative flex-1">
									<Search class="absolute left-3.5 top-3.5 h-4 w-4 text-muted-foreground" />
									<input 
										type="text" 
										bind:value={questionSearch}
										placeholder="Cari soal berdasarkan isi teks..."
										class="w-full pl-10 pr-4 py-2.5 bg-muted border border-border rounded-xl text-foreground text-xs focus:outline-none focus:border-primary transition-all"
									/>
								</div>
								<div class="flex items-center gap-2 shrink-0 flex-wrap">
									<span class="px-2.5 py-1 rounded-xl text-xs font-bold border bg-muted/40 text-foreground">
										{selectedQuestions.size} Soal Terpilih
									</span>
									<span class="px-2.5 py-1 rounded-xl text-xs font-bold border flex items-center gap-1.5
										{totalSelectedPoints > formMaxGrade 
											? 'bg-amber-500/10 text-amber-600 dark:text-amber-400 border-amber-500/20' 
											: 'bg-primary/10 text-primary border-primary/20'}">
										<Award class="w-3.5 h-3.5" />
										<span>Total Bobot: <strong>{totalSelectedPoints}</strong> / {formMaxGrade} Maks Grade</span>
									</span>
								</div>
							</div>
							{#if totalSelectedPoints > formMaxGrade}
								<div class="p-3 bg-amber-500/10 border border-amber-500/20 rounded-xl text-xs text-amber-700 dark:text-amber-300 flex items-center gap-2">
									<AlertCircle class="w-4 h-4 shrink-0 text-amber-600" />
									<span>Total bobot {totalSelectedPoints} berbeda dari Maksimal Grade {formMaxGrade}. Nilai akhir diskalakan ke {formMaxGrade}.</span>
								</div>
							{/if}

							<!-- Categories List Picker -->
							<div class="border border-border rounded-2xl divide-y divide-border max-h-[350px] overflow-y-auto mb-4">
								{#if categories.length === 0}
									<p class="text-xs text-muted-foreground text-center py-10">Tidak ada kategori bank soal.</p>
								{:else}
									{#each categories as cat}
										{@const catQuestions = questions.filter(q => q.category_id === cat.id)}
										{@const matchingCatQuestions = catQuestions.filter(q => q.content.toLowerCase().includes(questionSearch.toLowerCase()) || q.type.includes(questionSearch.toLowerCase()))}
										{@const allSelected = catQuestions.length > 0 && catQuestions.every(q => selectedQuestions.has(q.id))}
										{@const someSelected = catQuestions.some(q => selectedQuestions.has(q.id))}
										
										{#if questionSearch === '' || matchingCatQuestions.length > 0}
										<div class="flex flex-col">
											<!-- Category Header -->
											<div 
												onclick={() => toggleCategoryExpansion(cat.id)}
												onkeydown={(e) => { if (e.key === 'Enter' || e.key === ' ') toggleCategoryExpansion(cat.id); }}
												role="button"
												tabindex="0"
												class="p-4 flex items-center space-x-3 cursor-pointer hover:bg-muted/30 transition-all bg-muted/5">
												
												<input 
													type="checkbox" 
													checked={allSelected}
													indeterminate={!allSelected && someSelected}
													class="accent-primary h-4 w-4 rounded border-border"
													onclick={(e) => toggleCategorySelection(cat.id, e)} 
												/>

												<div class="flex-1 min-w-0">
													<h3 class="text-xs font-bold text-foreground truncate">{cat.name}</h3>
													<p class="text-xs text-muted-foreground truncate">{cat.description || 'Tidak ada deskripsi'} • {catQuestions.length} Soal</p>
												</div>

												<div class="shrink-0 text-muted-foreground">
													{#if expandedCategories.has(cat.id)}
														<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="lucide lucide-chevron-up"><path d="m18 15-6-6-6 6"/></svg>
													{:else}
														<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="lucide lucide-chevron-down"><path d="m6 9 6 6 6-6"/></svg>
													{/if}
												</div>
											</div>

											<!-- Questions in Category -->
											{#if expandedCategories.has(cat.id)}
												<div class="divide-y divide-border border-t border-border bg-background">
													{#if matchingCatQuestions.length === 0}
														<p class="text-xs text-muted-foreground text-center py-4">Tidak ada soal yang cocok dengan pencarian di kategori ini.</p>
													{:else}
														{#each matchingCatQuestions as q, index}
															<div 
																onclick={() => toggleQuestionSelection(q.id)}
																onkeydown={(e) => { if (e.key === 'Enter' || e.key === ' ') toggleQuestionSelection(q.id); }}
																role="button"
																tabindex="0"
																class="p-3 pl-11 flex items-start space-x-3 cursor-pointer hover:bg-muted/20 transition-all
																	{selectedQuestions.has(q.id) ? 'bg-primary/5' : ''}">
																
																<input 
																	type="checkbox" 
																	checked={selectedQuestions.has(q.id)}
																	readonly
																	class="accent-primary h-3.5 w-3.5 mt-0.5 rounded border-border pointer-events-none"
																/>

																<div class="space-y-1 flex-1 min-w-0">
																	<div class="flex items-center space-x-2 text-xs font-bold uppercase tracking-wider text-muted-foreground">
																		<span class="px-1.5 py-0.5 rounded border border-border">{q.type}</span>
																		<span>• Bobot: {q.points || 1}</span>
																	</div>
																	<div class="text-xs text-foreground line-clamp-2 leading-relaxed pt-0.5">
																		{@html q.content}
																	</div>
																</div>
																{#if selectedQuestions.has(q.id)}
																	<div class="w-20 shrink-0 flex flex-col space-y-1" onclick={(e) => e.stopPropagation()} role="button" tabindex="0" onkeydown={(e) => e.stopPropagation()}>
																		<label for="points_{q.id}" class="text-xs font-bold text-muted-foreground uppercase">Override</label>
																		<input 
																			id="points_{q.id}"
																			type="number" 
																			bind:value={questionPoints[q.id]} 
																			placeholder={String(q.points || 1)} 
																			class="w-full px-2 py-1 bg-background border border-border rounded text-xs focus:outline-none focus:border-primary transition-all text-center"
																		/>
																	</div>
																{/if}
															</div>
														{/each}
													{/if}
												</div>
											{/if}
										</div>
										{/if}
									{/each}
								{/if}
							</div>
						</div>
					{/if}

					<!-- TAB 3: REGISTER PARTICIPANTS (LIST / CSV UPLOAD) -->
					{#if activeTab === 'participants'}
						<div class="space-y-5">
							
							<!-- CSV Dragzone upload -->
							<div class="border-2 border-dashed border-border rounded-2xl p-5 bg-muted/10 hover:bg-muted/20 transition-all text-center flex flex-col items-center justify-center space-y-2 relative">
								<FileSpreadsheet class="h-8 w-8 text-primary" />
								<div>
									<h4 class="text-xs font-bold text-foreground">Daftarkan Peserta via File CSV</h4>
									<p class="text-xs text-muted-foreground mt-0.5">Unggah berkas `.csv` berisi kolom email untuk mencocokkan siswa otomatis.</p>
								</div>
								
								<label class="px-4 py-1.5 bg-primary text-primary-foreground hover:bg-primary/95 text-xs font-bold rounded-xl shadow cursor-pointer transition-all">
									Pilih Berkas CSV
									<input 
										type="file" 
										accept=".csv" 
										class="hidden" 
										onchange={handleCsvUpload} 
									/>
								</label>
							</div>

							<!-- Divider -->
							<div class="flex items-center justify-between text-xs text-muted-foreground font-bold uppercase tracking-widest border-t border-border pt-4">
								<span>Pilih Manual dari Daftar Siswa</span>
								<span>{selectedParticipants.size} Siswa Terpilih</span>
							</div>

							<div class="relative">
								<Search class="absolute left-3.5 top-3.5 h-4 w-4 text-muted-foreground" />
								<input 
									type="text" 
									bind:value={studentSearch}
									placeholder="Cari siswa berdasarkan nama atau email..."
									class="w-full pl-10 pr-4 py-2.5 bg-muted border border-border rounded-xl text-foreground text-xs focus:outline-none focus:border-primary transition-all"
								/>
							</div>

							<!-- Students List Picker -->
							<div class="border border-border rounded-2xl divide-y divide-border max-h-[220px] overflow-y-auto">
								{#if filteredStudents.length === 0}
									<p class="text-xs text-muted-foreground text-center py-8">Tidak ada siswa yang ditemukan.</p>
								{:else}
									{#each filteredStudents.slice((studentPage - 1) * 50, studentPage * 50) as s}
										<div 
											onclick={() => toggleStudentSelection(s.id)}
											onkeydown={(e) => { if (e.key === 'Enter' || e.key === ' ') toggleStudentSelection(s.id); }}
											role="button"
											tabindex="0"
											class="p-3.5 flex items-center justify-between cursor-pointer hover:bg-muted/30 transition-all
												{selectedParticipants.has(s.id) ? 'bg-primary/5' : ''}">
											
											<div class="flex items-center space-x-3 min-w-0">
												<input 
													type="checkbox" 
													checked={selectedParticipants.has(s.id)}
													readonly
													class="accent-primary h-4 w-4 rounded border-border pointer-events-none"
												/>
												<div class="min-w-0">
													<p class="text-xs font-bold text-foreground truncate">{s.name}</p>
													<p class="text-xs text-muted-foreground truncate">{s.email}</p>
												</div>
											</div>

											{#if selectedParticipants.has(s.id)}
												<span class="px-2 py-0.5 bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 text-xs font-extrabold uppercase rounded border border-emerald-500/20">Terdaftar</span>
											{/if}
										</div>
									{/each}
								{/if}
							</div>
			<Pager total={filteredStudents.length} bind:page={studentPage} size={50} />

						</div>
					{/if}

				</div>

				<!-- Actions Footer -->
				<div class="p-6 border-t border-border bg-card/50 flex items-center justify-between">
					<div>
						{#if activeTab !== 'meta'}
							<button 
								onclick={() => activeTab = activeTab === 'participants' ? 'questions' : 'meta'}
								class="px-4 py-2.5 bg-muted border border-border hover:bg-muted/80 text-xs font-bold text-foreground rounded-xl transition-all cursor-pointer">
								Sebelumnya
							</button>
						{/if}
					</div>

					<div class="flex items-center space-x-2">
						<button 
							type="button" 
							onclick={() => modalOpen = false}
							class="px-5 py-2.5 bg-muted border border-border hover:bg-muted/80 text-xs font-bold text-foreground rounded-xl transition-all cursor-pointer">
							Batal
						</button>
						
						{#if activeTab !== 'participants'}
							<button 
								onclick={() => activeTab = activeTab === 'meta' ? 'questions' : 'participants'}
								class="px-5 py-2.5 bg-primary hover:bg-primary/95 text-primary-foreground text-xs font-bold rounded-xl shadow-md transition-all flex items-center space-x-1.5 cursor-pointer">
								<span>Selanjutnya</span>
								<ArrowRight class="h-3.5 w-3.5" />
							</button>
						{:else}
							<button 
								type="button"
								onclick={handleSaveExam}
								class="px-5 py-2.5 bg-primary hover:bg-primary/95 text-primary-foreground text-xs font-bold rounded-xl shadow-md transition-all flex items-center space-x-1.5 cursor-pointer animate-pulse-slow">
								<Save class="h-3.5 w-3.5" />
								<span>Simpan Sesi Ujian</span>
							</button>
						{/if}
					</div>
				</div>

			</div>
		</div>
	{/if}

	<!-- CSV Preview Modal -->
	{#if csvPreview}
		<div class="fixed inset-0 bg-black/60 backdrop-blur-sm z-[60] flex items-center justify-center p-4">
			<div class="bg-background border border-border rounded-2xl w-full max-w-md overflow-hidden flex flex-col shadow-2xl animate-scale-in">
				<div class="p-5 border-b border-border bg-card/50 flex items-center justify-between">
					<h2 class="text-sm font-bold text-foreground">Hasil Import CSV</h2>
					<button onclick={() => csvPreview = null} class="text-muted-foreground hover:text-foreground">
						<X class="h-4 w-4" />
					</button>
				</div>
				<div class="p-5 space-y-4 max-h-[60vh] overflow-y-auto">
					{#if csvPreview.success.length > 0}
						<div class="space-y-2">
							<h3 class="text-xs font-bold text-emerald-600">Berhasil Ditambahkan ({csvPreview.success.length})</h3>
							<div class="text-xs text-muted-foreground bg-muted/30 p-2 rounded-lg border border-border">
								{csvPreview.success.map(u => u.email).join(', ')}
							</div>
						</div>
					{/if}
					{#if csvPreview.not_found.length > 0}
						<div class="space-y-2">
							<h3 class="text-xs font-bold text-red-500">Email Tidak Ditemukan ({csvPreview.not_found.length})</h3>
							<div class="text-xs text-muted-foreground bg-red-500/10 p-2 rounded-lg border border-red-500/20">
								{csvPreview.not_found.join(', ')}
							</div>
						</div>
					{/if}
					{#if csvPreview.duplicate.length > 0}
						<div class="space-y-2">
							<h3 class="text-xs font-bold text-amber-600">Email Duplikat di CSV ({csvPreview.duplicate.length})</h3>
							<div class="text-xs text-muted-foreground bg-amber-500/10 p-2 rounded-lg border border-amber-500/20">
								{csvPreview.duplicate.join(', ')}
							</div>
						</div>
					{/if}
				</div>
				<div class="p-4 border-t border-border bg-card/50 text-right">
					<button onclick={() => csvPreview = null} class="px-4 py-2 bg-primary text-primary-foreground text-xs font-bold rounded-lg hover:bg-primary/90">
						Tutup
					</button>
				</div>
			</div>
		</div>
	{/if}

	<!-- AlertDialog for Delete Confirmation -->
	<AlertDialog.Root bind:open={deleteDialogOpen}>
		<AlertDialog.Content>
			<AlertDialog.Header>
				<AlertDialog.Title>Konfirmasi Hapus</AlertDialog.Title>
				<AlertDialog.Description>
					Apakah Anda yakin ingin menghapus sesi ujian ini? Tindakan ini tidak dapat dibatalkan.
				</AlertDialog.Description>
			</AlertDialog.Header>
			<AlertDialog.Footer>
				<AlertDialog.Cancel onclick={() => deleteDialogOpen = false}>Batal</AlertDialog.Cancel>
				<AlertDialog.Action onclick={handleDeleteConfirm} class="bg-red-600 hover:bg-red-700 text-white">Hapus</AlertDialog.Action>
			</AlertDialog.Footer>
		</AlertDialog.Content>
	</AlertDialog.Root>

	<!-- AlertDialog for Publish Confirmation -->
	<AlertDialog.Root bind:open={publishDialogOpen}>
		<AlertDialog.Content>
			<AlertDialog.Header>
				<AlertDialog.Title>Confirm Publication</AlertDialog.Title>
				<AlertDialog.Description>
					Apakah Anda yakin ingin mempublikasikan sesi ujian ini? Form editing akan dikunci selamanya dan peserta dapat mulai mengakses rute ujian.
				</AlertDialog.Description>
			</AlertDialog.Header>
			<AlertDialog.Footer>
				<AlertDialog.Cancel onclick={() => publishDialogOpen = false}>Batal</AlertDialog.Cancel>
				<AlertDialog.Action onclick={handlePublishConfirm} class="bg-emerald-600 hover:bg-emerald-500 text-white">Publish</AlertDialog.Action>
			</AlertDialog.Footer>
		</AlertDialog.Content>
	</AlertDialog.Root>

	<AlertDialog.Root bind:open={unpublishDialogOpen}>
		<AlertDialog.Content>
			<AlertDialog.Header>
				<AlertDialog.Title>Batalkan Publikasi</AlertDialog.Title>
				<AlertDialog.Description>
					Batalkan publikasi? Ujian akan kembali ke status Draft dan tidak dapat diakses oleh peserta.
				</AlertDialog.Description>
			</AlertDialog.Header>
			<AlertDialog.Footer>
				<AlertDialog.Cancel onclick={() => unpublishDialogOpen = false}>Kembali</AlertDialog.Cancel>
				<AlertDialog.Action onclick={handleUnpublishConfirm} class="bg-amber-600 hover:bg-amber-500 text-white">Batalkan Publikasi</AlertDialog.Action>
			</AlertDialog.Footer>
		</AlertDialog.Content>
	</AlertDialog.Root>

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
