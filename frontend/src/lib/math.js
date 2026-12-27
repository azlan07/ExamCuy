const entities = { '&lt;': '<', '&gt;': '>', '&amp;': '&', '&quot;': '"', '&#34;': '"', '&#39;': "'", '&nbsp;': ' ' };

/**
 * Formulas are written as \( inline \) or \[ display \]; "$" stays free for prices.
 * Whole tags match first and stay as they are, so nothing is ever inserted inside an attribute.
 */
const formula = /<[^>]*>|\\\(([^<]+?)\\\)|\\\[([^<]+?)\\\]/g;

/** @param {string | null | undefined} html */
export const hasMath = (html) => !!html && (html.includes('\\(') || html.includes('\\['));

/**
 * Replaces formulas in sanitized HTML with KaTeX markup.
 * @param {string} html
 * @param {{ renderToString(tex: string, options: object): string }} katex
 */
export function renderMath(html, katex) {
	return html.replace(formula, (match, inline, display) => {
		if (inline === undefined && display === undefined) return match;
		const tex = (inline ?? display).replace(/&(?:lt|gt|amp|quot|#34|#39|nbsp);/g, (/** @type {keyof typeof entities} */ e) => entities[e]);
		return katex.renderToString(tex, { displayMode: display !== undefined, throwOnError: false, maxSize: 20, maxExpand: 500 });
	});
}
