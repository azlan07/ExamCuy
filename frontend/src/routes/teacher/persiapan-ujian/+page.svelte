<script lang="ts">
	let examPage = $state(1);
	import Pager from '#lib/components/Pager.svelte';
	import { onMount } from 'svelte';
	import { authStore, exportToExcel } from '#lib';
	import { getApiUrl } from '#lib/config.js';
	import { apiError, copyText, durationText, questionTypes, toLocalInput } from '#lib/utils.js';
	import { toast } from 'svelte-sonner';
	import * as AlertDialog from '#lib/components/shadcn/ui/alert-dialog/index.ts';
	import { Skeleton } from '#lib/components/shadcn/ui/skeleton/index.ts';
	import { Button, buttonVariants } from '#lib/components/shadcn/ui/button/index.js';
	import Modal from '#lib/components/Modal.svelte';
	import PageHeader from '#lib/components/PageHeader.svelte';
	import ExamAnalysis from '#lib/components/ExamAnalysis.svelte';
	import ParticipantPicker from '#lib/components/ParticipantPicker.svelte';
	import QuestionReview from '#lib/components/QuestionReview.svelte';
	import RichText from '#lib/components/RichText.svelte';
	import { ChevronDown, Copy, CopyPlus, Download, Pencil, Plus, Printer, RefreshCw, Search, Trash2, Undo2 } from 'lucide-svelte';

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
		class_name?: string;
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

	const gradedByTeacher = (q: any) => q.type === 'essay' || q.type === 'short_answer';

	// What the teacher has to grade comes first; numbers follow the exam order.
	function getGroupedQuestions(questions: any[] = []) {
		return [
			{ title: 'Esai dan isian', manual: true, items: questions.filter(gradedByTeacher) },
			{ title: 'Pilihan ganda', manual: false, items: questions.filter((q) => ['multiple_choice', 'multiple_response', 'true_false'].includes(q.type)) },
			{ title: 'Menjodohkan', manual: false, items: questions.filter((q) => q.type === 'matching') }
		]
			.filter((group) => group.items.length)
			.map((group) => ({
				...group,
				earned: group.items.reduce((sum, q) => sum + (q.student_score || 0), 0),
				total: group.items.reduce((sum, q) => sum + (q.points || 0), 0)
			}));
	}

	// Everything but essays is graded on submit, so only an unread essay keeps a score waiting.
	const isDone = (s: any) => s.status === 'submitted' || s.status === 'graded';
	const isFinal = (s: any) => isDone(s) && !s.ungraded_essays;
	const statusOf = (s: any) => statusStyles[isDone(s) ? (isFinal(s) ? 'graded' : 'submitted') : s.status] ?? { label: s.status ?? '-', tone: 'bg-muted' };
	const statusStyles: Record<string, { label: string; tone: string }> = {
		registered: { label: 'Belum mulai', tone: 'bg-muted text-muted-foreground' },
		started: { label: 'Mengerjakan', tone: 'bg-primary/10 text-primary' },
		submitted: { label: 'Menunggu nilai', tone: 'bg-amber-500/12 text-amber-600' },
		graded: { label: 'Sudah dinilai', tone: 'bg-emerald-500/12 text-emerald-600' }
	};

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
	let examTab = $state<'peserta' | 'esai' | 'analisis'>('peserta');
	let essayQueue = $state<any[]>([]);
	let essayQueueLoading = $state(false);
	let essayScoreInputs = $state<Record<string, string>>({});
	let essaySubmitLoading = $state<Record<string, boolean>>({});

	let totalRegistered = $derived(activeSubmissions.length);
	let totalStarted = $derived(activeSubmissions.filter(s => s.status === 'started').length);
	let totalSubmitted = $derived(activeSubmissions.filter((s) => isDone(s) && !isFinal(s)).length);
	let totalGraded = $derived(activeSubmissions.filter(isFinal).length);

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
				throw new Error('Gagal memuat jawaban esai');
			}
		} catch (err: any) {
			showToast(err.message || 'Terjadi kesalahan', 'error');
		} finally {
			essayQueueLoading = false;
		}
	}

	// An empty box is not a zero, and a typed zero is a valid score.
	const readScore = (value: unknown) => (value === '' || value == null ? NaN : Number(value));

	async function submitEssayScore(item: any) {
		const score = readScore(essayScoreInputs[item.answer_id]);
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
				showToast(`Nilai ${score} dari ${item.max_points} disimpan`);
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
	let classFilter = $state('');
	let submissionClasses = $derived([...new Set(activeSubmissions.map((s) => s.class_name).filter(Boolean))]);
	let shownSubmissions = $derived(classFilter ? activeSubmissions.filter((s) => s.class_name === classFilter) : activeSubmissions);

	async function staffAction(path: string, done: string, body?: object) {
		try {
			const res = await authStore.authFetch(getApiUrl(path), { method: 'POST', ...(body && { headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) }) });
			if (!res.ok) throw await apiError(res, 'Permintaan gagal');
			showToast(done, 'success');
			await loadSubmissions();
		} catch (err: any) {
			showToast(err.message, 'error');
		}
	}

	let reopening = $state<any | null>(null);
	let reopenMinutes = $state(15);

	async function reopenAttempt() {
		const sub = reopening;
		reopening = null;
		await staffAction(`/api/v1/exams/${activeExamView!.id}/participants/${sub.user_id}/reopen`, 'Ujian dibuka kembali', { minutes: reopenMinutes || 0 });
	}

	// Remedial and make-up exams reuse the questions and settings for the students who need them.
	let remedialOpen = $state(false);
	let remedialGroups = $state({ failed: true, absent: false });
	let failedStudents = $derived(activeSubmissions.filter((s) => isFinal(s) && s.is_passed === false).map((s) => s.user_id));
	let absentStudents = $derived(activeSubmissions.filter((s) => s.status === 'registered').map((s) => s.user_id));
	let remedialStudents = $derived([...(remedialGroups.failed ? failedStudents : []), ...(remedialGroups.absent ? absentStudents : [])]);

	function openRemedial() {
		remedialGroups = { failed: failedStudents.length > 0, absent: !failedStudents.length && absentStudents.length > 0 };
		remedialOpen = true;
	}

	function buildRemedial() {
		const source = exams.find((e) => e.id === activeExamView!.id) ?? activeExamView!;
		remedialOpen = false;
		copyExam(source, `${remedialGroups.failed ? 'Remedial' : 'Susulan'} ${source.title}`, remedialStudents);
	}

	function regrade() {
		if (!confirm('Hitung ulang nilai semua peserta? Nilai yang diisi guru tetap dipakai.')) return;
		staffAction(`/api/v1/exams/${activeExamView!.id}/regrade`, 'Nilai dihitung ulang');
	}

	function exportSubmissions() {
		if (!shownSubmissions.length) {
			toast.warning('Belum ada peserta untuk diekspor.');
			return;
		}
		exportToExcel(
			shownSubmissions.map((s) => ({
				'Nama': s.student_name ?? '-',
				'Kelas': s.class_name || '-',
				'Email': s.student_email ?? '-',
				'Status': statusOf(s).label,
				'Skor': s.total_score ?? '-',
				'Persentase': s.percentage != null ? `${s.percentage.toFixed(1)}%` : '-',
				'Lulus': s.is_passed ? 'Ya' : 'Tidak',
				'Curang': s.cheated ? 'Ya' : 'Tidak',
				'Pelanggaran': s.cheat_count ?? 0,
				'Waktu Kumpul': s.submitted_at ? new Date(s.submitted_at).toLocaleString('id-ID') : '-'
			})),
			[
				{ header: 'Nama', key: 'Nama', width: 28 },
				{ header: 'Kelas', key: 'Kelas', width: 12 },
				{ header: 'NIS atau email', key: 'Email', width: 32 },
				{ header: 'Status', key: 'Status', width: 14 },
				{ header: 'Skor', key: 'Skor', width: 10 },
				{ header: 'Persentase', key: 'Persentase', width: 14 },
				{ header: 'Lulus', key: 'Lulus', width: 10 },
				{ header: 'Curang', key: 'Curang', width: 10 },
				{ header: 'Pelanggaran', key: 'Pelanggaran', width: 14 },
				{ header: 'Waktu Kumpul', key: 'Waktu Kumpul', width: 24 }
			],
			`rekap_nilai_${activeExamView?.title?.replace(/\s+/g, '_') ?? 'ujian'}${classFilter && `_${classFilter}`}_${new Date().toISOString().slice(0, 10)}.xlsx`
		);
		toast.success('Rekap nilai diunduh.');
	}

	async function viewSubmissions(exam: Exam) {
		activeExamView = exam;
		subPage = 1;
		classFilter = '';
		examTab = 'peserta';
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
				data.questions?.forEach((q: any, i: number) => {
					q.number = i + 1;
					if (gradedByTeacher(q)) q.gradeInput = q.student_score ?? '';
				});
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
		const score = readScore(question.gradeInput);
		if (!Number.isInteger(score) || score < 0 || score > question.points) {
			showToast(`Skor harus bilangan bulat 0 sampai ${question.points}`, 'error');
			return;
		}
		if (!question.student_answer_id) {
			showToast(`Siswa tidak menjawab soal ini, jadi tidak bisa dinilai.`, 'error');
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
				showToast(`Nilai ${score} dari ${question.points} disimpan`);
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
			showToast(err.message, 'error');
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

	// Toggles selection helper
	function toggleQuestionSelection(id: string) {
		if (selectedQuestions.has(id)) {
			selectedQuestions.delete(id);
		} else {
			selectedQuestions.add(id);
		}
		selectedQuestions = new Set(selectedQuestions); // Trigger Svelte reactivity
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
			showToast('Simpan ujian dulu, lalu unggah CSV.', "error");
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

	/** Fills the form from an exam. Without an id it is saved as a new one. */
	function openForm(exam: Partial<Exam>, id = '') {
		isEditing = !!id;
		formId = id;
		formTitle = exam.title ?? '';
		formDescription = exam.description ?? '';
		formDuration = exam.duration ?? 90;
		formPassingScore = exam.passing_score ?? 70;
		formMaxGrade = exam.max_grade ?? 100;
		formShuffle = !!exam.shuffle;
		formShuffleOptions = !!exam.shuffle_options;
		formShowScore = !!exam.show_score;
		formShowExplanation = !!exam.show_explanation;
		formStartTime = exam.start_time ? toLocalInput(exam.start_time) : '';
		formEndTime = exam.end_time ? toLocalInput(exam.end_time) : '';
		formLockdown = exam.lockdown ?? true;
		formMaxAttempts = exam.max_attempts || 1;
		formShowResultAfter = exam.show_result_after || 'published';
		formResultVisibility = exam.result_visibility || 'score_only';
		formToken = exam.token || '';
		selectedQuestions = new Set((exam.questions || []).map((q) => q.question_id));
		questionPoints = {};
		(exam.questions || []).forEach((q) => {
			if (q.points != null) questionPoints[q.question_id] = q.points;
		});
		selectedParticipants = new Set(exam.participants || []);
		activeTab = 'meta';
		modalOpen = true;
	}

	const openCreateForm = () => openForm({});
	const openEditForm = (exam: Exam) => openForm(exam, exam.id);

	/** A copy never inherits the token or the schedule: both belong to the first session. */
	const copyExam = (exam: Exam, title: string, participants: string[] = []) =>
		openForm({ ...exam, title, participants, token: undefined, start_time: undefined, end_time: undefined });

	// Submit Exam Session Save (Create/Update)
	async function handleSaveExam(e: Event) {
		e.preventDefault();
		if (!formTitle.trim()) {
			showToast('Judul ujian masih kosong', 'error');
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
			showToast(isEditing ? 'Perubahan disimpan' : 'Ujian disimpan sebagai draf');
			await loadData();
			modalOpen = false;
			// A remedial is made from another exam's page; show the list where the new draft is.
			if (!isEditing) activeExamView = null;
		} catch (err: any) {
			// The form stays open so nothing typed is lost.
			showToast(err.message, 'error');
		}
	}

	async function handlePublish(examId: string) {
		try {
			const res = await authStore.authFetch(getApiUrl(`/api/v1/exams/${examId}/publish`), {
				method: 'PATCH'
			});

			if (!res.ok) throw await apiError(res, 'Gagal menerbitkan ujian');
			showToast('Ujian terbit', 'success');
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
			showToast('Ujian kembali ke draf', 'success');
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
			showToast(`Token ${token} disalin`, 'success');
		} catch (err) {
			showToast('Token gagal disalin', 'error');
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
			showToast(`Token baru: ${data.token}`, 'success');
			await loadData();
			if (activeExamView && activeExamView.id === examId) {
				activeExamView = { ...activeExamView, token: data.token };
			}
		} catch (err: any) {
			showToast(`Gagal mengacak token: ${err.message}`, 'error');
		}
	}

	async function handlePublishResults(examId: string) {
		try {
			const res = await authStore.authFetch(getApiUrl(`/api/v1/exams/${examId}/publish-results`), {
				method: 'PATCH'
			});
			if (!res.ok) throw await apiError(res, 'Permintaan gagal');
			showToast('Hasil dibagikan ke siswa', 'success');
			await loadData();
		} catch (err: any) {
			showToast(`Gagal membagikan hasil: ${err.message}`, 'error');
		}
	}

	// Delete draft exam
	async function handleDeleteExam(examId: string) {

		try {
			const res = await authStore.authFetch(getApiUrl(`/api/v1/exams/${examId}`), {
				method: 'DELETE'
			});

			if (!res.ok) throw await apiError(res, 'Gagal menghapus ujian');
			showToast('Ujian dihapus');
			await loadData();
		} catch (err: any) {
			showToast(err.message, 'error');
		}
	}
</script>

<svelte:head>
	<title>Ujian | cuyexam</title>
</svelte:head>

{#snippet tokenBox(exam: Exam)}
	{#if exam.token}
		<div class="flex items-center gap-1">
			<span class="mr-1 font-mono text-xl font-bold tracking-[0.12em] text-primary">{exam.token}</span>
			<Button variant="ghost" size="icon-sm" aria-label="Salin token" title="Salin token" onclick={() => copyToken(exam.token!)}><Copy /></Button>
			{#if exam.is_published}
				<Button variant="ghost" size="icon-sm" aria-label="Acak ulang token" title="Acak ulang token" onclick={() => handleRegenerateToken(exam.id)}><RefreshCw /></Button>
			{/if}
		</div>
	{:else if exam.is_published}
		<Button variant="outline" size="sm" onclick={() => handleRegenerateToken(exam.id)}>Buat token</Button>
	{:else}
		<span class="text-sm text-muted-foreground">Token dibuat saat terbit</span>
	{/if}
{/snippet}

{#snippet duplicate(exam: Exam)}
	<Button variant="ghost" size="icon" aria-label="Duplikat ujian" title="Duplikat ujian: soal dan pengaturan sama, peserta dipilih ulang" onclick={() => copyExam(exam, `${exam.title} (salinan)`)}><CopyPlus /></Button>
{/snippet}

<div class="space-y-6">
	{#if !activeExamView}
		<PageHeader title="Ujian" description="Susun ujian dari bank soal, tentukan peserta, terbitkan, lalu nilai hasilnya.">
			{#snippet actions()}<Button onclick={openCreateForm}><Plus /> Buat ujian</Button>{/snippet}
		</PageHeader>

		{#if loading}
			<div class="space-y-4">
				{#each Array(3) as _}<Skeleton class="h-32 w-full rounded-3xl" />{/each}
			</div>
		{:else if exams.length === 0}
			<section class="flex flex-col items-start justify-between gap-4 rounded-3xl border border-dashed border-input p-6 sm:flex-row sm:items-center">
				<div>
					<h2 class="font-semibold">Belum ada ujian</h2>
					<p class="mt-1 text-sm text-muted-foreground">Siapkan soal di Bank soal dulu, lalu buat ujian pertama di sini.</p>
				</div>
				<Button onclick={openCreateForm}>Buat ujian</Button>
			</section>
		{:else}
			<ul class="space-y-4">
				{#each exams.slice((examPage - 1) * 24, examPage * 24) as exam (exam.id)}
					<li class="grid gap-x-8 gap-y-5 rounded-3xl border border-border bg-card p-6 shadow-sm lg:grid-cols-[minmax(0,1fr)_auto_auto] lg:items-center">
						<div class="min-w-0">
							<div class="flex flex-wrap items-center gap-x-3 gap-y-1">
								<h2 class="truncate text-base font-semibold">{exam.title}</h2>
								<span class="rounded-full px-2.5 py-0.5 text-xs font-semibold {exam.is_published ? 'bg-emerald-500/12 text-emerald-600' : 'bg-amber-500/12 text-amber-600'}">{exam.is_published ? 'Terbit' : 'Draf'}</span>
								{#if exam.results_published}<span class="rounded-full bg-primary/10 px-2.5 py-0.5 text-xs font-semibold text-primary">Hasil dibagikan</span>{/if}
							</div>
							<p class="mt-1.5 text-sm text-foreground/90 tabular-nums">
								{exam.questions?.length || 0} soal, {exam.participants?.length || 0} siswa, {exam.duration} menit, KKM {exam.passing_score}%
							</p>
							<p class="mt-0.5 text-xs text-muted-foreground">
								{exam.lockdown ? 'Layar terkunci' : 'Tanpa kunci layar'}{exam.shuffle ? ', soal diacak' : ''}{exam.shuffle_options ? ', pilihan diacak' : ''}, {exam.max_attempts || 1} kali percobaan.
								{exam.show_result_after === 'never' ? 'Hasil tidak ditampilkan ke siswa.' : exam.result_visibility === 'score_only' ? 'Siswa melihat skor saja.' : exam.result_visibility === 'answers' ? 'Siswa melihat jawabannya.' : 'Siswa melihat pembahasan lengkap.'}
								{#if exam.start_time}Mulai {new Date(exam.start_time).toLocaleString('id-ID', { dateStyle: 'medium', timeStyle: 'short' })}.{/if}
							</p>
						</div>

						<div class="lg:min-w-52">{@render tokenBox(exam)}</div>

						<div class="flex flex-wrap items-center gap-2 lg:w-80 lg:justify-end xl:w-[27rem]">
							{#if exam.is_published}
								<Button onclick={() => viewSubmissions(exam)}>Peserta dan nilai</Button>
								{#if !exam.results_published}<Button variant="outline" onclick={() => handlePublishResults(exam.id)}>Bagikan hasil</Button>{/if}
								<Button variant="ghost" size="icon" aria-label="Ubah pengaturan" title="Ubah pengaturan" onclick={() => openEditForm(exam)}><Pencil /></Button>
								{@render duplicate(exam)}
								<Button variant="ghost" size="icon" aria-label="Tarik ke draf" title="Tarik ke draf" onclick={() => promptUnpublish(exam.id)}><Undo2 /></Button>
							{:else}
								<Button onclick={() => promptPublish(exam.id)}>Terbitkan</Button>
								<Button variant="outline" onclick={() => openEditForm(exam)}>Ubah</Button>
								{@render duplicate(exam)}
								<Button variant="ghost" size="icon" aria-label="Hapus ujian" title="Hapus ujian" class="hover:text-destructive" onclick={() => promptDelete(exam.id)}><Trash2 /></Button>
							{/if}
						</div>
					</li>
				{/each}
			</ul>
		{/if}
		<Pager total={exams.length} bind:page={examPage} size={24} />
	{:else if selectedSubmissionUser}
		<PageHeader
			title={selectedSubmissionUser.student_name}
			description="{activeExamView.title}. Semua jenis soal dinilai otomatis, kecuali esai yang dinilai guru."
			onBack={() => {
				selectedSubmissionUser = null;
				submissionResultDetails = null;
			}}
		/>

		{#if detailedReviewLoading && !submissionResultDetails}
			<Skeleton class="h-40 w-full rounded-3xl" />
			<Skeleton class="h-64 w-full rounded-3xl" />
		{:else if !submissionResultDetails}
			<p class="py-16 text-center text-sm text-muted-foreground">Lembar jawaban gagal dimuat. Kembali lalu coba lagi.</p>
		{:else}
			{@const result = submissionResultDetails.result}
			{@const logs = submissionResultDetails.audit_logs ?? []}
			{@const ungraded = (submissionResultDetails.questions ?? []).filter((q: any) => gradedByTeacher(q) && q.student_score == null).length}
			<section class="flex flex-col gap-6 rounded-3xl border border-border bg-card p-6 shadow-sm sm:flex-row sm:items-center sm:gap-10 sm:p-8">
				<div class="shrink-0">
					<p class="text-sm text-muted-foreground">Skor</p>
					<p class="mt-1 text-5xl font-bold tracking-tight tabular-nums">{result.total_score}<span class="text-xl font-semibold text-muted-foreground"> / {submissionResultDetails.max_grade || activeExamView.max_grade || 100}</span></p>
					<p class="mt-2 text-sm font-semibold {result.is_passed ? 'text-emerald-600' : 'text-destructive'}">
						{result.is_passed ? 'Lulus' : 'Belum lulus'} <span class="font-normal text-muted-foreground">({result.percentage.toLocaleString('id-ID')}%, KKM {submissionResultDetails.passing_score}%)</span>
					</p>
				</div>
				<div class="min-w-0 flex-1 sm:border-l sm:border-border sm:pl-10">
					<h2 class="text-sm font-semibold">Catatan pengawasan</h2>
					{#if logs.length === 0}
						<p class="mt-2 text-sm text-muted-foreground">Tidak ada pelanggaran yang tercatat.</p>
					{:else}
						<ol class="mt-2 max-h-40 space-y-1.5 overflow-y-auto pr-2 text-sm">
							{#each logs as log}
								<li class="flex gap-3">
									<time class="shrink-0 pt-px text-xs text-muted-foreground tabular-nums">{new Date(log.occurred_at).toLocaleString('id-ID', { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit', second: '2-digit' })}</time>
									<span>{log.event_data?.message || log.event_data?.event || (typeof log.event_data === 'string' ? log.event_data : log.event_type)}</span>
								</li>
							{/each}
						</ol>
					{/if}
				</div>
			</section>

			{#each getGroupedQuestions(submissionResultDetails.questions) as group}
				<section class="space-y-4" aria-label={group.title}>
					<div class="flex flex-wrap items-baseline justify-between gap-x-6 gap-y-1 pt-2">
						<h2 class="text-lg font-semibold">{group.title} <span class="text-sm font-normal text-muted-foreground">{group.items.length} soal</span></h2>
						<p class="text-sm text-muted-foreground tabular-nums">
							{#if group.manual && ungraded > 0}<span class="mr-3 font-semibold text-amber-600">{ungraded} belum dinilai</span>{/if}
							<span class="font-semibold text-foreground">{group.earned}</span> dari {group.total} poin
						</p>
					</div>
					{#each group.items as question (question.id)}
						<article class="rounded-3xl border border-border bg-card p-5 shadow-sm sm:p-7">
							<header class="flex flex-wrap items-center justify-between gap-x-4 gap-y-3">
								<h3 class="text-sm font-semibold">Soal {question.number} <span class="font-normal text-muted-foreground">{questionTypes[question.type] ?? question.type}</span></h3>
								{#if group.manual}
									<form class="flex items-center gap-2" onsubmit={(e) => { e.preventDefault(); submitEssayGrade(question); }}>
										<label for="grade_{question.id}" class="text-sm {question.student_score == null ? 'font-semibold text-amber-600' : 'text-muted-foreground'}">{question.student_score == null ? 'Belum dinilai' : 'Nilai'}</label>
										<input id="grade_{question.id}" type="number" min="0" max={question.points} bind:value={question.gradeInput} placeholder="0" class="field w-20 text-center font-semibold tabular-nums" />
										<span class="text-sm text-muted-foreground tabular-nums">dari {question.points}</span>
										<Button type="submit" disabled={gradingLoading}>{gradingLoading ? 'Menyimpan...' : 'Simpan nilai'}</Button>
									</form>
								{:else}
									<p class="flex items-center gap-3 text-sm">
										<span class="text-muted-foreground tabular-nums">{question.student_score ?? 0} dari {question.points} poin</span>
										<span class="rounded-full px-3 py-1 text-xs font-semibold {question.student_score >= question.points ? 'bg-emerald-500/12 text-emerald-600' : question.student_score > 0 ? 'bg-amber-500/12 text-amber-600' : 'bg-red-500/12 text-destructive'}">{question.student_score >= question.points ? 'Benar' : question.student_score > 0 ? 'Sebagian benar' : 'Salah'}</span>
									</p>
								{/if}
							</header>
							<QuestionReview q={question} reviewed owner="Jawaban siswa" />
							<p class="mt-4 text-xs text-muted-foreground">
								Dikerjakan {durationText(question.student_time_spent_seconds || 0)}{question.student_flagged ? ', ditandai ragu-ragu' : ''}{question.student_answered_at ? `, terakhir dijawab ${new Date(question.student_answered_at).toLocaleString('id-ID')}` : ''}
							</p>
						</article>
					{/each}
				</section>
			{:else}
				<p class="py-12 text-center text-sm text-muted-foreground">Ujian ini tidak punya soal.</p>
			{/each}
		{/if}
	{:else}
		<PageHeader title={activeExamView.title} description="Status peserta, nilai, koreksi esai, dan analisis soal." onBack={() => (activeExamView = null)}>
			{#snippet actions()}
				<Button variant="outline" href="/teacher/cetak/{activeExamView!.id}"><Printer /> Cetak</Button>
				<Button variant="outline" disabled={!failedStudents.length && !absentStudents.length} onclick={openRemedial}><CopyPlus /> Buat remedial</Button>
				<div class="flex items-center gap-3 rounded-xl border border-border bg-card py-1 pr-1 pl-4">
					<span class="text-sm text-muted-foreground">Token</span>
					{@render tokenBox(activeExamView!)}
				</div>
			{/snippet}
		</PageHeader>

		<dl class="grid grid-cols-2 divide-border rounded-3xl border border-border bg-card shadow-sm sm:grid-cols-4 sm:divide-x">
			{#each [['Terdaftar', totalRegistered], ['Mengerjakan', totalStarted], ['Menunggu nilai', totalSubmitted], ['Sudah dinilai', totalGraded]] as [label, value]}
				<div class="px-6 py-4">
					<dt class="text-sm text-muted-foreground">{label}</dt>
					<dd class="text-2xl font-bold tabular-nums">{value}</dd>
				</div>
			{/each}
		</dl>

		<div class="flex gap-1 overflow-x-auto border-b border-border" role="tablist" aria-label="Bagian ujian">
			{#each [['peserta', 'Peserta'], ['esai', 'Koreksi esai'], ['analisis', 'Statistik dan analisis soal']] as [id, label]}
				<button type="button" role="tab" aria-selected={examTab === id} onclick={() => { examTab = id as typeof examTab; if (id === 'esai') loadEssayQueue(); }}
					class="border-b-2 px-4 py-3 text-sm font-semibold whitespace-nowrap transition-ui {examTab === id ? 'border-primary text-foreground' : 'border-transparent text-muted-foreground hover:text-foreground'}">{label}</button>
			{/each}
		</div>

		{#if examTab === 'peserta'}
		<section class="overflow-hidden rounded-3xl border border-border bg-card shadow-sm" aria-labelledby="participants-title">
			<div class="flex flex-wrap items-center justify-between gap-3 border-b border-border py-3 pr-4 pl-6">
				<div class="flex items-center gap-4">
					<h2 id="participants-title" class="font-semibold">Peserta</h2>
					{#if submissionClasses.length > 1}
						<select aria-label="Kelas" bind:value={() => classFilter, (v) => { classFilter = v; subPage = 1; }} class="field min-h-9 w-auto py-1">
							<option value="">Semua kelas</option>
							{#each submissionClasses as name}<option value={name}>{name}</option>{/each}
						</select>
					{/if}
				</div>
				<div class="flex flex-wrap items-center gap-2">
					<Button variant="outline" size="sm" onclick={regrade}>Hitung ulang nilai</Button>
					<Button variant="outline" size="sm" onclick={exportSubmissions}><Download /> Ekspor Excel</Button>
					<Button variant="ghost" size="sm" disabled={submissionsLoading} onclick={loadSubmissions}><RefreshCw /> Muat ulang</Button>
				</div>
			</div>

			<div class="relative overflow-x-auto">
				<table class="w-full min-w-[46rem] text-left text-sm">
					<thead class="border-b border-border text-xs text-muted-foreground">
						<tr>
							<th class="px-6 py-3 font-semibold">Siswa</th>
							<th class="px-4 py-3 font-semibold">Status</th>
							<th class="px-4 py-3 font-semibold">Pengawasan</th>
							<th class="px-4 py-3 font-semibold">Nilai</th>
							<th class="px-6 py-3"><span class="sr-only">Aksi</span></th>
						</tr>
					</thead>
					<tbody class="divide-y divide-border">
						{#each shownSubmissions.slice((subPage - 1) * 25, subPage * 25) as sub (sub.user_id)}
							{@const done = isDone(sub)}
							<tr class="transition-ui hover:bg-muted/40">
								<td class="px-6 py-3.5">
									<p class="font-semibold">{sub.student_name}</p>
									<p class="text-xs text-muted-foreground">{sub.class_name ? `${sub.class_name}, ` : ''}{sub.student_email}</p>
								</td>
								<td class="px-4 py-3.5 whitespace-nowrap">
									<span class="rounded-full px-2.5 py-1 text-xs font-semibold {statusOf(sub).tone}">{statusOf(sub).label}</span>
								</td>
								<td class="px-4 py-3.5">
									{#if sub.status === 'registered'}
										<span class="text-muted-foreground">-</span>
									{:else}
										<div class="flex flex-wrap items-center gap-1.5">
											{#if sub.cheated}<span class="rounded-md bg-destructive px-2 py-0.5 text-xs font-bold text-destructive-foreground">CURANG</span>{/if}
											{#if sub.cheat_count > 0}<span class="rounded-md bg-red-500/12 px-2 py-0.5 text-xs font-semibold text-destructive">{sub.cheat_count} pelanggaran</span>
											{:else}<span class="text-sm">Bersih</span>{/if}
										</div>
										<p class="mt-0.5 text-xs text-muted-foreground tabular-nums" title={sub.user_agent}>
											{sub.last_heartbeat_at ? `Aktif terakhir ${new Date(sub.last_heartbeat_at).toLocaleTimeString('id-ID')}` : 'Belum terhubung'}{sub.ip_address ? `, ${sub.ip_address}` : ''}
										</p>
									{/if}
								</td>
								<td class="px-4 py-3.5 whitespace-nowrap">
									{#if !done}
										<span class="text-muted-foreground">-</span>
									{:else if sub.ungraded_essays > 0}
										<span class="font-semibold text-amber-600">{sub.ungraded_essays} esai belum dinilai</span>
									{:else if sub.total_score !== null}
										<p class="font-semibold">{sub.total_score} <span class="font-normal text-muted-foreground">({sub.percentage?.toLocaleString('id-ID')}%)</span></p>
										<p class="text-xs font-semibold {sub.is_passed ? 'text-emerald-600' : 'text-destructive'}">{sub.is_passed ? 'Lulus' : 'Belum lulus'}</p>
									{:else}
										<span class="text-muted-foreground">Dihitung...</span>
									{/if}
								</td>
								<td class="px-6 py-3.5">
									<div class="flex justify-end gap-2">
										{#if done}<Button variant="ghost" size="sm" onclick={() => { reopening = sub; reopenMinutes = 15; }}>Buka kembali</Button>{/if}
										<Button variant={sub.ungraded_essays > 0 && done ? 'default' : 'outline'} size="sm" disabled={sub.status === 'registered'} onclick={() => viewStudentReview(sub)}>{sub.ungraded_essays > 0 && done ? 'Beri nilai' : 'Lihat jawaban'}</Button>
									</div>
								</td>
							</tr>
						{:else}
							<tr><td colspan="5" class="px-6 py-14 text-center text-muted-foreground">{submissionsLoading ? 'Memuat peserta...' : 'Belum ada peserta. Tambahkan lewat Ubah pengaturan ujian.'}</td></tr>
						{/each}
					</tbody>
				</table>
			</div>
			<Pager total={shownSubmissions.length} bind:page={subPage} />
		</section>
		{:else if examTab === 'analisis'}
			<ExamAnalysis examId={activeExamView.id} title={activeExamView.title} passing={activeExamView.passing_score} submissions={activeSubmissions} />
		{:else}
			<section class="rounded-3xl border border-border bg-card shadow-sm" aria-labelledby="essay-title">
				<div class="flex items-center justify-between gap-3 border-b border-border py-3 pr-4 pl-6">
					<h2 id="essay-title" class="font-semibold">Koreksi esai <span class="ml-1 text-sm font-normal text-muted-foreground">{essayQueue.filter((e) => e.current_score == null).length} belum dinilai</span></h2>
					<Button variant="ghost" size="sm" disabled={essayQueueLoading} onclick={loadEssayQueue}><RefreshCw /> Muat ulang</Button>
				</div>
				{#if essayQueue.length === 0}
					<p class="px-6 py-14 text-center text-sm text-muted-foreground">{essayQueueLoading ? 'Memuat jawaban esai...' : 'Belum ada jawaban esai untuk ujian ini.'}</p>
				{:else}
					<ul class="divide-y divide-border">
						{#each essayQueue as item (item.answer_id)}
							<li class="grid gap-x-8 gap-y-4 px-6 py-5 lg:grid-cols-[minmax(0,1fr)_auto]">
								<div class="min-w-0">
									<p class="font-semibold">{item.student_name ?? '-'} <span class="text-xs font-normal text-muted-foreground">{item.student_email ?? ''}</span></p>
									<RichText html={item.question_content} class="mt-1 text-sm text-muted-foreground" />
									<p class="mt-3 max-w-[70ch] rounded-2xl bg-muted p-4 text-sm leading-relaxed whitespace-pre-wrap">{item.answer_text || 'Tidak dijawab'}</p>
								</div>
								<form class="flex items-center gap-2 lg:self-start" onsubmit={(e) => { e.preventDefault(); submitEssayScore(item); }}>
									<label for="essay_{item.answer_id}" class="text-sm {item.current_score == null ? 'font-semibold text-amber-600' : 'text-muted-foreground'}">{item.current_score == null ? 'Belum dinilai' : 'Nilai'}</label>
									<input type="number" id="essay_{item.answer_id}" min="0" max={item.max_points} step="1" bind:value={essayScoreInputs[item.answer_id]} placeholder="0" class="field w-20 text-center font-semibold tabular-nums" />
									<span class="text-sm text-muted-foreground tabular-nums">dari {item.max_points}</span>
									<Button type="submit" disabled={essaySubmitLoading[item.answer_id]}>{essaySubmitLoading[item.answer_id] ? 'Menyimpan...' : 'Simpan nilai'}</Button>
								</form>
							</li>
						{/each}
					</ul>
				{/if}
			</section>
		{/if}
	{/if}
</div>

{#snippet toggle(id: string, title: string, text: string, get: () => boolean, set: (v: boolean) => void)}
	<label for={id} class="flex cursor-pointer items-center justify-between gap-6 px-4 py-3.5">
		<span>
			<span class="block text-sm font-semibold">{title}</span>
			<span class="block text-xs text-muted-foreground">{text}</span>
		</span>
		<input {id} type="checkbox" role="switch" class="switch" bind:checked={get, set} />
	</label>
{/snippet}

<Modal bind:open={modalOpen} wide title={isEditing ? 'Ubah ujian' : 'Buat ujian'}>
	<div class="-mx-6 -mt-6 mb-6 flex gap-1 overflow-x-auto border-b border-border px-5" role="tablist" aria-label="Langkah">
		{#each [['meta', 'Pengaturan'], ['questions', `Soal (${selectedQuestions.size})`], ['participants', `Peserta (${selectedParticipants.size})`]] as [id, label], i}
			<button type="button" role="tab" aria-selected={activeTab === id} onclick={() => (activeTab = id as typeof activeTab)}
				class="flex items-center gap-2.5 border-b-2 px-3 py-3.5 text-sm font-semibold whitespace-nowrap transition-ui {activeTab === id ? 'border-primary text-foreground' : 'border-transparent text-muted-foreground hover:text-foreground'}">
				<span class="bubble h-6 w-6 text-xs" data-filled={activeTab === id}>{i + 1}</span>{label}
			</button>
		{/each}
	</div>

	{#if activeTab === 'meta'}
		<div class="space-y-6">
			<div>
				<label for="formTitle" class="mb-1.5 block text-sm font-semibold">Judul ujian</label>
				<input type="text" id="formTitle" bind:value={formTitle} placeholder="Ujian Tengah Semester Kimia" class="field" required />
			</div>
			<div>
				<label for="formDescription" class="mb-1.5 block text-sm font-semibold">Petunjuk untuk siswa</label>
				<textarea id="formDescription" bind:value={formDescription} rows="3" placeholder="Misalnya: kerjakan dengan jujur, boleh memakai kertas buram." class="field"></textarea>
			</div>

			<div class="grid gap-4 sm:grid-cols-3">
				<div>
					<label for="formDuration" class="mb-1.5 block text-sm font-semibold">Durasi (menit)</label>
					<input type="number" id="formDuration" bind:value={formDuration} min="10" max="300" class="field" required />
				</div>
				<div>
					<label for="formPassingScore" class="mb-1.5 block text-sm font-semibold">KKM (%)</label>
					<input type="number" id="formPassingScore" bind:value={formPassingScore} min="0" max="100" class="field" required />
				</div>
				<div>
					<label for="formMaxGrade" class="mb-1.5 block text-sm font-semibold">Skor maksimal</label>
					<input type="number" id="formMaxGrade" bind:value={formMaxGrade} min="1" max="1000" placeholder="100" class="field" required />
				</div>
				<p class="text-xs text-muted-foreground sm:col-span-3">Nilai akhir = poin diperoleh dibagi total bobot soal, dikali skor maksimal. KKM dibandingkan sebagai persentase.</p>
			</div>

			<div class="grid gap-4 sm:grid-cols-2">
				<div>
					<label for="formStartTime" class="mb-1.5 block text-sm font-semibold">Waktu mulai</label>
					<input type="datetime-local" id="formStartTime" bind:value={formStartTime} class="field" />
				</div>
				<div>
					<label for="formEndTime" class="mb-1.5 block text-sm font-semibold">Waktu selesai</label>
					<input type="datetime-local" id="formEndTime" bind:value={formEndTime} class="field" />
				</div>
				<p class="text-xs text-muted-foreground sm:col-span-2">Kosongkan bila siswa boleh mulai kapan saja setelah ujian terbit.</p>
			</div>

			<div>
				<label for="formToken" class="mb-1.5 block text-sm font-semibold">Token</label>
				<div class="flex gap-2">
					<input type="text" id="formToken" bind:value={formToken} placeholder="Otomatis" maxlength="10" class="field max-w-60 font-mono font-semibold tracking-widest uppercase placeholder:font-sans placeholder:font-normal placeholder:tracking-normal placeholder:normal-case"
						oninput={(e) => {
							formToken = (e.currentTarget.value || '').toUpperCase().replace(/[^A-Z0-9]/g, '');
						}} />
					<Button variant="outline" class="h-11" onclick={() => (formToken = generateRandomToken(6))}>Acak</Button>
				</div>
				<p class="mt-1.5 text-xs text-muted-foreground">Siswa memasukkan token ini untuk mulai. Bila kosong, token dibuat saat ujian terbit.</p>
			</div>

			<div class="divide-y divide-border rounded-2xl border border-border">
				{@render toggle('formLockdown', 'Kunci layar', 'Ujian berjalan layar penuh. Keluar 3 kali menutup ujian dan menandai siswa curang.', () => formLockdown, (v) => (formLockdown = v))}
				{@render toggle('formShuffle', 'Acak urutan soal', 'Tiap siswa mendapat urutan soal yang berbeda.', () => formShuffle, (v) => (formShuffle = v))}
				{@render toggle('formShuffleOptions', 'Acak urutan pilihan', 'Pilihan A sampai E diacak untuk tiap siswa.', () => formShuffleOptions, (v) => (formShuffleOptions = v))}
			</div>

			<div class="grid gap-4 sm:grid-cols-3">
				<div>
					<label for="formMaxAttempts" class="mb-1.5 block text-sm font-semibold">Batas percobaan</label>
					<input id="formMaxAttempts" type="number" min="1" bind:value={formMaxAttempts} class="field" />
				</div>
				<div>
					<label for="formShowResultAfter" class="mb-1.5 block text-sm font-semibold">Hasil tampil ke siswa</label>
					<select id="formShowResultAfter" bind:value={formShowResultAfter} class="field">
						<option value="submit">Setelah dikumpulkan</option>
						<option value="published">Setelah dibagikan guru</option>
						<option value="never">Tidak ditampilkan</option>
					</select>
				</div>
				<div>
					<label for="formResultVisibility" class="mb-1.5 block text-sm font-semibold">Isi hasil</label>
					<select id="formResultVisibility" bind:value={formResultVisibility} disabled={formShowResultAfter === 'never'} class="field">
						<option value="score_only">Skor dan kelulusan</option>
						<option value="answers">Skor dan jawaban siswa</option>
						<option value="full_review">Lengkap dengan kunci</option>
					</select>
				</div>
			</div>
		</div>
	{:else if activeTab === 'questions'}
		{@const totalSelectedPoints = [...selectedQuestions].reduce((sum, qId) => {
			const override = Number(questionPoints[qId]);
			return sum + (override > 0 ? override : questions.find((item) => item.id === qId)?.points || 1);
		}, 0)}
		<div class="space-y-4">
			<div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
				<div class="relative flex-1">
					<Search class="pointer-events-none absolute top-3.5 left-3.5 h-4 w-4 text-muted-foreground" />
					<input type="search" aria-label="Cari soal" bind:value={questionSearch} placeholder="Cari isi soal" class="field pl-10" />
				</div>
				<p class="text-sm text-muted-foreground tabular-nums"><span class="font-semibold text-foreground">{selectedQuestions.size}</span> soal terpilih, total bobot <span class="font-semibold text-foreground">{totalSelectedPoints}</span></p>
			</div>
			{#if totalSelectedPoints > formMaxGrade}
				<p class="rounded-xl bg-amber-500/12 px-4 py-3 text-sm text-amber-600">Total bobot melebihi skor maksimal. Nilai akhir otomatis diskalakan ke {formMaxGrade}.</p>
			{/if}

			<div class="divide-y divide-border overflow-hidden rounded-2xl border border-border">
				{#each categories as cat (cat.id)}
					{@const catQuestions = questions.filter((q) => q.category_id === cat.id)}
					{@const matching = catQuestions.filter((q) => q.content.toLowerCase().includes(questionSearch.toLowerCase()) || q.type.includes(questionSearch.toLowerCase()))}
					{@const picked = catQuestions.filter((q) => selectedQuestions.has(q.id)).length}
					{@const expanded = expandedCategories.has(cat.id)}
					{#if questionSearch === '' || matching.length > 0}
						<div>
							<div class="flex items-center gap-1 bg-muted/40 pl-4">
								<input type="checkbox" aria-label="Pilih semua soal {cat.name}" checked={catQuestions.length > 0 && picked === catQuestions.length} indeterminate={picked > 0 && picked < catQuestions.length} disabled={catQuestions.length === 0} class="h-5 w-5 shrink-0 accent-primary" onclick={(e) => toggleCategorySelection(cat.id, e)} />
								<button type="button" aria-expanded={expanded} onclick={() => toggleCategoryExpansion(cat.id)} class="flex min-w-0 flex-1 items-center justify-between gap-4 py-3.5 pr-4 pl-3 text-left">
									<span class="min-w-0">
										<span class="block truncate text-sm font-semibold">{cat.name}</span>
										<span class="block truncate text-xs text-muted-foreground tabular-nums">{picked ? `${picked} dari ` : ''}{catQuestions.length} soal{picked ? ' dipilih' : ''}</span>
									</span>
									<ChevronDown class="h-4 w-4 shrink-0 text-muted-foreground transition-ui {expanded ? 'rotate-180' : ''}" />
								</button>
							</div>
							{#if expanded}
								<ul class="divide-y divide-border border-t border-border">
									{#each matching as q (q.id)}
										{@const selected = selectedQuestions.has(q.id)}
										<li class="flex items-start gap-4 px-4 py-3 {selected ? 'bg-primary/5' : ''}">
											<label class="flex min-w-0 flex-1 cursor-pointer items-start gap-3">
												<input type="checkbox" checked={selected} onchange={() => toggleQuestionSelection(q.id)} class="mt-0.5 h-5 w-5 shrink-0 accent-primary" />
												<span class="min-w-0">
													<RichText as="span" compact html={q.content} class="line-clamp-2" />
													<span class="mt-0.5 block text-xs text-muted-foreground">{questionTypes[q.type] ?? q.type}, bobot {q.points || 1}</span>
												</span>
											</label>
											{#if selected}
												<div class="w-24 shrink-0">
													<label for="points_{q.id}" class="mb-1 block text-xs text-muted-foreground">Bobot di sini</label>
													<input id="points_{q.id}" type="number" min="1" bind:value={questionPoints[q.id]} placeholder={String(q.points || 1)} class="field min-h-9 py-1 text-center" />
												</div>
											{/if}
										</li>
									{:else}
										<li class="px-4 py-6 text-center text-sm text-muted-foreground">Belum ada soal di kategori ini.</li>
									{/each}
								</ul>
							{/if}
						</div>
					{/if}
				{:else}
					<p class="px-6 py-12 text-center text-sm text-muted-foreground">Bank soal masih kosong. Buat kategori dan soal dulu di menu Bank soal.</p>
				{/each}
			</div>
		</div>
	{:else}
		<div class="space-y-4">
			<ParticipantPicker {students} bind:selected={selectedParticipants} />

			<div class="flex flex-wrap items-center justify-between gap-3 rounded-2xl bg-muted/60 px-4 py-3.5">
				<div>
					<p class="text-sm font-semibold">Pilih lewat file CSV</p>
					<p class="text-xs text-muted-foreground">{formId ? 'File berisi NIS atau email siswa yang sudah terdaftar.' : 'Simpan ujian dulu, lalu buka lagi untuk mengunggah CSV.'}</p>
				</div>
				<label class={buttonVariants({ variant: 'outline' }) + (formId ? ' cursor-pointer' : ' pointer-events-none opacity-50')}>
					Pilih file
					<input type="file" accept=".csv" class="sr-only" disabled={!formId} onchange={handleCsvUpload} />
				</label>
			</div>
		</div>
	{/if}

	{#snippet footer()}
		{#if activeTab !== 'meta'}
			<Button variant="ghost" class="mr-auto" onclick={() => (activeTab = activeTab === 'participants' ? 'questions' : 'meta')}>Sebelumnya</Button>
		{/if}
		{#if activeTab !== 'participants'}
			<Button variant="outline" onclick={() => (activeTab = activeTab === 'meta' ? 'questions' : 'participants')}>Selanjutnya</Button>
		{/if}
		{#if isEditing || activeTab === 'participants'}<Button onclick={handleSaveExam}>Simpan ujian</Button>{/if}
	{/snippet}
</Modal>

<Modal bind:open={() => csvPreview !== null, (v) => { if (!v) csvPreview = null; }} title="Hasil unggah CSV">
	{#if csvPreview}
		<div class="space-y-5 text-sm">
			{#each [['Ditambahkan', csvPreview.success.map((u) => u.email), 'text-emerald-600'], ['NIS atau email tidak ditemukan', csvPreview.not_found, 'text-destructive'], ['Dobel di file', csvPreview.duplicate, 'text-amber-600']] as [string, string[], string][] as [label, emails, tone]}
				{#if emails.length > 0}
					<div>
						<h3 class="font-semibold {tone}">{label} ({emails.length})</h3>
						<p class="mt-1 break-words text-muted-foreground">{emails.join(', ')}</p>
					</div>
				{/if}
			{/each}
		</div>
	{/if}
</Modal>

<Modal bind:open={() => reopening !== null, (v) => { if (!v) reopening = null; }} title="Buka kembali ujian {reopening?.student_name ?? ''}">
	<form id="reopen-form" onsubmit={(e) => { e.preventDefault(); reopenAttempt(); }} class="space-y-4 text-sm">
		<p>Jawaban yang sudah tersimpan tetap ada. Tanda curang dan nilainya dihapus, lalu dihitung lagi saat siswa mengumpulkan.</p>
		<div>
			<label for="reopen-minutes" class="mb-1.5 block font-semibold">Waktu minimal (menit)</label>
			<input id="reopen-minutes" type="number" min="0" max="600" bind:value={reopenMinutes} class="field w-32" />
			<p class="mt-1.5 text-xs text-muted-foreground">Bila sisa waktu siswa kurang dari ini, waktunya ditambah.</p>
		</div>
	</form>
	{#snippet footer()}
		<Button variant="outline" onclick={() => (reopening = null)}>Batal</Button>
		<Button type="submit" form="reopen-form">Buka ujian</Button>
	{/snippet}
</Modal>

<Modal bind:open={remedialOpen} title="Buat remedial atau susulan" description="Ujian baru dengan soal dan pengaturan yang sama. Semuanya masih bisa diubah sebelum disimpan.">
	<div class="divide-y divide-border rounded-2xl border border-border">
		{#each [['failed', 'Belum lulus', 'Nilainya di bawah KKM', failedStudents.length], ['absent', 'Belum mengerjakan', 'Tidak hadir saat ujian', absentStudents.length]] as [key, title, text, count]}
			<label class="flex cursor-pointer items-center gap-4 px-4 py-3.5 {count ? '' : 'pointer-events-none opacity-50'}">
				<input type="checkbox" disabled={!count} bind:checked={remedialGroups[key as 'failed' | 'absent']} class="h-5 w-5 shrink-0 accent-primary" />
				<span class="flex-1"><span class="block text-sm font-semibold">{title}</span><span class="block text-xs text-muted-foreground">{text}</span></span>
				<span class="text-sm font-semibold tabular-nums">{count} siswa</span>
			</label>
		{/each}
	</div>
	{#snippet footer()}
		<Button variant="outline" onclick={() => (remedialOpen = false)}>Batal</Button>
		<Button disabled={!remedialStudents.length} onclick={buildRemedial}>Lanjut dengan {remedialStudents.length} siswa</Button>
	{/snippet}
</Modal>

{#snippet confirmDialog(title: string, text: string, action: string, run: () => void, danger = false)}
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title>{title}</AlertDialog.Title>
			<AlertDialog.Description>{text}</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel>Batal</AlertDialog.Cancel>
			<AlertDialog.Action onclick={run} class={danger ? 'bg-destructive text-destructive-foreground hover:bg-destructive/90' : ''}>{action}</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
{/snippet}

<AlertDialog.Root bind:open={deleteDialogOpen}>
	{@render confirmDialog('Hapus ujian ini?', 'Ujian yang dihapus tidak bisa dikembalikan. Soalnya tetap ada di bank soal.', 'Hapus', handleDeleteConfirm, true)}
</AlertDialog.Root>
<AlertDialog.Root bind:open={publishDialogOpen}>
	{@render confirmDialog('Terbitkan ujian ini?', 'Siswa yang terdaftar langsung bisa melihat ujian dan memulainya dengan token, sesuai jadwal.', 'Terbitkan', handlePublishConfirm)}
</AlertDialog.Root>
<AlertDialog.Root bind:open={unpublishDialogOpen}>
	{@render confirmDialog('Tarik ujian ke draf?', 'Siswa tidak bisa membuka ujian ini sampai diterbitkan lagi.', 'Tarik ke draf', handleUnpublishConfirm)}
</AlertDialog.Root>
