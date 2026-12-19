// Shared state for the hand-rolled HTML5 drag and drop across dashboard
// surfaces. dataTransfer payloads carry the id too, prefixed by entity type.
export const DRAG_LINK_PREFIX = 'nlm:link:';
export const DRAG_FOLDER_PREFIX = 'nlm:folder:';

export type DragKind = 'link' | 'folder';

class DragStore {
	kind = $state<DragKind | null>(null);
	id = $state<string | null>(null);
	// Dashboard sets this while a card selection is active: drag and drop
	// is then ignored entirely, and card drag starts cancel themselves.
	disabled = $state(false);

	start(kind: DragKind, id: string) {
		this.kind = kind;
		this.id = id;
	}

	clear() {
		this.kind = null;
		this.id = null;
	}
}

export const dragState = new DragStore();

// Extracts the dragged entity from a drop payload, typed by prefix.
export function idFromPayload(data: string | null | undefined): { kind: DragKind; id: string } | null {
	if (!data) return null;
	if (data.startsWith(DRAG_LINK_PREFIX)) return { kind: 'link', id: data.slice(DRAG_LINK_PREFIX.length) };
	if (data.startsWith(DRAG_FOLDER_PREFIX)) return { kind: 'folder', id: data.slice(DRAG_FOLDER_PREFIX.length) };
	return null;
}
