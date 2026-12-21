// Exam lockdown for ordinary browsers. A web page cannot stop someone from leaving it; it can ask
// for fullscreen, notice every departure, report it and let the server end the exam after three.

export type Verdict = { count: number; max: number; strike: boolean; lockdown: boolean; terminated: boolean };

type Options = {
	lockdown: boolean;
	storageKey: string;
	send: (body: { id: string; type: string }) => Promise<Verdict>;
	onVerdict: (verdict: Verdict) => void;
	onFullscreen: (active: boolean) => void;
};

const doc = () => document as Document & { webkitFullscreenElement?: Element; webkitExitFullscreen?: () => void };
const root = () => document.documentElement as HTMLElement & { webkitRequestFullscreen?: () => void };

/** False on iPhone, where only leaving the page can be detected. */
export const fullscreenSupported = () => !!(root().requestFullscreen || root().webkitRequestFullscreen);
export const isFullscreen = () => !!(doc().fullscreenElement || doc().webkitFullscreenElement);

/** Browsers only allow this straight from a click or tap. */
export function enterFullscreen() {
	if (isFullscreen()) return;
	const request = root().requestFullscreen || root().webkitRequestFullscreen;
	try {
		(request?.call(root()) as Promise<void> | undefined)?.catch?.(() => {});
	} catch {
		// Refused: the "return to fullscreen" screen stays up.
	}
}

function exitFullscreen() {
	if (!isFullscreen()) return;
	const exit = doc().exitFullscreen || doc().webkitExitFullscreen;
	(exit?.call(document) as Promise<void> | undefined)?.catch?.(() => {});
}

export function startProctor(options: Options) {
	// One departure raises several events (blur, hidden, fullscreen); count it once until they are back.
	let away = false;
	let wasFullscreen = isFullscreen();
	let flushing: Promise<void> | null = null;
	let stopped = false;
	let blurTimer: ReturnType<typeof setTimeout> | undefined;

	const read = (): { id: string; type: string }[] => JSON.parse(localStorage.getItem(options.storageKey) || '[]');
	const write = (queue: { id: string; type: string }[]) => localStorage.setItem(options.storageKey, JSON.stringify(queue));

	// Reports wait in localStorage, so switching the Wi-Fi off does not hide a departure.
	async function drain() {
		try {
			for (let next = read()[0]; next; next = read()[0]) {
				const verdict = await options.send(next);
				write(read().filter((item) => item.id !== next!.id));
				if (!stopped) options.onVerdict(verdict);
			}
		} catch {
			// Offline or server busy: retried on the next event.
		}
	}
	function flush(): Promise<void> {
		// Cleared after assignment: an empty queue finishes without ever awaiting.
		flushing ??= drain().then(() => {
			flushing = null;
		});
		return flushing;
	}

	function report(type: string) {
		write([...read(), { id: `${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 10)}`, type }]);
		void flush();
	}

	const fullscreenLost = () => options.lockdown && fullscreenSupported() && wasFullscreen && !isFullscreen();

	function check(type: string) {
		const gone = document.hidden || !document.hasFocus() || fullscreenLost();
		if (gone && !away) report(type);
		away = gone;
	}

	const onVisibility = () => {
		check('tab_hidden');
		if (!document.hidden) void flush();
	};
	// Wait a moment: focus moves briefly for native pickers and dialogs.
	const onBlur = () => {
		clearTimeout(blurTimer);
		blurTimer = setTimeout(() => {
			if (document.activeElement?.tagName !== 'SELECT') check('window_blur');
		}, 400);
	};
	const onFocus = () => check('window_blur');
	const onFullscreen = () => {
		check('fullscreen_exit');
		wasFullscreen ||= isFullscreen();
		options.onFullscreen(isFullscreen());
	};
	// Touching the page proves they are back, even when no focus event said so.
	const onInteract = () => {
		if (!document.hidden && !fullscreenLost()) away = false;
	};
	const onClipboard = (event: Event) => {
		if (event.type === 'paste') report('clipboard_paste');
		if (options.lockdown) event.preventDefault();
	};
	const onContextMenu = (event: Event) => event.preventDefault();
	const onUnload = (event: BeforeUnloadEvent) => {
		event.preventDefault();
		event.returnValue = '';
	};

	const listeners: [EventTarget, string, EventListener][] = [
		[document, 'visibilitychange', onVisibility],
		[window, 'blur', onBlur],
		[window, 'focus', onFocus],
		[document, 'pointerdown', onInteract],
		[document, 'mousedown', onInteract],
		[document, 'touchstart', onInteract],
		[document, 'keydown', onInteract],
		[document, 'fullscreenchange', onFullscreen],
		[document, 'webkitfullscreenchange', onFullscreen],
		[window, 'online', () => void flush()],
		[document, 'paste', onClipboard],
		[document, 'copy', onClipboard],
		[document, 'cut', onClipboard],
		[document, 'contextmenu', onContextMenu]
	];
	if (options.lockdown) listeners.push([window, 'beforeunload', onUnload as EventListener]);
	listeners.forEach(([target, name, handler]) => target.addEventListener(name, handler));
	options.onFullscreen(isFullscreen());
	void flush();

	return {
		flush,
		report,
		stop() {
			stopped = true;
			clearTimeout(blurTimer);
			listeners.forEach(([target, name, handler]) => target.removeEventListener(name, handler));
			exitFullscreen();
		}
	};
}
