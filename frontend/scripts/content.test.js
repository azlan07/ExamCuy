import test from 'node:test';
import assert from 'node:assert/strict';
import katex from 'katex';
import { hasMath, renderMath } from '../src/lib/math.js';
import { parsePasted } from '../src/lib/paste.js';
import { itemAdvice, summarize } from '../src/lib/stats.js';
import { answerKeyOptions, csvTemplate, questionsFromCsv } from '../src/lib/question-csv.js';
import { parseCsv } from '../src/lib/csv.js';
import { joinImage, plainText, splitImage, toHtml } from '../src/lib/richtext.js';

test('formulas are rendered, prices and broken TeX survive', () => {
	const html = renderMath('<p>Rp5 dan $6: \\(a &lt; b\\) lalu \\[\\frac{1}{2}\\]</p>', katex);
	assert.match(html, /^<p>Rp5 dan \$6: <span class="katex">/);
	assert.match(html, /katex-display/);
	assert.ok(!html.includes('\\('));
	assert.match(renderMath('\\(\\frac{1\\)', katex), /katex-error/);
	assert.ok(!renderMath('\\(\\href{javascript:alert(1)}{x}\\)', katex).includes('href="javascript'));
	assert.equal(renderMath('<img alt="\\(x\\)">', katex), '<img alt="\\(x\\)">');
	assert.ok(hasMath('\\(x\\)') && !hasMath('harga $5') && !hasMath(null));
});

test('questions pasted from Word', () => {
	const rows = parsePasted(`UJIAN IPS
1. Ibu kota Indonesia adalah
<kota besar>
A. Bandung
B. Jakarta
C. Surabaya
Kunci: B
Pembahasan: Sejak 1945.
Lihat bab 2.

2.\tBilangan prima adalah ...
A.\t2\tB.\t4\tC.\t5\tD. 6
Jawaban: A, C
Bobot: 4
3) Ibu kota Jepang?
Kunci: Tokyo
4. Jelaskan proses fotosintesis!
5. Tentukan benar atau salah
- Matahari terbit di timur (B)
- Air mendidih pada 50 derajat (Salah)
6. Jodohkan
Indonesia -> Jakarta
Jepang -> Tokyo
7. Lambang air
*a. H2O
b. CO2
8. Tanpa kunci
A. satu
B. dua`, 2);
	assert.deepEqual(rows.map((r) => r.type), ['multiple_choice', 'multiple_response', 'short_answer', 'essay', 'true_false', 'matching', 'multiple_choice', 'multiple_choice']);
	assert.equal(rows[0].content, '<p>Ibu kota Indonesia adalah</p><p>&lt;kota besar&gt;</p>');
	assert.equal(rows[0].explanation, '<p>Sejak 1945.</p><p>Lihat bab 2.</p>');
	assert.deepEqual(rows[1].options.map((o) => [o.text, o.isCorrect]), [['2', true], ['4', false], ['5', true], ['6', false]]);
	assert.deepEqual([rows[0].points, rows[1].points], [2, 4]);
	assert.equal(rows[2].answer_key, 'Tokyo');
	assert.deepEqual(rows[4].options.map((o) => o.isCorrect), [true, false]);
	assert.equal(rows[4].content, '<p>Tentukan benar atau salah</p>');
	assert.deepEqual([rows[5].pairs.length, rows[5].pairs[1].rightText], [2, 'Tokyo']);
	assert.equal(rows[6].options[0].isCorrect, true);
	assert.match(rows[7].error, /Kunci/);
	assert.deepEqual(rows.slice(0, 7).map((r) => r.error), Array(7).fill(undefined));
});

test('a key list after the last question', () => {
	const keys = (/** @type {string} */ key) => parsePasted(`1. x\nA. a\nB. b\nC. c\nKunci: ${key}`)[0].options.filter((o) => o.isCorrect).map((o) => o.label).join('');
	assert.deepEqual(['B. Jakarta', 'a dan c', 'AC', 'Bandung'].map(keys), ['B', 'AC', 'AC', '']);
	const rows = parsePasted('11. Satu\nA. x\nB. y\n12. Dua\nA. x\nB. y\nC. z\n\nKunci Jawaban:\n11. B   12. A, C\n');
	assert.deepEqual(rows.map((r) => r.options.filter((o) => o.isCorrect).map((o) => o.label).join('')), ['B', 'AC']);
	assert.deepEqual(parsePasted('tidak ada nomor'), []);
});

test('score summary and item advice', () => {
	const s = summarize([100, 40, 70, 90], 70);
	assert.deepEqual([s.average, s.median, s.lowest, s.highest, s.passed], [75, 80, 40, 100, 3]);
	assert.deepEqual(s.bins, [0, 0, 0, 0, 1, 0, 0, 1, 0, 2]);
	assert.equal(summarize([], 70).average, 0);
	assert.match(itemAdvice({ difficulty: 0.5, discrimination: -0.2 }), /kunci/);
	assert.match(itemAdvice({ difficulty: 0.5, discrimination: 0.4 }), /Layak/);
});

test('the CSV template imports cleanly and mistakes are named', () => {
	const rows = questionsFromCsv(parseCsv(csvTemplate));
	assert.deepEqual(rows.map((r) => [r.type, r.error]), ['multiple_choice', 'multiple_response', 'true_false', 'short_answer', 'matching', 'essay'].map((t) => [t, undefined]));
	assert.deepEqual(rows[1].options.map((o) => o.isCorrect), [true, false, true, false]);
	assert.deepEqual(rows[2].options.map((o) => o.isCorrect), [true, false, true]);
	assert.deepEqual(answerKeyOptions(rows[3].answer_key).map((o) => o.text), ['Bandung', 'Kota Bandung']);
	const old = questionsFromCsv(parseCsv('Soal;Opsi A;Opsi B;Kunci\n<p>x</p>;1;2;b\n;1;2;a\ny;1;2;\n'));
	assert.deepEqual(old.map((r) => !!r.error), [false, true, true]);
	assert.equal(old[0].options[1].isCorrect, true);
	assert.match(questionsFromCsv([['type', 'content'], ['tebak', 'x']])[0].error, /tebak/);
});

test('text typed in option inputs survives the HTML round trip', () => {
	assert.equal(toHtml('x < 5 & y > 2'), 'x &lt; 5 &amp; y &gt; 2');
	assert.equal(toHtml('H<sub>2</sub>O'), 'H<sub>2</sub>O');
	assert.equal(toHtml('Tom & Jerry'), 'Tom & Jerry');
	const stored = joinImage({ text: 'a<b', image: '/api/media/x.png' });
	assert.equal(stored, 'a&lt;b <img src="/api/media/x.png" alt="">');
	assert.deepEqual(splitImage(stored), { text: 'a<b', image: '/api/media/x.png' });
	assert.deepEqual(splitImage('H<sub>2</sub>O'), { text: 'H<sub>2</sub>O', image: '' });
	assert.equal(plainText('<p>Satu</p><p>a &lt; b</p>'), 'Satu a < b');
});
