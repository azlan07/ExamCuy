import test from 'node:test';
import assert from 'node:assert/strict';
import { kioskScript } from '../src/lib/kiosk.js';

test('launcher trusts the plain http origin and opens the login page', () => {
	const bat = kioskScript('http://192.168.1.10:8080');
	assert.match(bat, /--kiosk .*--unsafely-treat-insecure-origin-as-secure=http:\/\/192\.168\.1\.10:8080 "http:\/\/192\.168\.1\.10:8080\/login"\r\n/);
	assert.ok(bat.split('\r\n').every((line) => !line.includes('\n')), 'cmd.exe needs CRLF');
});

test('https needs no exception', () => {
	assert.doesNotMatch(kioskScript('https://ujian.sch.id'), /unsafely/);
});
