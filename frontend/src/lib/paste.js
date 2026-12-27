/**
 * Reads questions pasted from Word: numbered, options A to E, then "Kunci:" and "Pembahasan:".
 * @typedef {{ id: string, label: string, text: string, isCorrect: boolean }} Option
 * @typedef {{ type: string, content: string, points: number, explanation: string, options?: Option[], pairs?: { id: string, leftText: string, rightText: string }[], answer_key?: string, error?: string }} PastedQuestion
 */

import { escapeHtml } from './richtext.js';

const LETTERS = 'ABCDEFGH';
const newId = () => Math.random().toString(36).slice(2);

/** "B", "A, C", "A dan C" or "B. Jakarta". @param {string} s */
function lettersOf(s) {
	const single = s.trim().match(/^([A-H])[.)]\s*\S/i);
	if (single) return [single[1].toUpperCase()];
	const list = s.replace(/\bdan\b/gi, ',').trim();
	return /^[A-H](?:[\s,;/&]*[A-H])*[.\s]*$/i.test(list) ? [...new Set(list.toUpperCase().match(/[A-H]/g))] : [];
}

/** "A. satu    B. dua" on one line becomes two options; Word separates them with tabs. @param {string} line */
function splitOptions(line) {
	const parts = [];
	let rest = line;
	let next = LETTERS.indexOf(rest.replace(/^[*(\s]+/, '')[0].toUpperCase()) + 1;
	for (; next < LETTERS.length; next++) {
		const at = rest.search(new RegExp(`(?:\\t| {2,})[*(]*${LETTERS[next]}[.)]\\s`, 'i'));
		if (at < 0) break;
		parts.push(rest.slice(0, at));
		rest = rest.slice(at).trim();
	}
	return [...parts, rest];
}

/** @param {string} text @param {number} points @returns {PastedQuestion[]} */
export function parsePasted(text, points = 1) {
	/** @type {{ stem: string[], options: { letter: string, text: string, marked: boolean }[], key: string, explanation: string[], points: number }[]} */
	const blocks = [];
	/** @type {Map<number, string>} */
	const keyTable = new Map();
	let first = 0;
	let inTable = false;
	let target = 'stem';

	for (const raw of text.replace(/\r\n?/g, '\n').replace(/\u00a0/g, ' ').split('\n')) {
		const line = raw.trim();
		const block = blocks[blocks.length - 1];
		if (!line) continue;

		// A list of keys after the last question: "Kunci Jawaban" and then "1. B  2. C".
		if (/^kunci(\s+jawaban)?\s*:?$/i.test(line) && block) {
			inTable = true;
			continue;
		}
		if (inTable) {
			for (const [, number, letters] of line.matchAll(/(\d{1,3})\s*[.):-]?\s*([A-H](?:\s*,\s*[A-H])*)(?![a-z])/gi)) keyTable.set(Number(number), letters);
			continue;
		}

		const numbered = line.match(/^(\d{1,3})\s*[.)]\s*(\S.*)$/);
		if (numbered && (!block || Number(numbered[1]) === first + blocks.length)) {
			if (!block) first = Number(numbered[1]);
			blocks.push({ stem: [numbered[2]], options: [], key: '', explanation: [], points });
			target = 'stem';
			continue;
		}
		if (!block) continue;

		const field = line.match(/^(kunci(?:\s+jawaban)?|jawaban|jawab|answer|pembahasan|penjelasan|bobot|poin|skor)\s*:\s*(.*)$/i);
		if (field) {
			const name = field[1].toLowerCase();
			if (/^(pembahasan|penjelasan)/.test(name)) {
				target = 'explanation';
				if (field[2]) block.explanation.push(field[2]);
			} else if (/^(bobot|poin|skor)/.test(name)) block.points = parseInt(field[2], 10) || block.points;
			else block.key = field[2].trim();
			continue;
		}
		const expected = LETTERS[block.options.length];
		if (target !== 'explanation' && expected && new RegExp(`^[*(]*${expected}[.)]\\s*\\S`, 'i').test(line)) {
			for (const part of splitOptions(line)) {
				const [, star, letter, body] = part.match(/^([*(]*)([A-H])[.)]\s*(.*)$/i) ?? [];
				if (letter) block.options.push({ letter: letter.toUpperCase(), text: body.replace(/\*$/, '').trim(), marked: star.includes('*') || /\*$/.test(body) });
			}
			target = 'option';
			continue;
		}
		// Anything else continues the part above it.
		if (target === 'explanation') block.explanation.push(line);
		else if (target === 'option') block.options[block.options.length - 1].text += ` ${line}`;
		else block.stem.push(line);
	}

	return blocks.map((block, i) => build(block, block.key || keyTable.get(first + i) || ''));
}

const paragraphs = (/** @type {string[]} */ lines) => lines.map((l) => `<p>${escapeHtml(l)}</p>`).join('');

/** @param {any} block @param {string} key @returns {PastedQuestion} */
function build(block, key) {
	/** @type {PastedQuestion} */
	const base = { type: 'essay', content: paragraphs(block.stem), points: block.points, explanation: paragraphs(block.explanation) };

	if (block.options.length) {
		const keys = key ? lettersOf(key) : block.options.filter((/** @type {any} */ o) => o.marked).map((/** @type {any} */ o) => o.letter);
		const options = block.options.map((/** @type {any} */ o) => ({ id: newId(), label: o.letter, text: escapeHtml(o.text), isCorrect: keys.includes(o.letter) }));
		const found = options.filter((/** @type {Option} */ o) => o.isCorrect).length;
		return {
			...base,
			type: found > 1 ? 'multiple_response' : 'multiple_choice',
			options,
			error: options.length < 2 ? 'Butuh minimal 2 pilihan' : !found ? 'Kunci belum ada. Tambahkan baris "Kunci: B"' : undefined
		};
	}

	const facts = block.stem.slice(1).map((/** @type {string} */ l) => l.match(/^[-•*]?\s*(.+?)\s*\((B|S|Benar|Salah)\)\.?$/i));
	if (facts.length && facts.some(Boolean)) {
		const at = facts.findIndex(Boolean);
		return {
			...base,
			type: 'true_false',
			content: paragraphs(block.stem.slice(0, at + 1)),
			options: facts.slice(at).flatMap((/** @type {any} */ m, /** @type {number} */ i) => (m ? [{ id: newId(), label: String(i + 1), text: escapeHtml(m[1]), isCorrect: /^b/i.test(m[2]) }] : [])),
			error: facts.slice(at).every(Boolean) ? undefined : 'Setiap pernyataan harus diakhiri (B) atau (S)'
		};
	}

	const pairs = block.stem.slice(1).map((/** @type {string} */ l) => l.match(/^[-•*]?\s*(.+?)\s*(?:->|=>|→)\s*(.+)$/));
	if (pairs.filter(Boolean).length >= 2) {
		const at = pairs.findIndex(Boolean);
		return {
			...base,
			type: 'matching',
			content: paragraphs(block.stem.slice(0, at + 1)),
			pairs: pairs.filter(Boolean).map((/** @type {any} */ m) => ({ id: newId(), leftText: escapeHtml(m[1]), rightText: escapeHtml(m[2]) }))
		};
	}
	return key ? { ...base, type: 'short_answer', answer_key: key } : base;
}
