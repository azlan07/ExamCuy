import test from 'node:test';
import assert from 'node:assert/strict';
import { legacyCss, toRgb } from './legacy-css.js';

test('oklch converts to sRGB', () => {
	assert.deepEqual(toRgb(1, 0, 0), [255, 255, 255]);
	assert.deepEqual(toRgb(0, 0, 0), [0, 0, 0]);
});

test('opacity variants survive without color-mix or layers', () => {
	const out = legacyCss(`@layer theme, utilities;
@layer theme{:root{--primary:oklch(1 0 0)}}
@layer utilities{.a{background-color:var(--primary)}@supports (color:color-mix(in lab, red, red)){.a{background-color:color-mix(in oklab, var(--primary) 10%, transparent)}}.b{translate:var(--x) var(--y)}}`);
	assert.match(out, /--primary-rgb:\s*255, 255, 255/);
	assert.match(out, /rgba\(var\(--primary-rgb\),\s*\.1\)/);
	assert.match(out, /transform:translate\(var\(--x\),\s*var\(--y\)\)/);
	assert.doesNotMatch(out, /@layer|color-mix|oklch/);
});

test('hex variables also get channels and wide-gamut overrides are dropped', () => {
	const out = legacyCss(`:root{--border:#e4e4e7}@supports (color:color(display-p3 0 0 0)){:root{--border:color(display-p3 .8 .8 .9)}}`);
	assert.match(out, /--border-rgb:\s*228, 228, 231/);
	assert.doesNotMatch(out, /display-p3/);
});
