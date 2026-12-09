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
	#etag: string | null = null;
	#cacheRead = false;
	#syncing = false;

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
	}

	#clear() {
		dropUrl(this.objectUrl);
		this.#etag = null;
		this.objectUrl = null;
	}
}

export const wallpaper = new WallpaperStore();
