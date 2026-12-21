// Tailwind v4 assumes Chrome 111+. School computers are older, so the built CSS is rewritten for
// Chrome 88 / Firefox 78 / Safari 14.1. Runs after `vite build`; also checks its own result.
import { readFileSync, writeFileSync, readdirSync } from 'node:fs';
import { pathToFileURL } from 'node:url';
import postcss from 'postcss';
import { transform, browserslistToTargets } from 'lightningcss';

const OKLCH = /oklch\(\s*([\d.]+)(%?)\s+([\d.]+)\s+([\d.]+|none)\s*(?:\/\s*([\d.]+%?))?\s*\)/g;
const MIX = /color-mix\(in [a-z]+,\s*(var\(--[\w-]+\)|#[0-9a-fA-F]{3,6}|black|white)\s+([\d.]+)%,\s*transparent\)/g;

export function toRgb(l, c, h) {
	const a = c * Math.cos((h * Math.PI) / 180);
	const b = c * Math.sin((h * Math.PI) / 180);
	const [L, M, S] = [
		(l + 0.3963377774 * a + 0.2158037573 * b) ** 3,
		(l - 0.1055613458 * a - 0.0638541728 * b) ** 3,
		(l - 0.0894841775 * a - 1.291485548 * b) ** 3
	];
	return [
		4.0767416621 * L - 3.3077115913 * M + 0.2309699292 * S,
		-1.2684380046 * L + 2.6097574011 * M - 0.3413193965 * S,
		-0.0041960863 * L - 0.7034186147 * M + 1.707614701 * S
	].map((v) => Math.round(255 * Math.min(1, Math.max(0, v <= 0.0031308 ? 12.92 * v : 1.055 * v ** (1 / 2.4) - 0.055))));
}

const parse = (m) => toRgb(m[2] ? m[1] / 100 : +m[1], +m[3], m[4] === 'none' ? 0 : +m[4]);

const channels = (hex) => (hex.length === 3 ? [...hex].map((x) => x + x) : hex.match(/../g)).map((x) => parseInt(x, 16));

function mixToRgba(_, color, percent) {
	const alpha = +(percent / 100).toFixed(4);
	if (color.startsWith('var(')) return `rgba(${color.slice(0, -1)}-rgb), ${alpha})`;
	const hex = color === 'black' ? '000' : color === 'white' ? 'fff' : color.slice(1);
	return `rgba(${channels(hex).join(', ')}, ${alpha})`;
}

export function legacyCss(css) {
	const root = postcss.parse(css);

	// Channel twins (--x-rgb) let opacity variants work without color-mix().
	root.walkDecls(/^--/, (decl) => {
		if (decl.prop.endsWith('-rgb')) return;
		const literal = [...decl.value.matchAll(OKLCH)];
		const ref = decl.value.match(/^var\((--[\w-]+)\)$/);
		// The bundler may already have turned oklch() into hex.
		const hex = decl.value.trim().match(/^#([0-9a-f]{3}|[0-9a-f]{6})$/i)?.[1];
		if (literal.length === 1 && literal[0][0] === decl.value.trim()) decl.cloneAfter({ prop: `${decl.prop}-rgb`, value: parse(literal[0]).join(', ') });
		else if (hex) decl.cloneAfter({ prop: `${decl.prop}-rgb`, value: channels(hex).join(', ') });
		else if (ref && /^--color-/.test(decl.prop)) decl.cloneAfter({ prop: `${decl.prop}-rgb`, value: `var(${ref[1]}-rgb)` });
	});
	root.walkDecls((decl) => {
		decl.value = decl.value
			.replace(OKLCH, (...m) => (m[5] ? `rgba(${parse(m).join(', ')}, ${m[5]})` : `rgb(${parse(m).join(', ')})`))
			.replace(MIX, mixToRgba);
		// shortcut: an element using two of these at once keeps only the last; fine for this UI.
		if (['translate', 'scale', 'rotate'].includes(decl.prop) && decl.value !== 'none') {
			const args = postcss.list.space(decl.value);
			decl.value = `${decl.prop}(${args.join(', ')})`;
			decl.prop = 'transform';
		}
	});

	root.walkAtRules('supports', (rule) => {
		if (rule.params.includes('color-mix')) {
			// Keep the converted rule; otherwise drop it and let the plain fallback apply.
			if (/color-mix\(|in oklab/.test(String(rule.nodes))) rule.remove();
			else rule.replaceWith(rule.nodes);
		} else if (/color\(display-p3|:\s*lab\(/.test(rule.params)) {
			// Wide-gamut overrides would bypass the --x-rgb twins; every browser uses the sRGB values.
			rule.remove();
		} else if (rule.params.includes('-moz-orient')) {
			// Variable defaults that old browsers need in place of @property.
			rule.replaceWith(rule.nodes);
		}
	});
	root.walkAtRules('layer', (rule) => (rule.nodes ? rule.replaceWith(rule.nodes) : rule.remove()));

	return transform({
		filename: 'app.css',
		code: Buffer.from(root.toString()),
		minify: true,
		errorRecovery: true,
		targets: browserslistToTargets(['chrome 88', 'firefox 78', 'safari 14.1'])
	}).code.toString();
}

if (import.meta.url === pathToFileURL(process.argv[1]).href) {
	const dir = 'build/_app/immutable/assets';
	for (const name of readdirSync(dir).filter((f) => f.endsWith('.css'))) {
		const out = legacyCss(readFileSync(`${dir}/${name}`, 'utf8'));
		const left = out.match(/@layer|oklch\(|color-mix\(/);
		if (left) throw new Error(`legacy-css: ${name} still contains ${left[0]}`);
		const missing = [...out.matchAll(/var\((--[\w-]+-rgb)\)/g)].find((m) => !out.includes(`${m[1]}:`));
		if (missing) throw new Error(`legacy-css: ${name} uses ${missing[1]} without defining it`);
		writeFileSync(`${dir}/${name}`, out);
	}
}
