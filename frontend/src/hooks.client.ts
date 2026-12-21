// Runtime pieces missing on old browsers.
import 'core-js/actual/array/at';
import 'core-js/actual/string/at';
import 'core-js/actual/string/replace-all';
import 'core-js/actual/object/has-own';
import 'core-js/actual/promise/all-settled';
import 'core-js/actual/promise/any';
import 'core-js/actual/structured-clone';

if (typeof AbortSignal !== 'undefined' && !AbortSignal.timeout) {
	AbortSignal.timeout = (ms: number) => {
		const controller = new AbortController();
		setTimeout(() => controller.abort(), ms);
		return controller.signal;
	};
}
