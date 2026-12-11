// Toast messages for outcomes that have no on-screen feedback of their
// own: api failures during reorder/crud, wallpaper up/removal. Rendered
// by ToastContainer at the app root, above dialogs.

export type ToastKind = 'ok' | 'error';

type Toast = {
	id: number;
	kind: ToastKind;
	message: string;
	sticky: boolean;
};

type ToastOptions = {
	// 0 keeps the toast until dismissed
	duration?: number;
};

const DEFAULT_DURATION = 4000;
const MAX_STACK = 5;

class ToastStore {
	list = $state<Toast[]>([]);
	#nextId = 0;
	#timers = new Map<number, ReturnType<typeof setTimeout>>();

	ok(message: string, opts?: ToastOptions) {
		this.show('ok', message, opts);
	}

	error(message: string, opts?: ToastOptions) {
		this.show('error', message, opts);
	}

	show(kind: ToastKind, message: string, opts?: ToastOptions) {
		const duration = opts?.duration ?? DEFAULT_DURATION;
		const id = ++this.#nextId;

		this.list.push({ id, kind, message, sticky: duration === 0 });
		this.#evictOverflow();
		if (duration > 0) {
			// Tracked so a manual dismiss before expiry cancels the timer
			this.#timers.set(id, setTimeout(() => this.#remove(id), duration));
		}
	}

	dismiss(id: number) {
		this.#remove(id);
	}

	#remove(id: number) {
		this.list = this.list.filter((toast) => toast.id !== id);

		const timer = this.#timers.get(id);
		if (timer) {
			clearTimeout(timer);
			this.#timers.delete(id);
		}
	}

	#evictOverflow() {
		while (this.list.length > MAX_STACK) {
			const oldest = this.list[0];
			this.dismiss(oldest.id);
		}
	}
}

export const toasts = new ToastStore();
