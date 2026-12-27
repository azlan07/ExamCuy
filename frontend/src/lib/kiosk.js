/**
 * Windows launcher for exam computers: opens cuyexam in the browser's kiosk mode, with its own profile.
 * On plain http the browser only grants the keyboard lock (Alt+Tab, Windows key) to an origin that is
 * named on the command line, which is why the address is baked into the file.
 * @param {string} origin e.g. "http://192.168.1.10"
 */
export function kioskScript(origin) {
	const flags = [
		'--kiosk',
		'--edge-kiosk-type=fullscreen',
		'--user-data-dir="%LocalAppData%\\cuyexam"',
		'--no-first-run',
		'--no-default-browser-check',
		'--disable-extensions',
		'--disable-pinch',
		'--overscroll-history-navigation=0',
		...(origin.startsWith('http:') ? [`--unsafely-treat-insecure-origin-as-secure=${origin}`] : []),
		`"${origin}/login"`
	];
	return [
		'@echo off',
		'rem cuyexam: jalankan file ini di komputer siswa. Keluar: Alt+F4.',
		'setlocal',
		'set "APP="',
		'for %%P in (',
		'  "%ProgramFiles%\\Google\\Chrome\\Application\\chrome.exe"',
		'  "%ProgramFiles(x86)%\\Google\\Chrome\\Application\\chrome.exe"',
		'  "%LocalAppData%\\Google\\Chrome\\Application\\chrome.exe"',
		'  "%ProgramFiles(x86)%\\Microsoft\\Edge\\Application\\msedge.exe"',
		'  "%ProgramFiles%\\Microsoft\\Edge\\Application\\msedge.exe"',
		') do if not defined APP if exist "%%~P" set "APP=%%~P"',
		'if not defined APP (',
		'  echo Chrome atau Edge tidak ditemukan. Pasang salah satunya, lalu coba lagi.',
		'  pause',
		'  exit /b 1',
		')',
		`start "" "%APP%" ${flags.join(' ')}`,
		''
	].join('\r\n');
}
