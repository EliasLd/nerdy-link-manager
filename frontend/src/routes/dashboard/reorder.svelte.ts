import type { FolderItem, LinkItem } from '$lib/types';
import { dragState, DRAG_FOLDER_PREFIX } from '$lib/dnd.svelte';

type CommitHandlers = {
	links: (containerKey: string, orderedIds: string[]) => void;
	folders: (orderedFolderIds: string[]) => void;
};

// The store only previews and never fetches: the page injects read
// accessors over its server state and handlers for the api commits
type Sources = {
	loose: () => LinkItem[];
	byFolder: (folderId: string) => LinkItem[];
	all: () => LinkItem[];
	folders: () => FolderItem[];
};

// ---- link reorder ----
// A container is the main view ('main') or a folder id. allLinks stays the
// single source of truth in the page; while dragging, per-container orders
// are previewed here and the render lists switch to them.
let draggedLink = $state<{ id: string; homeKey: string; homeIds: string[] } | null>(null);
let linkPreview = $state(new Map<string, string[]>());

// ---- folder reorder ----
// One global folder order, previewed here while a folder is dragged
let folderPreview = $state<string[] | null>(null);

// Commits apply in a macrotask: mutating the grid synchronously inside the
// drop event detaches the dragged element before the browser wraps up the
// drag (dragend never fires and the page wedges). While a commit is
// pending it owns the previews, so a dragend must not clear them.
let dndCommitPending = $state(false);

let commits: CommitHandlers = {
	links: () => {},
	folders: () => {}
};

let sources: Sources = {
	loose: () => [],
	byFolder: () => [],
	all: () => [],
	folders: () => []
};

function isDraggedLink(link: LinkItem) {
	return dragState.kind === 'link' && dragState.id === link.id;
}

function isDraggedFolder(folder: FolderItem) {
	return dragState.kind === 'folder' && dragState.id === folder.id;
}

function containerLinks(key: string): LinkItem[] {
	const byId = new Map(sources.all().map((l) => [l.id, l]));
	if (linkPreview.has(key)) {
		return (linkPreview.get(key) ?? [])
			.map((id) => byId.get(id))
			.filter((l): l is LinkItem => !!l);
	}
	return key === 'main' ? sources.loose() : sources.byFolder(key);
}

// The dashboard renders the folders in preview order while a folder drag
// is running, otherwise in server order
function orderedFolders(folders: FolderItem[]): FolderItem[] {
	if (!folderPreview) return folders;
	return folderPreview
		.map((id) => folders.find((f) => f.id === id))
		.filter((f): f is FolderItem => !!f);
}

function setLinkPreview(key: string, ids: string[]) {
	const drag = draggedLink;
	if (!drag) return;
	const id = drag.id;
	const next = new Map(linkPreview);
	// The dragged link lives in exactly one container during a preview
	for (const [k, v] of next) {
		next.set(k, k === key ? ids : v.filter((x) => x !== id));
	}
	if (drag.homeKey && drag.homeKey !== key && !next.has(drag.homeKey)) {
		next.set(drag.homeKey, drag.homeIds.filter((x) => x !== id));
	}
	next.set(key, ids);
	linkPreview = next;
}

function previewLinkMove(key: string, list: LinkItem[], index: number, insertAfter: boolean) {
	const id = dragState.id;
	if (!id) return;

	const ids = list.map((l) => l.id);
	const from = ids.indexOf(id);

	if (!draggedLink) {
		// First dragover: the container holding the link is its home
		draggedLink = { id, homeKey: from !== -1 ? key : '', homeIds: ids.slice() };
	}

	if (from !== -1) {
		const target = insertAfter ? index + 1 : index;
		if (target === from || target === from + 1) return;
		const moved = ids.slice();
		const [dragged] = moved.splice(from, 1);
		moved.splice(target > from ? target - 1 : target, 0, dragged);
		setLinkPreview(key, moved);
	} else {
		// Hovering another container: insert at the pointer position
		const insertAt = Math.min(Math.max(insertAfter ? index + 1 : index, 0), ids.length);
		const withDragged = ids.slice();
		withDragged.splice(insertAt, 0, id);
		setLinkPreview(key, withDragged);
	}
}

// Two-dimensional grid: insert before or after the hovered card along whichever
// axis puts the pointer furthest from the card center
function onLinkCardDragOver(e: DragEvent, key: string, list: LinkItem[], index: number) {
	if (dragState.kind !== 'link' || !dragState.id) return;
	e.preventDefault();
	e.stopPropagation();
	if (e.dataTransfer) e.dataTransfer.dropEffect = 'move';

	const rect = (e.currentTarget as HTMLElement).getBoundingClientRect();
	const relX = (e.clientX - rect.left) / rect.width - 0.5;
	const relY = (e.clientY - rect.top) / rect.height - 0.5;
	const insertAfter = Math.abs(relX) > Math.abs(relY) ? relX > 0 : relY > 0;

	previewLinkMove(key, list, index, insertAfter);
}

