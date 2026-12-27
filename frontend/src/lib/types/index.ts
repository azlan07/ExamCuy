/**
 * Centralized Type Definitions for cuyexam
 * Aligned with Backend Models & PostgreSQL Schema
 */

export type Role = 'super_admin' | 'admin' | 'teacher' | 'student';

export type User = {
	id: string;
	email: string;
	name: string;
	role: Role;
	class_name?: string;
	is_active?: boolean;
	created_by?: string;
	created_at?: string;
	updated_at?: string;
};


export type QuestionType = 'multiple_choice' | 'multiple_response' | 'true_false' | 'matching' | 'short_answer' | 'essay';

export type School = { name: string; address: string; city: string; headmaster: string; headmaster_nip: string; logo_url: string };

export type Option = {
	id: string;
	question_id?: string;
	label: string;
	text: string;
	is_correct?: boolean;
	sort_order?: number;
};

export type MatchPair = {
	id: string;
	question_id?: string;
	left_text: string;
	right_text: string;
	sort_order?: number;
};

export type Question = {
	id: string;
	created_by?: string;
	type: QuestionType;
	title: string;
	content: string;
	default_points: number;
	tags?: string[];
	is_active: boolean;
	category_id?: string | null;
	is_locked?: boolean;
	options?: Option[];
	match_pairs?: MatchPair[];
	created_at?: string;
	updated_at?: string;
};

export type Category = {
	id: string;
	name: string;
	description?: string;
	question_count?: number;
	is_locked?: boolean;
	created_at?: string;
	updated_at?: string;
};

export type ExamStatus = 'draft' | 'published' | 'closed';

export type ResultVisibility = 'score_only' | 'answers' | 'full_review';
export type ShowResultAfter = 'submit' | 'published' | 'never';

export type Exam = {
	id: string;
	title: string;
	description: string;
	duration: number; // minutes
	created_by?: string;
	status: ExamStatus;
	is_published: boolean;
	token?: string | null;
	passing_score: number;
	max_grade?: number;
	shuffle: boolean;
	shuffle_options: boolean;
	show_score: boolean;
	show_explanation: boolean;
	lockdown: boolean;
	start_time?: string | null;
	end_time?: string | null;
	max_attempts: number;
	show_result_after: ShowResultAfter;
	result_visibility: ResultVisibility;
	attempts_count?: number;
	has_submitted?: boolean;
	questions?: any[];
	participants?: string[];
	created_at?: string;
	updated_at?: string;
};

export type StudentAnswer = {
	id?: string;
	exam_id: string;
	user_id: string;
	question_id: string;
	answer_data: string;
	score?: number | null;
	is_correct?: boolean | null;
	flagged?: boolean;
	answered_at?: string;
	time_spent_seconds?: number;
};

export type AuditLog = {
	id?: string;
	exam_id: string;
	user_id: string;
	user_name?: string;
	user_email?: string;
	event_type: 'tab_hidden' | 'clipboard_paste' | 'devtools_open' | 'window_blur' | string;
	event_data?: any;
	occurred_at: string;
};

export type ProctorStudent = {
	email: string;
	name: string;
	status: 'active' | 'started' | 'blur' | 'idle' | 'disconnected';
	cheatCount: number;
	lastActive: string;
	ipAddress?: string;
	userAgent?: string;
};
