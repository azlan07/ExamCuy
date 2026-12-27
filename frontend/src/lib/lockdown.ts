// Exam lockdown for ordinary browsers. A web page cannot stop someone from leaving it; it can ask
// for fullscreen, notice every departure, report it and let the server end the exam after three.
// The Windows launcher (KioskLauncher.svelte) adds what a page alone cannot do: Alt+Tab and the
// Windows key only reach us in a secure context, and a school LAN runs on plain http.

export type Verdict = { count: number; max: number; strike: boolean; lockdown: boolean; terminated: boolean };

type Options = {
	lockdown: boolean;
	storageKey: string;
	send: (body: { id: string; type: string }) => Promise<Verdict>;
	onVerdict: (verdict: Verdict) => void;
	onFullscreen: (active: boolean) => void;
};

const doc = () => document as Document & { webkitFullscreenElement?: Element; webkitExitFullscreen?: () => void };
/** Chrome and Edge only, and only over https, localhost or the kiosk launcher. */
const keyboard = () => (navigator as Navigator & { keyboard?: { lock?: () => Promise<void>; unlock?: () => void } }).keyboard;
export const keyboardLockSupported = () => !!keyboard()?.lock;
/** Undefined when the browser does not tell. */
export const multipleScreens = () => (screen as Screen & { isExtended?: boolean }).isExtended;

const root = () => document.documentElement as HTMLElement & { webkitRequestFullscreen?: () => void };

/** False on iPhone, where only leaving the page can be detected. */
export const fullscreenSupported = () => !!(root().requestFullscreen || root().webkitRequestFullscreen);
export const isFullscreen = () => !!(doc().fullscreenElement || doc().webkitFullscreenElement);

/** Browsers only allow this straight from a click or tap. */
export function enterFullscreen() {
	if (isFullscreen()) return;
	const request = root().requestFullscreen || root().webkitRequestFullscreen;
	try {
		(request?.call(root()) as Promise<void> | undefined)?.then?.(() => keyboard()?.lock?.()).catch?.(() => {});
	} catch {
		// Refused: the "return to fullscreen" screen stays up.
	}
}

export function exitFullscreen() {
	keyboard()?.unlock?.();
	if (!isFullscreen()) return;
	const exit = doc().exitFullscreen || doc().webkitExitFullscreen;
	(exit?.call(document) as Promise<void> | undefined)?.catch?.(() => {});
}

/** Editing and zoom stay available; everything that opens, prints, searches or inspects does not. */
function forbiddenShortcut(event: KeyboardEvent) {
	const key = (event.key ?? '').toLowerCase(); // autofill sends keydown without a key
	if (/^f\d+$/.test(key) || key === 'printscreen' || key === 'contextmenu') return true;
	if (event.getModifierState('AltGraph')) return false;
	if (event.altKey) return true;
	return (event.ctrlKey || event.metaKey) && key.length === 1 && !'azy+-=0'.includes(key);
}

const inspects = (event: KeyboardEvent) => event.key === 'F12' || (event.ctrlKey && event.shiftKey && /^[ijck]$/i.test(event.key));

const AWAY_REPEAT = 20000;

export function startProctor(options: Options) {
	// One departure raises several events (blur, hidden, fullscreen); count it once until they are back.
	let away = false;
	let wasFullscreen = isFullscreen();
	let flushing: Promise<void> | null = null;
	let stopped = false;
	let blurTimer: ReturnType<typeof setTimeout> | undefined;
	let awayTimer: ReturnType<typeof setInterval> | undefined;
	const lastLogged = new Map<string, number>();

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

	/** For keys that repeat while held down. */
	function reportOnce(type: string) {
		if (Date.now() - (lastLogged.get(type) ?? 0) < 10000) return;
		lastLogged.set(type, Date.now());
		report(type);
	}

	const elsewhere = () => document.hidden || !document.hasFocus();

	// Staying away is not one mistake: without this, a single strike buys unlimited time in another window.
	function watchAbsence() {
		clearInterval(awayTimer);
		if (!options.lockdown) return;
		awayTimer = setInterval(() => {
			if (elsewhere()) report('still_away');
			else clearInterval(awayTimer);
		}, AWAY_REPEAT);
	}

	const fullscreenLost = () => options.lockdown && fullscreenSupported() && wasFullscreen && !isFullscreen();

	function check(type: string) {
		const gone = elsewhere() || fullscreenLost();
		if (gone && !away) {
			report(type);
			watchAbsence();
		}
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
	const onForbidden = (event: Event) => event.preventDefault();
	const onKey = (event: Event) => {
		const e = event as KeyboardEvent;
		// Windows only sends keyup for Print Screen.
		if (e.key === 'PrintScreen') {
			reportOnce('screenshot');
			navigator.clipboard?.writeText('').catch(() => {});
		}
		if (e.type === 'keydown' && inspects(e)) reportOnce('devtools_open');
		if (options.lockdown && forbiddenShortcut(e)) e.preventDefault();
	};
	const onScreens = () => {
		if (multipleScreens()) reportOnce('multi_screen');
	};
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
		[document, 'contextmenu', onForbidden],
		[document, 'dragstart', onForbidden],
		[window, 'keydown', onKey],
		[window, 'keyup', onKey]
	];
	// Old browsers have a Screen that is not an event target.
	if ('isExtended' in screen) listeners.push([screen as unknown as EventTarget, 'change', onScreens]);
	if (options.lockdown) listeners.push([window, 'beforeunload', onUnload as EventListener]);
	listeners.forEach(([target, name, handler]) => target.addEventListener(name, handler));
	options.onFullscreen(isFullscreen());
	onScreens();
	void flush();

	return {
		flush,
		report,
		stop() {
			stopped = true;
			clearTimeout(blurTimer);
			clearInterval(awayTimer);
			listeners.forEach(([target, name, handler]) => target.removeEventListener(name, handler));
			exitFullscreen();
		}
	};
}
