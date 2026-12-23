import { api } from './api';

// Account wallpaper, delivered through the authed API and cached client-side.
//
// The token travels only in the Authorization header, so a CSS background
// URL cannot load the image itself. Instead the bytes are fetched once and
// kept in IndexedDB, then rendered through an object URL. That cache is
// also what lets the login page show the wallpaper without a session.

const DB_NAME = 'nlm-cache';
const STORE_NAME = 'wallpaper';
const KEY = 'current';

type CachedWallpaper = {
	blob: Blob;
	etag: string;
};

// Dominant hue of the wallpaper, used as the accent source. Null when no
// wallpaper is set or the image carries no hue at all (greys).
export type WallpaperAccent = { h: number; s: number };

const SAMPLE_SIZE = 48;
const HUE_BUCKETS = 24;

function rgbToHsl(r: number, g: number, b: number): [number, number, number] {
	const rn = r / 255, gn = g / 255, bn = b / 255;
	const max = Math.max(rn, gn, bn), min = Math.min(rn, gn, bn);

	if (max === min) return [0, 0, (max + min) / 2];

	const d = max - min;
	const l = (max + min) / 2;
	const s = l > 0.5 ? d / (2 - max - min) : d / (max + min);
	let h: number;

	if (max === rn) h = ((gn - bn) / d + (gn < bn ? 6 : 0)) * 60;
	else if (max === gn) h = ((bn - rn) / d + 2) * 60;
	else h = ((rn - gn) / d + 4) * 60;
	return [h, s, l];
}

// Small canvas read: hue buckets weighted by saturation, the winner
// averaged circularly. Grey images drop out below on the saturation guard.
async function sampleAccent(blob: Blob): Promise<WallpaperAccent | null> {
	try {
		const bitmap = await createImageBitmap(blob);
		const canvas = document.createElement('canvas');
		canvas.width = SAMPLE_SIZE;
		canvas.height = SAMPLE_SIZE;
		const ctx = canvas.getContext('2d', { willReadFrequently: true });
		if (!ctx) return null;

		ctx.drawImage(bitmap, 0, 0, SAMPLE_SIZE, SAMPLE_SIZE);
		bitmap.close();
		const { data } = ctx.getImageData(0, 0, SAMPLE_SIZE, SAMPLE_SIZE);

		const buckets = Array.from({ length: HUE_BUCKETS }, () => ({ cos: 0, sin: 0, sSum: 0, n: 0 }));
		for (let i = 0; i < data.length; i += 4) {
			if (data[i + 3] < 128) continue;
			const [h, s, l] = rgbToHsl(data[i], data[i + 1], data[i + 2]);
			// transparent, near-mono and extreme-lightness pixels say nothing
			// about the image's hue
			if (s < 0.12 || l < 0.08 || l > 0.92) continue;

			const rad = (h * Math.PI) / 180;
			const bucket = buckets[Math.min(HUE_BUCKETS - 1, Math.floor((h / 360) * HUE_BUCKETS))];
			bucket.cos += Math.cos(rad) * s;
			bucket.sin += Math.sin(rad) * s;
			bucket.sSum += s;
			bucket.n += 1;
		}

		let best = -1;
		let bestScore = 0;
		buckets.forEach((b, i) => {
			if (b.sSum > bestScore) {
				bestScore = b.sSum;
				best = i;
			}
		});
		if (best < 0) return null;

		const winner = buckets[best];
		const h = ((Math.atan2(winner.sin, winner.cos) * 180) / Math.PI + 360) % 360;
		return { h, s: winner.sSum / winner.n };
	} catch {
		return null;
	}
}

function openCacheDb(): Promise<IDBDatabase> {
	return new Promise((resolve, reject) => {
		const open = indexedDB.open(DB_NAME, 1);
		open.onupgradeneeded = () => {
			if (!open.result.objectStoreNames.contains(STORE_NAME)) {
				open.result.createObjectStore(STORE_NAME);
			}
		};
		open.onsuccess = () => resolve(open.result);
		open.onerror = () => reject(open.error);
	});
}