// Allow drops on the grid itself (gaps and empty containers); the preview
// set by card dragovers stays sticky
function onGridDragOver(e: DragEvent) {
	if (!dragState.kind) return;
	e.preventDefault();
}

function onGridDrop(e: DragEvent, gridKey: string | null) {
	e.preventDefault();
	if (dragState.kind === 'link') finalizeLinkDrop(gridKey);
	else if (dragState.kind === 'folder') finalizeFolderDrop();
}

// Folder surfaces (cards and section headers) slide neighbours aside; only
// folders react to these dragovers, links keep their own handling
function onFolderDragOver(e: DragEvent, index: number) {
	if (dragState.kind !== 'folder' || !dragState.id) return;
	e.preventDefault();
	e.stopPropagation();
	if (e.dataTransfer) e.dataTransfer.dropEffect = 'move';

	const order = folderPreview ?? sources.folders().map((f) => f.id);
	const from = order.indexOf(dragState.id);
	if (from === -1) return;

	const rect = (e.currentTarget as HTMLElement).getBoundingClientRect();
	const relX = (e.clientX - rect.left) / rect.width - 0.5;
	const relY = (e.clientY - rect.top) / rect.height - 0.5;
	const insertAfter = Math.abs(relX) > Math.abs(relY) ? relX > 0 : relY > 0;
	const target = insertAfter ? index + 1 : index;
	if (target === from || target === from + 1) return;

	const moved = order.slice();
	const [dragged] = moved.splice(from, 1);
	moved.splice(target > from ? target - 1 : target, 0, dragged);
	folderPreview = moved;
}

// Section headers are page markup, so their drag source lives here too
function startFolderDrag(e: DragEvent, folderId: string) {
	if (!e.dataTransfer) return;
	e.dataTransfer.setData('text/plain', `${DRAG_FOLDER_PREFIX}${folderId}`);
	e.dataTransfer.effectAllowed = 'move';
	dragState.start('folder', folderId);
}

function onFolderSurfaceDrop(e: DragEvent) {
	if (dragState.kind !== 'folder') return;
	e.preventDefault();
	e.stopPropagation();
	finalizeFolderDrop();
}

function clearLinkPreview() {
	draggedLink = null;
	linkPreview = new Map();
}

function clearAllDnd() {
	if (dndCommitPending) return;
	// sources without their own dragend handler (section headers) rely on
	// this to reset the shared drag state after a cancelled drag
	dragState.clear();
	clearLinkPreview();
	folderPreview = null;
}

function sameIds(a: string[], b: string[]) {
	return a.length === b.length && a.every((id, i) => id === b[i]);
}

function finalizeFolderDrop() {
	const next = folderPreview;
	if (!next) return;
	if (sameIds(next, sources.folders().map((f) => f.id))) {
		folderPreview = null;
		return;
	}

	// Same deferred commit as links: the preview stays in place and the
	// reorder applies once the drag lifecycle is done
	dndCommitPending = true;
	dragState.clear();

	setTimeout(() => {
		dndCommitPending = false;
		folderPreview = null;
		commits.folders(next);
	}, 0);
}

// gridKey only helps empty-container drops (append there); otherwise the
// container currently holding the dragged link in the preview decides
function finalizeLinkDrop(gridKey: string | null) {
	if (!draggedLink) return;

	const homeKey = draggedLink.homeKey;
	const homeIds = draggedLink.homeIds;
	const id = draggedLink.id;

	let key: string | null = null;
	let orderedIds: string[] = [];
	for (const [k, ids] of linkPreview) {
		if (ids.includes(id)) {
			key = k;
			orderedIds = ids;
			break;
		}
	}

	if (key === null) {
		if (gridKey && gridKey !== homeKey && gridKey !== '') {
			key = gridKey;
			orderedIds = containerLinks(gridKey).map((l) => l.id).concat(id);
		} else {
			// dropped home without preview: nothing to change
			clearLinkPreview();
			return;
		}
	} else if (key === homeKey && sameIds(orderedIds, homeIds)) {
		clearLinkPreview();
		return;
	}

	dndCommitPending = true;
	dragState.clear();

	const destinationKey = key;
	const destinationIds = orderedIds;
	setTimeout(() => {
		dndCommitPending = false;
		commits.links(destinationKey, destinationIds);
	}, 0);
}

export const reorder = {
	setCommits: (next: CommitHandlers) => (commits = next),
	setSources: (next: Sources) => (sources = next),
	isDraggedLink,
	isDraggedFolder,
	containerLinks,
	orderedFolders,
	onLinkCardDragOver,
	onGridDragOver,
	onGridDrop,
	onFolderDragOver,
	startFolderDrag,
	onFolderSurfaceDrop,
	clearLinkPreview,
	clearAllDnd
};
