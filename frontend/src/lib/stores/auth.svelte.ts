import { goto } from '$app/navigation';
import { createWebSocket, type WebSocketClient } from '#lib/services/websocket.js';
import { API_BASE_URL, ENDPOINTS, getApiUrl, getWsUrl } from '#lib/config.js';
import type { User } from '#lib/types/index.js';

/** Same browser, same id: lets the server tell a reconnect from a second device. */
function deviceId() {
	let id = localStorage.getItem('cuyexam_device');
	if (!id) {
		id = `${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 10)}`;
		localStorage.setItem('cuyexam_device', id);
	}
	return id;
}

class AuthStore {
	// Svelte 5 state runes
	#token = $state<string | null>(null);
	#refreshToken = $state<string | null>(null);
	#user = $state<User | null>(null);
	#socket: WebSocketClient | null = null;
	#wsConnected = $state<boolean>(false);
	// Pages subscribe here; subscriptions survive socket replacement.
	#handlers = new Map<string, Set<(data: any) => void>>();
	#backendConnected = $state<boolean>(true); // until a check says otherwise

	// Concurrency control for token refreshes
	#isRefreshing = false;
	#refreshPromise: Promise<boolean> | null = null;
	#healthTimer: ReturnType<typeof setInterval> | null = null;

	// Public getters
	get token() { return this.#token; }
	get refreshToken() { return this.#refreshToken; }
	get user() { return this.#user; }
	get isAuthenticated() { return !!this.#token; }
	get wsConnected() { return this.#wsConnected; }
	get backendConnected() { return this.#backendConnected; }

	constructor() {
		if (typeof window !== 'undefined') {
			this.hydrateSession();
			this.startHealthMonitor();
		}
	}

	startHealthMonitor() {
		this.checkBackendConnection();
		if (this.#healthTimer) clearInterval(this.#healthTimer);

		// Poll every 8s only if the document is currently visible (saves battery & network)
		this.#healthTimer = setInterval(() => {
			if (typeof document !== 'undefined' && !document.hidden) {
				this.checkBackendConnection();
			}
		}, 8000);
	}

	async checkBackendConnection() {
		try {
			const controller = new AbortController();
			const timeout = setTimeout(() => controller.abort(), 3500);

			const res = await fetch(ENDPOINTS.HEALTH, {
				signal: controller.signal,
				headers: { 'Accept': 'application/json' }
			});
			clearTimeout(timeout);

			this.#backendConnected = res.ok;
		} catch {
			this.#backendConnected = false;
		}
	}

	hydrateSession() {
		try {
			const savedToken = sessionStorage.getItem('token');
			const savedRefreshToken = sessionStorage.getItem('refresh_token');
			const savedUser = sessionStorage.getItem('user');

			if (savedToken && savedUser) {
				this.#token = savedToken;
				this.#refreshToken = savedRefreshToken;
				this.#user = JSON.parse(savedUser);

				if (savedToken.startsWith('mock_')) {
					this.clearSession();
				} else {
					this.initWebSocket();
				}
			}
		} catch (e) {
			console.error('Failed to hydrate auth session from storage:', e);
		}
	}

	async login(email: string, password: string) {
		let response: Response;
		try {
			response = await fetch(ENDPOINTS.LOGIN, {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ email: email.trim(), password }),
				signal: AbortSignal.timeout(15000)
			});
		} catch {
			throw new Error('Server ujian tidak dapat dihubungi. Periksa jaringan Anda.');
		}
		if (!response.ok) {
			const err = await response.json().catch(() => ({}));
			throw new Error(err.message || `Login gagal (${response.status})`);
		}

		const data = await response.json();
		this.#token = data.token;
		this.#refreshToken = data.refresh_token;
		this.#user = data.user;
		sessionStorage.setItem('token', data.token);
		sessionStorage.setItem('refresh_token', data.refresh_token);
		sessionStorage.setItem('user', JSON.stringify(data.user));

		this.initWebSocket();
		goto(data.user.role === 'student' ? '/student/dashboard' : '/teacher/dashboard');
	}

	/** True when the access token expires within 30 seconds. */
	#tokenExpiring(): boolean {
		try {
			const payload = this.#token!.split('.')[1].replace(/-/g, '+').replace(/_/g, '/');
			return JSON.parse(atob(payload)).exp * 1000 < Date.now() + 30000;
		} catch {
			return true;
		}
	}

	initWebSocket(examId?: string) {
		this.#socket?.disconnect();
		this.#wsConnected = false;

		const socket = createWebSocket(async () => {
			if (this.#tokenExpiring() && !(await this.refreshTokens())) {
				throw new Error('token refresh unavailable');
			}
			return getWsUrl(examId ? { token: this.#token!, exam_id: examId, device: deviceId() } : { token: this.#token! });
		});
		socket.on('connect', () => (this.#wsConnected = true));
		socket.on('disconnect', () => (this.#wsConnected = false));
		for (const type of ['connect', 'student_status', 'cheat_warning', 'force_submit', 'force_submit_ack', 'answer_ack', 'session_replaced', 'time_sync', 'announcement', 'student_progress']) {
			socket.on(type, (data) => this.#handlers.get(type)?.forEach((handler) => handler(data)));
		}
		this.#socket = socket;
	}

	/** Stops reconnecting; the page stays signed in. */
	closeWebSocket() {
		this.#socket?.disconnect();
		this.#socket = null;
		this.#wsConnected = false;
	}

	onWs(type: string, handler: (data: any) => void): () => void {
		if (!this.#handlers.has(type)) this.#handlers.set(type, new Set());
		this.#handlers.get(type)!.add(handler);
		return () => this.#handlers.get(type)?.delete(handler);
	}

	/** Returns false when there is no open socket, so callers know it was only queued. */
	sendWsEvent(type: string, payload: unknown): boolean {
		this.#socket?.send(type, payload);
		return this.#socket?.isConnected() ?? false;
	}

	async refreshTokens(): Promise<boolean> {
		if (this.#isRefreshing) {
			return this.#refreshPromise || Promise.resolve(false);
		}

		this.#isRefreshing = true;
		this.#refreshPromise = (async () => {
			try {
				const rToken = this.#refreshToken;
				if (!rToken) {
					throw new Error('No refresh token available');
				}

				const response = await fetch(ENDPOINTS.REFRESH, {
					method: 'POST',
					headers: { 'Content-Type': 'application/json' },
					body: JSON.stringify({ refresh_token: rToken })
				});

				if (response.status === 401 || response.status === 403) {
					this.logout();
					return false;
				}
				if (!response.ok) {
					throw new Error('Token refresh failed');
				}

				const data = await response.json();
				this.#token = data.token;
				this.#refreshToken = data.refresh_token;

				if (typeof window !== 'undefined') {
					sessionStorage.setItem('token', data.token);
					sessionStorage.setItem('refresh_token', data.refresh_token);
				}

				return true;
			} catch (err) {
				console.error('Failed to refresh tokens:', err);
				return false;
			} finally {
				this.#isRefreshing = false;
				this.#refreshPromise = null;
			}
		})();

		return this.#refreshPromise;
	}

	async authFetch(url: string, options: RequestInit = {}): Promise<Response> {
		const targetUrl = getApiUrl(url);
		options.headers = options.headers || {};

		const applyAuthHeader = () => {
			const authValue = `Bearer ${this.#token}`;
			if (options.headers instanceof Headers) {
				options.headers.set('Authorization', authValue);
			} else if (Array.isArray(options.headers)) {
				const idx = options.headers.findIndex((h) => h[0].toLowerCase() === 'authorization');
				if (idx !== -1) {
					options.headers[idx][1] = authValue;
				} else {
					options.headers.push(['Authorization', authValue]);
				}
			} else {
				(options.headers as Record<string, string>)['Authorization'] = authValue;
			}
		};

		applyAuthHeader();

		let response = await fetch(targetUrl, options);

		if (response.status === 401) {
			if (await this.refreshTokens()) {
				applyAuthHeader();
				return await fetch(targetUrl, options);
			}
			throw new Error('Sesi tidak dapat diperbarui. Periksa jaringan atau login kembali.');
		}

		return response;
	}

	clearSession() {
		this.#socket?.disconnect();
		this.#socket = null;
		this.#token = null;
		this.#refreshToken = null;
		this.#user = null;
		this.#wsConnected = false;
		sessionStorage.removeItem('token');
		sessionStorage.removeItem('refresh_token');
		sessionStorage.removeItem('user');
	}

	/** The server ends every other session of this account and hands this one new tokens. */
	async changePassword(current: string, next: string) {
		const res = await this.authFetch('/api/v1/auth/password', {
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({ current_password: current, new_password: next })
		});
		const data = await res.json().catch(() => ({}));
		if (!res.ok) throw new Error(data.message || 'Kata sandi gagal diganti');
		this.#token = data.token;
		this.#refreshToken = data.refresh_token;
		sessionStorage.setItem('token', data.token);
		sessionStorage.setItem('refresh_token', data.refresh_token);
		this.initWebSocket();
	}

	/** `revoke` ends the session on the server too (all devices). */
	logout(revoke = false) {
		if (revoke && this.#token) {
			fetch(getApiUrl('/api/v1/auth/logout'), { method: 'POST', headers: { Authorization: `Bearer ${this.#token}` }, keepalive: true }).catch(() => {});
		}
		this.clearSession();
		goto('/login');
	}
}

export const authStore = new AuthStore();