async function withStore<T>(
	mode: IDBTransactionMode,
	run: (store: IDBObjectStore) => IDBRequest<T>
): Promise<T | null> {
	const db = await openCacheDb();
	try {
		const store = db.transaction(STORE_NAME, mode).objectStore(STORE_NAME);
		const request = run(store);
		return await new Promise<T>((resolve, reject) => {
			request.onsuccess = () => resolve(request.result);
			request.onerror = () => reject(request.error);
		});
	} finally {
		db.close();
	}
}

async function readCache(): Promise<CachedWallpaper | null> {
	const value = await withStore<CachedWallpaper>('readonly', (store) => store.get(KEY) as IDBRequest<CachedWallpaper>);
	return value ?? null;
}

async function writeCache(blob: Blob, etag: string): Promise<void> {
	await withStore('readwrite', (store) => store.put({ blob, etag } satisfies CachedWallpaper, KEY));
}

async function clearCache(): Promise<void> {
	await withStore('readwrite', (store) => store.delete(KEY));
}

// Revoke object URLs so replaced wallpapers do not leak memory
function dropUrl(url: string | null) {
	if (url) URL.revokeObjectURL(url);
}

class WallpaperStore {
	// Object URL of the current wallpaper, null when there is none
	objectUrl = $state<string | null>(null);
	// Dominant hue of the current wallpaper, sampled per apply
	accent = $state<WallpaperAccent | null>(null);
	#etag: string | null = null;
	#cacheRead = false;
	#syncing = false;
	// Applies can overlap (cache hit + revalidate); samples resolve out of
	// order, so each apply stamps its turn and stale results are dropped
	#applySeq = 0;

	// Local cache is read once per app run; every call with a session revalidates
	// against the server, so logging in from the auth page lands a fresh wallpaper
	async load() {
		if (typeof window === 'undefined') return;

		if (!this.#cacheRead) {
			this.#cacheRead = true;
			const cached = await readCache().catch(() => null);
			if (cached) this.#apply(cached.blob, cached.etag);
		}

		if (localStorage.getItem('token')) await this.#revalidate();
	}

	// Upload the file, then immediately serve it from the local copy so the
	// UI updates without waiting for a second network round trip
	async setFromFile(file: File) {
		const { updatedAt } = await api.uploadWallpaper(file);

		await writeCache(file, updatedAt).catch(() => null);
		this.#apply(file, updatedAt);
	}

	async remove() {
		await api.deleteWallpaper();

		await clearCache().catch(() => null);
		this.#clear();
	}

	async #revalidate() {
		if (this.#syncing) return;
		this.#syncing = true;

		try {
			const result = await api.fetchWallpaper(this.#etag);

			if (result === 'not-modified') return;
			if (result) {
				await writeCache(result.blob, result.updatedAt).catch(() => null);
				this.#apply(result.blob, result.updatedAt);
			} else {
				await clearCache().catch(() => null);
				this.#clear();
			}
		} catch {
			// Offline or transient failure: keep showing the cached copy
		} finally {
			this.#syncing = false;
		}
	}

	#apply(blob: Blob, etag: string) {
		dropUrl(this.objectUrl);
		this.#etag = etag;
		this.objectUrl = URL.createObjectURL(blob);
		const seq = ++this.#applySeq;
		sampleAccent(blob).then(
			(result) => {
				if (seq === this.#applySeq) this.accent = result;
			},
			() => {
				if (seq === this.#applySeq) this.accent = null;
			}
		);
	}

	#clear() {
		dropUrl(this.objectUrl);
		this.#etag = null;
		this.objectUrl = null;
		this.#applySeq += 1;
		this.accent = null;
	}
}

export const wallpaper = new WallpaperStore();
