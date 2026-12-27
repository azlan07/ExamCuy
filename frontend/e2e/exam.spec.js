import { test, expect } from '@playwright/test';

const password = 'password123';

async function api(request, path, token, data, method = data ? 'POST' : 'GET') {
	const res = await request.fetch('/api/v1' + path, { method, data, headers: token ? { Authorization: `Bearer ${token}` } : {} });
	expect(res.ok(), `${method} ${path}: ${await res.text()}`).toBeTruthy();
	return res.json();
}

async function signIn(browser, email, pass = password, viewport = { width: 1280, height: 800 }) {
	const page = await (await browser.newContext({ viewport, acceptDownloads: true })).newPage();
	page.on('pageerror', (e) => {
		throw e;
	});
	page.on('dialog', (d) => d.accept());
	await page.goto('/login');
	await page.fill('#email', email);
	await page.fill('input[type=password]', pass);
	await page.click('button[type=submit]');
	await page.waitForURL((u) => !u.pathname.startsWith('/login'));
	return page;
}

const noSideScroll = async (page) => expect(await page.evaluate(() => document.documentElement.scrollWidth - innerWidth)).toBeLessThanOrEqual(1);

// The browser's own "tab hidden" state cannot be driven from a test.
const setHidden = (page, hidden) =>
	page.evaluate((value) => {
		Object.defineProperty(document, 'hidden', { configurable: true, get: () => value });
		document.dispatchEvent(new Event('visibilitychange'));
	}, hidden);

