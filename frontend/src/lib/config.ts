/**
 * Centralized Configuration for the cuyexam frontend
 * Supports local development, Docker, LAN testing, and production deployments.
 */

// Detect API base URL from environment or dynamic window origin
function resolveApiBaseUrl(): string {
	if (typeof import.meta !== 'undefined' && import.meta.env?.VITE_API_BASE_URL) {
		return import.meta.env.VITE_API_BASE_URL.replace(/\/+$/, '');
	}

	if (typeof window !== 'undefined') {
		const { protocol, hostname, port } = window.location;
		// If running via Vite dev server (port 5173), default to backend port 8080 on the same host
		if (port === '5173') {
			return `${protocol}//${hostname}:8080`;
		}
		// In production/containerized environments, use same origin or relative path
		return window.location.origin;
	}

	return 'http://localhost:8080';
}

function resolveWsBaseUrl(): string {
	if (typeof import.meta !== 'undefined' && import.meta.env?.VITE_WS_BASE_URL) {
		return import.meta.env.VITE_WS_BASE_URL.replace(/\/+$/, '');
	}

	if (typeof window !== 'undefined') {
		const { protocol, hostname, port } = window.location;
		const wsProto = protocol === 'https:' ? 'wss:' : 'ws:';
		if (port === '5173') {
			return `${wsProto}//${hostname}:8080/api/v1/ws`;
		}
		return `${wsProto}//${window.location.host}/api/v1/ws`;
	}

	return 'ws://localhost:8080/api/v1/ws';
}

export const API_BASE_URL = resolveApiBaseUrl();
export const WS_BASE_URL = resolveWsBaseUrl();

/**
 * Build a fully qualified API URL from a relative path or return existing full URL
 */
export function getApiUrl(path: string): string {
	if (path.startsWith('http://') || path.startsWith('https://')) {
		return path;
	}
	const normalizedPath = path.startsWith('/') ? path : `/${path}`;
	return `${API_BASE_URL}${normalizedPath}`;
}

/**
 * Build WebSocket URL with optional query parameters
 */
export function getWsUrl(params?: Record<string, string>): string {
	if (!params || Object.keys(params).length === 0) {
		return WS_BASE_URL;
	}
	const searchParams = new URLSearchParams(params);
	const separator = WS_BASE_URL.includes('?') ? '&' : '?';
	return `${WS_BASE_URL}${separator}${searchParams.toString()}`;
}

/**
 * Standard API Route Endpoints
 */
export const ENDPOINTS = {
	HEALTH: getApiUrl('/api/health'),
	LOGIN: getApiUrl('/api/v1/auth/login'),
	REFRESH: getApiUrl('/api/v1/auth/refresh'),
	USERS: getApiUrl('/api/v1/users'),
	STUDENTS: getApiUrl('/api/v1/students'),
	EXAMS: getApiUrl('/api/v1/exams'),
	QUESTIONS: getApiUrl('/api/v1/questions'),
	QUESTION_CATEGORIES: getApiUrl('/api/v1/question-categories'),
	PROCTOR_ACTIVE: getApiUrl('/api/v1/exams/proctor/active'),
	PROCTOR_AUDIT_LOGS: getApiUrl('/api/v1/exams/proctor/audit-logs'),
	ESSAY_GRADING: getApiUrl('/api/v1/exams/grading/essays'),
	SUBMIT_SCORE: getApiUrl('/api/v1/exams/grading/submit'),
};
