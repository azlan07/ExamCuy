/** Minimal CSV reader: quoted fields, doubled quotes, and ";" as used by Indonesian Excel. @param {string} text @returns {string[][]} */
export function parseCsv(text) {
	const clean = text.replace(/^\uFEFF/, '');
	const header = clean.split('\n', 1)[0];
	const delimiter = [',', ';', '\t'].sort((a, b) => header.split(b).length - header.split(a).length)[0];
	/** @type {string[][]} */
	const rows = [];
	/** @type {string[]} */
	let row = [];
	let field = '';
	let quoted = false;
	for (let i = 0; i < clean.length; i++) {
		const c = clean[i];
		if (quoted) {
			if (c === '"' && clean[i + 1] === '"') field += clean[++i];
			else if (c === '"') quoted = false;
			else field += c;
		} else if (c === '"') quoted = true;
		else if (c === delimiter) {
			row.push(field.trim());
			field = '';
		} else if (c === '\n') {
			rows.push([...row, field.trim()]);
			row = [];
			field = '';
		} else if (c !== '\r') field += c;
	}
	if (field || row.length) rows.push([...row, field.trim()]);
	return rows.filter((r) => r.some(Boolean));
}