test('import, author, lockdown three strikes, reopen, submit, export', async ({ browser, request }) => {
	const admin = await signIn(browser, 'admin@e2e.test', 'adminpass123');
	const adminToken = (await api(request, '/auth/login', null, { email: 'admin@e2e.test', password: 'adminpass123' })).token;
	await api(request, '/users', adminToken, { email: 'guru@e2e.test', name: 'Bu Guru', role: 'teacher', password });

	await test.step('bulk import students from CSV', async () => {
		await admin.goto('/admin/users');
		const rows = Array.from({ length: 30 }, (_, i) => `Siswa ${i + 1};siswa${i + 1}@e2e.test;${password}`);
		await admin.setInputFiles('#student-csv', { name: 'siswa.csv', mimeType: 'text/csv', buffer: Buffer.from(['nama;email;password', ...rows, 'Tanpa Email;;x'].join('\r\n')) });
		await expect(admin.getByText('30 siswa dibuat, 1 baris ditolak.')).toBeVisible();
		await expect(admin.getByText('Halaman 1 dari 2')).toBeVisible();
	});

	const teacher = await signIn(browser, 'guru@e2e.test');
	await test.step('create a category and a question in the UI', async () => {
		await teacher.goto('/teacher/bank-soal');
		await teacher.getByRole('button', { name: 'Tambah kategori' }).first().click();
		await teacher.fill('#catName', 'Kategori Uji');
		await teacher.getByRole('button', { name: 'Simpan kategori' }).click();
		await teacher.getByRole('button', { name: 'Kategori Uji', exact: true }).click();
		await teacher.getByRole('button', { name: 'Tambah soal' }).first().click();
		await teacher.locator('.ProseMirror').first().fill('Berapa 2 + 2?');
		const options = teacher.getByPlaceholder(/Tuliskan jawaban untuk opsi/);
		await expect(options.first()).toBeVisible();
		for (let i = 0; i < (await options.count()); i++) await options.nth(i).fill(i === 0 ? 'Empat' : `Salah ${i}`);
		await teacher.locator('input[name=key]').first().check();
		await teacher.getByRole('button', { name: 'Simpan soal' }).click();
		await expect(teacher.getByRole('region', { name: 'Daftar soal' }).getByText('Berapa 2 + 2?')).toBeVisible();
	});

	const teacherToken = (await api(request, '/auth/login', null, { email: 'guru@e2e.test', password })).token;
	const questions = await api(request, '/questions', teacherToken);
	const students = (await api(request, '/students', teacherToken)).filter((s) => s.email === 'siswa1@e2e.test');
	const exam = await api(request, '/exams', teacherToken, {
		title: 'Ujian Terkunci', duration: 30, passing_score: 70, token: 'E2E123', lockdown: true, result_visibility: 'full_review',
		questions: questions.map((q) => ({ question_id: q.id })), participants: students.map((s) => s.id)
	});
	await api(request, `/exams/${exam.id}/publish`, teacherToken, {}, 'PATCH');
	await teacher.goto('/teacher/dashboard');

	const student = await signIn(browser, 'siswa1@e2e.test', password, { width: 390, height: 844 });
	await test.step('start in fullscreen and answer', async () => {
		await student.goto(`/student/exam/${exam.id}`);
		await student.getByPlaceholder('AB12CD').fill('E2E123');
		await student.getByRole('button', { name: 'Mulai ujian' }).click();
		await expect(student.getByText('Navigasi soal')).toBeVisible();
		await expect.poll(() => student.evaluate(() => !!document.fullscreenElement)).toBeTruthy();
		await student.getByText('Empat', { exact: true }).click();
		await expect(student.getByText('Tersimpan di server')).toBeVisible();
		await noSideScroll(student);
	});

	await test.step('three departures close the exam and mark it', async () => {
		await student.evaluate(() => document.exitFullscreen());
		await expect(student.getByText('Peringatan 1 dari 3')).toBeVisible();
		await expect(teacher.getByText(/keluar dari layar penuh \(1\/3\)/)).toBeVisible();
		await student.getByRole('button', { name: 'Kembali ke Ujian' }).click();
		await expect.poll(() => student.evaluate(() => !!document.fullscreenElement)).toBeTruthy();
		await student.waitForTimeout(500); // fullscreenchange fires a frame later

		await setHidden(student, true);
		await setHidden(student, false);
		await expect(student.getByText('Peringatan 2 dari 3')).toBeVisible();
		await student.getByRole('button', { name: 'Kembali ke Ujian' }).click();
		await student.waitForTimeout(500);

		await setHidden(student, true);
		await setHidden(student, false);
		await expect(student.getByText('Ujian Ditutup: Terdeteksi Curang')).toBeVisible();
		await expect(teacher.getByText('Siswa 1: ujian ditutup karena curang')).toBeVisible();
		await expect(teacher.getByText('CURANG').first()).toBeVisible();
	});

	await test.step('teacher reopens, student resumes with saved answer and submits', async () => {
		await teacher.goto('/teacher/persiapan-ujian');
		await teacher.getByRole('button', { name: 'Peserta dan nilai' }).click();
		await expect(teacher.getByText('CURANG', { exact: true })).toBeVisible();
		await teacher.getByRole('button', { name: 'Buka kembali' }).first().click();
		await teacher.getByRole('button', { name: 'Buka ujian' }).click();
		await expect(teacher.getByText('Ujian dibuka kembali').first()).toBeVisible();

		await student.goto(`/student/exam/${exam.id}`);
		await student.getByRole('button', { name: 'Lanjutkan ujian' }).click();
		await expect(student.getByText('Navigasi soal')).toBeVisible();
		await student.getByRole('button', { name: /Kumpulkan Ujian/ }).click();
		await student.getByRole('alertdialog').getByRole('button', { name: 'Ya, Kumpulkan' }).click();
		await expect(student.getByText('Ujian berhasil dikirim!')).toBeVisible();
	});

	await test.step('student reads the summary and the explanation', async () => {
		await api(request, `/exams/${exam.id}/publish-results`, teacherToken, {}, 'PATCH');
		await student.goto(`/student/exam/${exam.id}`);
		await expect(student.getByText('Ujian sudah selesai')).toBeVisible();
		await student.getByRole('button', { name: 'Buka pembahasan' }).click();
		await expect(student.getByText('Hasil dan pembahasan')).toBeVisible();
		await noSideScroll(student);
		await student.getByRole('button', { name: 'Ringkasan ujian' }).click();
		await expect(student.getByText('Skor Anda')).toBeVisible();
	});

	await test.step('regrade and export', async () => {
		await teacher.getByRole('button', { name: 'Muat ulang' }).click();
		await expect(teacher.getByText('100 (100%)')).toBeVisible();
		await teacher.getByRole('button', { name: 'Hitung ulang nilai' }).click();
		await expect(teacher.getByText('Nilai dihitung ulang')).toBeVisible();
		const [download] = await Promise.all([teacher.waitForEvent('download'), teacher.getByRole('button', { name: 'Ekspor Excel' }).click()]);
		expect(download.suggestedFilename()).toMatch(/\.xlsx$/);
		await noSideScroll(teacher);
	});
});
