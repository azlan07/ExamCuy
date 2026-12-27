/** Verdicts follow classical item analysis: 0.30 to 0.70 is a useful difficulty, 0.30 and up separates well. */

/** @param {number | null} p share of points earned, 0 to 1 */
export function difficultyLabel(p) {
	if (p === null) return { label: 'Belum ada data', tone: 'none' };
	if (p < 0.3) return { label: 'Sukar', tone: 'half' };
	if (p > 0.7) return { label: 'Mudah', tone: 'half' };
	return { label: 'Sedang', tone: 'good' };
}

/** @param {number | null} d top group minus bottom group, -1 to 1 */
export function discriminationLabel(d) {
	if (d === null) return { label: 'Belum ada data', tone: 'none' };
	if (d < 0) return { label: 'Terbalik', tone: 'bad' };
	if (d < 0.2) return { label: 'Lemah', tone: 'bad' };
	if (d < 0.3) return { label: 'Cukup', tone: 'half' };
	return { label: 'Baik', tone: 'good' };
}

/** One sentence a teacher can act on. @param {{ difficulty: number | null, discrimination: number | null }} item */
export function itemAdvice({ difficulty: p, discrimination: d }) {
	if (p === null || d === null) return 'Belum cukup data';
	if (d < 0) return 'Periksa kunci jawaban: siswa bernilai rendah justru lebih banyak benar';
	if (p >= 0.95) return 'Hampir semua benar, tidak membedakan kemampuan siswa';
	if (p <= 0.05) return 'Hampir semua salah, periksa kunci atau materinya';
	if (d < 0.2) return 'Perbaiki: belum membedakan siswa yang paham dan belum';
	return p < 0.3 || p > 0.7 ? 'Bisa dipakai, tingkat kesukaran kurang seimbang' : 'Layak dipakai lagi';
}

/** @param {number[]} percentages @param {number} passing */
export function summarize(percentages, passing) {
	const sorted = [...percentages].sort((a, b) => a - b);
	const n = sorted.length;
	const bins = Array.from({ length: 10 }, () => 0);
	for (const value of sorted) bins[Math.min(9, Math.floor(value / 10))]++;
	return {
		count: n,
		average: n ? sorted.reduce((a, b) => a + b, 0) / n : 0,
		median: n ? (sorted[Math.floor((n - 1) / 2)] + sorted[Math.ceil((n - 1) / 2)]) / 2 : 0,
		lowest: sorted[0] ?? 0,
		highest: sorted[n - 1] ?? 0,
		passed: sorted.filter((value) => value >= passing).length,
		bins
	};
}
