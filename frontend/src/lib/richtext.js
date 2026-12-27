/** Short texts (options, statements, pairs) are typed in plain inputs but stored and shown as HTML. */

const TAG = /<\/?(p|br|b|i|u|s|em|strong|sub|sup|img|audio|span|code|pre|ul|ol|li|h[1-6]|blockquote|table|thead|tbody|tr|td|th|div|a)(\s[^>]*)?\/?>/i;
const IMAGE = /\s*<img\b[^>]*?\bsrc="([^"]+)"[^>]*>/i;

/** @param {string} s */
export const escapeHtml = (s) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');

/** "x < 5" must not be read as a tag and cut off. @param {string} text */
export const toHtml = (text) => (text.includes('<') && !TAG.test(text) ? escapeHtml(text) : text);

/** @param {string | null | undefined} html */
export const plainText = (html) =>
	(html ?? '')
		.replace(/<br\s*\/?>|<\/(p|li|h[1-6]|td|th)>/gi, ' ')
		.replace(/<\/?[a-z][^>]*>/gi, '')
		.replace(/&lt;/g, '<').replace(/&gt;/g, '>').replace(/&nbsp;/g, ' ').replace(/&#34;|&quot;/g, '"').replace(/&#39;/g, "'").replace(/&amp;/g, '&')
		.replace(/\s+/g, ' ').trim();

/** Splits stored option HTML into what the form shows: editable text and one picture. @param {string} html */
export function splitImage(html) {
	const image = html.match(IMAGE)?.[1] ?? '';
	const text = html.replace(IMAGE, '').trim();
	return { image, text: TAG.test(text) ? text : plainText(text) };
}

/** @param {{ text: string, image?: string }} option */
export const joinImage = ({ text, image }) => [toHtml(text.trim()), image && `<img src="${image}" alt="">`].filter(Boolean).join(' ');
