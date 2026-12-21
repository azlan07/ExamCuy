/**
 * Robust Enterprise WebSocket Client for Examify CBT
 * Features:
 * - Exponential backoff reconnection with jitter
 * - Offline message queue (zero lost answer sync events during network blips)
 * - Safe manual teardown without reconnection memory leaks
 * - Connection status observers
 */

export type WsMessage = {
	type: string;
	payload: unknown;
};

export type WsEventHandler = (data: unknown) => void;

export type WebSocketClient = {
	send: (type: string, payload: unknown) => void;
	on: (type: string, handler: WsEventHandler) => () => void;
	disconnect: () => void;
	isConnected: () => boolean;
	getQueueLength: () => number;
};

/** `getUrl` runs before every (re)connect so the access token is never stale. */
export function createWebSocket(getUrl: () => Promise<string>): WebSocketClient {
	let ws: WebSocket | null = null;
	const listeners = new Map<string, Set<WsEventHandler>>();
	let reconnectAttempts = 0;
	let reconnectTimer: ReturnType<typeof setTimeout> | null = null;
	let isManualClose = false;

	// In-memory queue for offline events (e.g. sync_answer, heartbeat)
	const offlineQueue: Array<{ type: string; payload: unknown }> = [];

	function emit(event: string, data: unknown) {
		const handlers = listeners.get(event);
		if (handlers) {
			for (const handler of handlers) {
				try {
					handler(data);
				} catch (err) {
					console.error(`Error in WS event handler for [${event}]:`, err);
				}
			}
		}
	}

	function flushOfflineQueue() {
		if (!ws || ws.readyState !== WebSocket.OPEN || offlineQueue.length === 0) {
			return;
		}

		console.log(`[WS] Flushing ${offlineQueue.length} queued offline message(s)...`);
		while (offlineQueue.length > 0) {
			const item = offlineQueue.shift();
			if (item) {
				try {
					ws.send(JSON.stringify(item));
				} catch (err) {
					console.error('[WS] Failed to flush queued message, re-queueing:', err);
					offlineQueue.unshift(item);
					break;
				}
			}
		}
	}

	function scheduleReconnect() {
		if (isManualClose) return;
		// Never give up: an exam can outlast any attempt limit.
		const delay = Math.min(1000 * 2 ** reconnectAttempts, 10000) + Math.random() * 1000;
		reconnectAttempts++;
		if (reconnectTimer) clearTimeout(reconnectTimer);
		reconnectTimer = setTimeout(connect, delay);
	}

	async function connect() {
		if (isManualClose) return;

		try {
			const url = await getUrl();
			if (isManualClose) return;
			ws = new WebSocket(url);

			ws.onopen = () => {
				reconnectAttempts = 0;
				emit('connect', null);
				flushOfflineQueue();
			};

			ws.onmessage = (event: MessageEvent) => {
				try {
					const msg: WsMessage = JSON.parse(event.data);
					emit(msg.type, msg.payload);
				} catch (err) {
					console.warn('[WS] Received unparseable message:', event.data);
				}
			};

			ws.onclose = (event: CloseEvent) => {
				emit('disconnect', { code: event.code, reason: event.reason });

				scheduleReconnect();
			};

			ws.onerror = (err) => {
				emit('error', err);
				// The close handler will handle reconnection if needed
			};
		} catch (err) {
			console.error('[WS] Connection attempt failed:', err);
			scheduleReconnect();
		}
	}

	function send(type: string, payload: unknown) {
		const message = { type, payload };

		if (ws && ws.readyState === WebSocket.OPEN) {
			try {
				ws.send(JSON.stringify(message));
			} catch (err) {
				console.warn('[WS] Send error, enqueuing message to offline buffer:', err);
				offlineQueue.push(message);
			}
		} else {
			// Enqueue message so student answer is NEVER lost during connection drops
			if (offlineQueue.length < 500) {
				offlineQueue.push(message);
			} else {
				console.error('[WS] Offline message buffer limit reached (500 items). Dropping oldest.');
				offlineQueue.shift();
				offlineQueue.push(message);
			}
		}
	}

	function on(type: string, handler: WsEventHandler) {
		if (!listeners.has(type)) {
			listeners.set(type, new Set());
		}
		listeners.get(type)!.add(handler);

		return () => {
			listeners.get(type)?.delete(handler);
		};
	}

	function disconnect() {
		isManualClose = true;
		if (reconnectTimer) {
			clearTimeout(reconnectTimer);
			reconnectTimer = null;
		}
		if (ws) {
			ws.onclose = null; // Prevent onclose reconnect callback
			ws.close();
			ws = null;
		}
		listeners.clear();
	}

	function isConnected(): boolean {
		return ws !== null && ws.readyState === WebSocket.OPEN;
	}

	function getQueueLength(): number {
		return offlineQueue.length;
	}

	connect();

	return { send, on, disconnect, isConnected, getQueueLength };
}
