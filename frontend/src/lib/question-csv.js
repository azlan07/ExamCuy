import { toHtml } from './richtext.js';

/** Turns CSV rows into questions. Column names are forgiving: "Opsi A", "option_a" and "A" are the same. */

const types = /** @type {Record<string, string>} */ ({
	pilihanganda: 'multiple_choice', pg: 'multiple_choice', multiplechoice: 'multiple_choice',
	pilihangandakompleks: 'multiple_response', pgkompleks: 'multiple_response', multipleresponse: 'multiple_response',
	benarsalah: 'true_false', benaratausalah: 'true_false', truefalse: 'true_false',
	menjodohkan: 'matching', matching: 'matching',
	isian: 'short_answer', isiansingkat: 'short_answer', shortanswer: 'short_answer',
	esai: 'essay', uraian: 'essay', essay: 'essay'
});

const clean = (/** @type {string} */ s) => s.toLowerCase().replace(/[\s_/-]+/g, '');
const newId = () => Math.random().toString(36).slice(2);

/** @param {string[][]} table first row holds the column names */
export function questionsFromCsv([header = [], ...rows]) {
	const columns = header.map(clean);
	return rows.map((cells) => {
		const get = (/** @type {string[]} */ ...names) => {
			for (const name of names) {
				const value = cells[columns.indexOf(name)];
				if (value) return value.trim();
			}
			return '';
		};
		const rawType = get('type', 'tipe', 'jenis', 'jenissoal');
		const type = rawType ? types[clean(rawType)] : 'multiple_choice';
		const text = get('content', 'soal', 'pertanyaan', 'question', 'isi');
		const key = get('correctoption', 'jawabanbenar', 'kunci', 'kuncijawaban', 'jawaban', 'answerkey');
		/** @type {any} */
		const question = {
			type: type ?? 'multiple_choice',
			content: !text || text.startsWith('<') ? text : `<p>${toHtml(text)}</p>`,
			points: parseInt(get('points', 'point', 'poin', 'bobot', 'skor'), 10) || 5,
			explanation: toHtml(get('explanation', 'penjelasan', 'pembahasan', 'keterangan'))
		};
		if (!type) return { ...question, error: `Jenis soal "${rawType}" tidak dikenal` };
		if (!text) return { ...question, error: 'Isi soal kosong' };

		const options = 'abcdefgh'.split('').flatMap((l) => {
			const value = get(`option${l}`, `opsi${l}`, `pilihan${l}`, `pernyataan${l}`, `jawaban${l}`, `opt${l}`, l);
			return value ? [{ id: newId(), label: l.toUpperCase(), text: toHtml(value), isCorrect: false }] : [];
		});
		if (type === 'multiple_choice' || type === 'multiple_response') {
			/** @type {string[]} */
			const keys = key.toUpperCase().match(/[A-H]/g) ?? [];
			options.forEach((o) => (o.isCorrect = keys.includes(o.label)));
			if (options.length < 2) question.error = 'Butuh minimal 2 pilihan';
			else if (!options.some((o) => o.isCorrect)) question.error = 'correct_option belum diisi atau tidak cocok dengan pilihan';
			else if (type === 'multiple_choice' && keys.length > 1) question.error = 'Kunci lebih dari satu. Pakai jenis multiple_response';
			return { ...question, options };
		}
		if (type === 'true_false') {
			const marks = key.toLowerCase().match(/benar|salah|true|false|[bstf]/g) ?? [];
			options.forEach((o, i) => ((o.label = String(i + 1)), (o.isCorrect = /^[bt]/.test(marks[i] ?? ''))));
			if (!options.length) question.error = 'Butuh minimal 1 pernyataan di option_a';
			else if (marks.length !== options.length) question.error = `Ada ${options.length} pernyataan tapi ${marks.length} kunci. Tulis misalnya B,S,B`;
			return { ...question, options };
		}
		if (type === 'matching') {
			question.pairs = get('pairs', 'pasangan', 'matching', 'jodoh', 'jodohkan').split(';').flatMap((/** @type {string} */ p) => {
				const [left, right] = p.split('|').map((s) => s.trim());
				return left && right ? [{ id: newId(), leftText: toHtml(left), rightText: toHtml(right) }] : [];
			});
			if (question.pairs.length < 2) question.error = 'Butuh minimal 2 pasangan: Kiri|Kanan;Kiri|Kanan';
			return question;
		}
		if (type === 'short_answer') {
			question.answer_key = get('answerkey', 'kunci', 'jawaban', 'kuncijawaban', 'correctoption');
			if (!question.answer_key) question.error = 'answer_key kosong';
		}
		return question;
	});
}

/** Several accepted answers are written as "Jakarta | DKI Jakarta". @param {string} key */
export const answerKeyOptions = (key) =>
	key.split('|').map((s) => s.trim()).filter(Boolean).map((text) => ({ id: newId(), label: 'KEY', text, isCorrect: true }));

export const csvTemplate = `type,content,points,option_a,option_b,option_c,option_d,option_e,correct_option,answer_key,pairs,explanation
pilihan ganda,Siapakah presiden pertama Republik Indonesia?,5,Ir. Soekarno,Drs. Mohammad Hatta,Jenderal Soedirman,Sutan Sjahrir,Mr. Soepomo,A,,,Ir. Soekarno adalah presiden pertama RI.
pilihan ganda kompleks,Manakah yang termasuk bilangan prima?,5,2,4,5,9,,"A,C",,,2 dan 5 hanya habis dibagi 1 dan dirinya sendiri.
benar salah,Tentukan benar atau salah pernyataan tentang air berikut.,6,Air mendidih pada 100 derajat Celcius,Es lebih berat daripada air,Air tersusun dari hidrogen dan oksigen,,,"B,S,B",,,
isian singkat,Apakah nama ibu kota Jawa Barat?,5,,,,,,,Bandung | Kota Bandung,,
menjodohkan,Pasangkan negara dengan ibu kotanya.,10,,,,,,,,Indonesia|Jakarta;Jepang|Tokyo;Prancis|Paris,
esai,Jelaskan secara singkat proses fotosintesis pada tumbuhan hijau!,10,,,,,,,,,Fotosintesis mengubah CO2 dan air menjadi glukosa dan O2 menggunakan cahaya.
`;
