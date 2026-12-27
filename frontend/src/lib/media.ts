import { authStore } from '#lib/stores/index.js';
import { getApiUrl } from '#lib/config.js';
import { apiError } from '#lib/utils.ts';

const MAX_WIDTH = 1600;

/** Phone photos are 4 to 8 MB; 150 students loading one at once would stall the school network. */
async function shrink(file: File): Promise<Blob> {
	if (!/^image\/(jpeg|png|webp)$/.test(file.type) || file.size < 300_000) return file;
	const url = URL.createObjectURL(file);
	try {
		const image = new Image();
		image.src = url;
		await image.decode();
		const scale = Math.min(1, MAX_WIDTH / image.naturalWidth);
		const canvas = document.createElement('canvas');
		canvas.width = Math.round(image.naturalWidth * scale);
		canvas.height = Math.round(image.naturalHeight * scale);
		const context = canvas.getContext('2d')!;
		context.fillStyle = '#fff';
		context.fillRect(0, 0, canvas.width, canvas.height);
		context.drawImage(image, 0, 0, canvas.width, canvas.height);
		const small = await new Promise<Blob | null>((done) => canvas.toBlob(done, 'image/jpeg', 0.85));
		return small && small.size < file.size ? small : file;
	} catch {
		return file; // the server decides whether it is a valid image
	} finally {
		URL.revokeObjectURL(url);
	}
}

/** Stores an image or audio file on the school server and returns its address. */
export async function uploadMedia(file: File): Promise<string> {
	const res = await authStore.authFetch(getApiUrl('/api/v1/media'), {
		method: 'POST',
		headers: { 'Content-Type': 'application/octet-stream' },
		body: await shrink(file)
	});
	if (!res.ok) throw await apiError(res, 'Berkas gagal diunggah');
	return (await res.json()).url;
}

export const isAudio = (url: string) => /\.(mp3|ogg|wav|m4a)$/.test(url);
