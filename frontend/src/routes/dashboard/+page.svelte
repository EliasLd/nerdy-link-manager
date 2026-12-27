<script lang="ts">
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';
	import { isAuthenticated, logout } from '$lib/auth';
	import { api } from '$lib/api';
	import type { LinkItem, CreateLinkPayload, UpdateLinkPayload, FolderItem, CreateFolderPayload } from '$lib/types';
	import LinkCompactCard from '$lib/components/LinkCompactCard.svelte';
	import LinkDetailsDialog from '$lib/components/LinkDetailsDialog.svelte';
	import LinkModal from '$lib/components/LinkModal.svelte';
	import FolderModal from '$lib/components/FolderModal.svelte';
	import AddMenuDialog from '$lib/components/AddMenuDialog.svelte';
	import AddToFolderDialog from '$lib/components/AddToFolderDialog.svelte';
	import FolderCard from '$lib/components/FolderCard.svelte';
	import ConfirmDialog from '$lib/components/ConfirmDialog.svelte';
	import SelectionBar from '$lib/components/SelectionBar.svelte';
	import SearchBar from '$lib/components/SearchBar.svelte';
	import ChangePasswordModal from '$lib/components/ChangePasswordModal.svelte';
	import SettingsDialog from '$lib/components/SettingsDialog.svelte';
	import StatsDialog from '$lib/components/StatsDialog.svelte';
    import Clock from '$lib/components/Clock.svelte';
    import EmptyState from '$lib/components/EmptyState.svelte';
    import { settings } from '$lib/settings.svelte';
    import { idFromPayload, dragState } from '$lib/dnd.svelte';
    import { toasts } from '$lib/toasts.svelte';
    import { isLinkDead } from '$lib/link-status';
    import { isEditableTarget, hotkeys, onHotkey } from '$lib/hotkeys.svelte';
    import { reorder } from './reorder.svelte';
    import SectionsLayout from './SectionsLayout.svelte';
    import UnfoldedGrid from './UnfoldedGrid.svelte';
    import GroupedGrid from './GroupedGrid.svelte';
    import FolderDetailGrid from './FolderDetailGrid.svelte';

	let links = $state<LinkItem[]>([]);
    let allLinks = $state<LinkItem[]>([]);
	let folders = $state<FolderItem[]>([]);
	let loading = $state(true);

	// Api failures land as toasts; sticky only where the page is unusable
	// without the warning (data load, icon refresh)
	function apiError(e: unknown, fallback: string, sticky = false) {
		toasts.error(e instanceof Error ? e.message : fallback, sticky ? { duration: 0 } : undefined);
	}

	let showAddMenu = $state(false);
	let showCreateModal = $state(false);
	let showFolderModal = $state(false);
	let showEditModal = $state(false);
	let showDeleteModal = $state(false);
	let showDetailsModal = $state(false);
	let showAddToFolder = $state(false);
	let showChangePassword = $state(false);
	let showSettings = $state(false);
	// the settings panel always opens on Account, except the empty-state
	// import shortcut that lands on Data
	let settingsTab = $state<'account' | 'data'>('account');

	function openSettings(tab: 'account' | 'data') {
		settingsTab = tab;
		showSettings = true;
	}
	let showStats = $state(false);

	let selectedLink = $state<LinkItem | null>(null);
	let selectedFolder = $state<FolderItem | null>(null);

	let showRenameFolderModal = $state(false);
	let showDeleteFolderModal = $state(false);
	let folderActionTarget = $state<FolderItem | null>(null);

	// ---- health ----
	let deadOnly = $state(false);
	let checking = $state(false);

	// deadCount counts the current view's links (all links on the main
	// dashboard, the folder's links inside a folder view); the narrowed
	// grid source itself is `viewLinks` in the layout sources below
	let deadCount = $derived(links.filter((l) => isLinkDead(l.lastStatus)).length);

	// first-run state: the whole account has neither links nor folders
	// (allLinks stays unscoped, links is view-scoped inside folders)
	let accountEmpty = $derived(allLinks.length === 0 && folders.length === 0);

	$effect(() => {
		// Nothing left to look at: drop the dead-only view instead of showing
		// an empty grid
		if (deadOnly && deadCount === 0) deadOnly = false;
	});

	async function checkAllLinks() {
		checking = true;
		try {
			const counts = await api.checkLinks();

			const dead = counts.dead > 0 ? ` (${counts.dead} dead)` : '';
			toasts.ok(`checked ${counts.checked} links${dead}`);
			await loadAll(selectedFolder?.id ?? null);
		} catch (e) {
			apiError(e, 'Failed to check links');
		} finally {
			checking = false;
		}
	}

	// ---- reorder wiring ----
	// The reorder store previews orders over this page's data; the page owns
	// the api calls that commit a previewed order
	reorder.setSources({
		loose: () => looseLinks,
		byFolder: (id) => linksByFolder.get(id) ?? [],
		all: () => viewLinks,
		folders: () => folders
	});

	reorder.setCommits({
		links: (key, orderedIds) => {
			commitLinkOrder(key, orderedIds);
			api.reorderLinks(key === 'main' ? null : key, orderedIds)
				.then(() => loadAll(selectedFolder?.id ?? null, true))
				.catch((err) => {
					apiError(err, 'Failed to reorder links');
					loadAll(selectedFolder?.id ?? null);
				});
		},
		folders: (orderedIds) => {
			folders = orderedIds
				.map((id) => folderById.get(id))
				.filter((f): f is FolderItem => !!f);

			api.reorderFolders(orderedIds)
				.then(() => loadAll(selectedFolder?.id ?? null, true))
				.catch((err) => {
					apiError(err, 'Failed to reorder folders');
					loadAll(selectedFolder?.id ?? null);
				});
		}
	});

	// Layout sources for the main dashboard view (allLinks is always the full
	// list; viewLinks narrows it when the dead-only filter is active)
	let viewLinks = $derived(deadOnly ? allLinks.filter((l) => isLinkDead(l.lastStatus)) : allLinks);
	let looseLinks = $derived(viewLinks.filter((l) => !l.folderId));
	let linksByFolder = $derived(
		new Map(folders.map((f) => [f.id, viewLinks.filter((l) => l.folderId === f.id)]))
	);
	let idToLink = $derived(new Map(allLinks.map((l) => [l.id, l])));

	let folderById = $derived(new Map(folders.map((f) => [f.id, f])));

	// ---- selection ----
	// Modifier clicks collect links; the anchor seeds shift-ranges over the
	// rendered order of the clicked card's container. The view-defining
	// states below invalidate the set whenever any of them changes.
	let selected = $state<Set<string>>(new Set());
	let anchor: string | null = null;
	let selectionActive = $derived(selected.size > 0);

	$effect(() => {
		selectedFolder?.id;
		deadOnly;
		settings.layout;
		selected = new Set();
		anchor = null;
	});

	$effect(() => {
		// DnD is off while a selection is active or the dead-only filter
		// narrows the view: a reorder must span whole containers and a
		// filtered list is only part of one
		dragState.disabled = selectionActive || deadOnly;
	});

	function onCardSelect(link: LinkItem, shift: boolean) {		let order: string[];
		if (settings.layout === 'unfolded') {
			order = viewLinks.map((l) => l.id);
		} else if (link.folderId) {
			order = (linksByFolder.get(link.folderId) ?? []).map((l) => l.id);
		} else {
			order = looseLinks.map((l) => l.id);
		}

		// shift extends from the anchor through the clicked card (union
		// with everything already selected); the anchor itself only moves
		// on plain toggles
		if (shift && anchor && order.includes(anchor)) {
			const from = order.indexOf(anchor);
			const to = order.indexOf(link.id);
			const rangeIds = order.slice(Math.min(from, to), Math.max(from, to) + 1);
			selected = new Set([...selected, ...rangeIds]);
			return;
		}

		anchor = link.id;
		const next = new Set(selected);
		if (next.has(link.id)) next.delete(link.id);
		else next.add(link.id);
		selected = next;
	}

	// ---- bulk actions on the selection ----
	let showBulkFolderDialog = $state(false);
	let showBulkDelete = $state(false);

	// "move out" only makes sense when the selection actually holds
	// foldered links; already-loose ones would be skipped by the endpoint
	let moveOutVisible = $derived([...selected].some((id) => idToLink.get(id)?.folderId));

	function clearSelection() {
		selected = new Set();
		anchor = null;
	}

	async function bulkAssignFolder(folderId: string | null) {
		const ids = [...selected];
		if (ids.length === 0) return;

		try {
			const res = await api.bulkLinks('move', ids, folderId);
			const moved = res.moved ?? ids.length;
			toasts.ok(`moved ${moved} ${moved === 1 ? 'link' : 'links'}`);
			showBulkFolderDialog = false;
			clearSelection();
			await loadAll(selectedFolder?.id ?? null);
		} catch (e) {
			apiError(e, 'Failed to move links');
		}
	}

	async function bulkDeleteLinks() {
		const ids = [...selected];
		if (ids.length === 0) return;

		try {
			const res = await api.bulkLinks('delete', ids);
			const deleted = res.deleted ?? ids.length;
			toasts.ok(`deleted ${deleted} ${deleted === 1 ? 'link' : 'links'}`);
			showBulkDelete = false;
			clearSelection();
			await loadAll(selectedFolder?.id ?? null);
		} catch (e) {
			apiError(e, 'Failed to delete links');
		}
	}

    onMount(() => {
        // Keep onMount callback sync so Svelte picks up the returned cleanup
        let cleanup: (() => void) | undefined;

        (async () => {
            if (!isAuthenticated()) {
                await goto('/auth');
                return;
            }
            // Shortcuts sync with the account; a failed load just keeps
            // the registry defaults
            api.getSettings()
                .then((stored) => hotkeys.load(stored))
                .catch(() => {});

            await loadAll();

            const onKeydown = (e: KeyboardEvent) => {
                // Menu-local confirm keys only: the other keyboard shortcuts
                // (open this menu, search focus) live in the hotkey registry
                if (isEditableTarget(e.target)) return;

                if (showAddMenu) {
                    const k = e.key.toLowerCase();

                    if (k === 'escape') {
                        e.preventDefault();
                        showAddMenu = false;
                        return;
                    }
                    if (k === 'l') {
                        e.preventDefault();
                        showAddMenu = false;
                        showCreateModal = true;
                        return;
                    }
                    if (k === 'f') {
                        e.preventDefault();
                        showAddMenu = false;
                        showFolderModal = true;
                        return;
                    }
                    return;
                }

                // Escape clears a card selection; open dialogs keep their
                // own close-on-escape and take priority
                if (e.key === 'Escape' && selected.size > 0 && !document.querySelector('[data-open-dialog]')) {
                    selected = new Set();
                    anchor = null;
                }
            };

            const stopAddHotkey = onHotkey('addMenu', () => openAddMenu());
            const stopSettingsHotkey = onHotkey('settings', () =>
                showSettings ? (showSettings = false) : openSettings('account')
            );

            document.addEventListener('keydown', onKeydown);
            document.addEventListener('dragend', reorder.clearAllDnd);
            cleanup = () => {
                stopAddHotkey();
                stopSettingsHotkey();
                document.removeEventListener('keydown', onKeydown);
                document.removeEventListener('dragend', reorder.clearAllDnd);
            };
        })();

        return () => cleanup?.();
    });

    async function loadAll(folderId?: string | null, silent = false) {
        if (!silent) loading = true;

        try {
            const [folderLinks, allFolders, globalLinks] = await Promise.all([
                api.getLinks(true, folderId ?? undefined),
                api.getFolders(),
                api.getLinks(true)
            ]);

            folders = allFolders;
            links = folderLinks;
            allLinks = globalLinks;

        } catch (e) {
            apiError(e, 'Failed to load data', true);
        } finally {
            loading = false;
        }
    }

	async function openLink(link: LinkItem) {
		// Open first: the popup must happen inside the user gesture or
		// strict popup blockers refuse it; the click counter follows
		window.open(link.url, '_blank', 'noopener,noreferrer');
		try {
			await api.registerClick(link.id);
		} catch {}
		await loadAll(selectedFolder?.id ?? null);
	}

	function openAddMenu() { showAddMenu = true; }
	function openCreate() { showCreateModal = true; }
	function openFolderCreate() { showFolderModal = true; }

	function openDetails(link: LinkItem) {
		selectedLink = link;
		showDetailsModal = true;
	}

	function openEdit(link: LinkItem) {
		selectedLink = link;
		showEditModal = true;
	}

	function openDelete(link: LinkItem) {
		selectedLink = link;
		showDeleteModal = true;
	}

	function openAddToFolder(link: LinkItem) {
		selectedLink = link;
		showAddToFolder = true;
	}

	function openFolder(folder: FolderItem) {
		selectedFolder = folder;
		loadAll(folder.id);
	}

	function clearFolderFilter() {
		selectedFolder = null;
		loadAll();
	}

	async function createLink(e: CustomEvent<CreateLinkPayload>) {
		try {
			await api.createLink(e.detail);
			showCreateModal = false;
			await loadAll(selectedFolder?.id ?? null);
		} catch (e) {
			apiError(e, 'Failed to create link');
		}
	}

	async function createFolder(e: CustomEvent<CreateFolderPayload>) {
		try {
			await api.createFolder(e.detail);
			showFolderModal = false;
			await loadAll(selectedFolder?.id ?? null);
		} catch (e) {
			apiError(e, 'Failed to create folder');
		}
	}

	async function editLink(e: CustomEvent<UpdateLinkPayload>) {
        if (!selectedLink) return;
        try {
            await api.updateLink(selectedLink, {
                name: e.detail.name,
                url: e.detail.url,
                description: e.detail.description
            });
            showEditModal = false;
            showDetailsModal = false;
            selectedLink = null;
            await loadAll(selectedFolder?.id ?? null);
        } catch (e) {
            apiError(e, 'Failed to update link');
        }
    }

	async function assignFolder(folderId: string | null) {
        if (!selectedLink) return;
        try {
            await api.updateLink(selectedLink, {
                folderId: folderId ? Number(folderId) : null
            });
            showAddToFolder = false;
            selectedLink = null;
            await loadAll(selectedFolder?.id ?? null);
        } catch (e) {
            apiError(e, 'Failed to update link folder');
        }
    }

	async function deleteLink() {
		if (!selectedLink) return;
		try {
			await api.deleteLink(selectedLink.id);
			showDeleteModal = false;
			showDetailsModal = false;
			selectedLink = null;
			await loadAll(selectedFolder?.id ?? null);
		} catch (e) {
			apiError(e, 'Failed to delete link');
		}
	}

	function openRenameFolder(folder: FolderItem) {
		folderActionTarget = folder;
		showRenameFolderModal = true;
	}

	function openDeleteFolder(folder: FolderItem) {
		folderActionTarget = folder;
		showDeleteFolderModal = true;
	}

	async function renameFolder(e: CustomEvent<CreateFolderPayload>) {
		if (!folderActionTarget) return;
		try {
			await api.updateFolder(folderActionTarget.id, { name: e.detail.name });
			showRenameFolderModal = false;
			folderActionTarget = null;
			await loadAll(selectedFolder?.id ?? null);
		} catch (e) {
			apiError(e, 'Failed to rename folder');
		}
	}

	async function deleteFolder() {
		if (!folderActionTarget) return;
		try {
			await api.deleteFolder(folderActionTarget.id);

			// si on était dans ce folder, revenir au dashboard normal
			if (selectedFolder?.id === folderActionTarget.id) {
				selectedFolder = null;
			}

			showDeleteFolderModal = false;
			folderActionTarget = null;
			await loadAll(selectedFolder?.id ?? null);
		} catch (e) {
			apiError(e, 'Failed to delete folder');
		}
	}

	async function removeFromFolder(link: LinkItem) {
		try {
			await api.updateLink(link, { folderId: null });
			await loadAll(selectedFolder?.id ?? null);
		} catch (e) {
			apiError(e, 'Failed to remove from folder');
		}
	}

	async function doLogout() {
		logout();
		await goto('/auth');
	}

	async function goToRegister() {
		await goto('/register');
	}

	async function handleChangePassword(e: CustomEvent<{ current: string; next: string }>) {
		try {
			await api.changePassword(e.detail.current, e.detail.next);
			logout();
			await goto('/auth');
		} catch (err) {
			apiError(err, 'Failed to change password');
		}
	}

    async function dropLinkOnFolder(e: CustomEvent<{ linkId: string; folder: FolderItem }>) {
        const { linkId, folder } = e.detail;
        const link = links.find((l) => l.id === linkId);
        if (!link) return;

        try {
            await api.updateLink(link, { folderId: Number(folder.id) });
            await loadAll(selectedFolder?.id ?? null);
        } catch (err) {
            apiError(err, 'Failed to move link to folder');
        }
    }

    let allLinksDragOver = $state(false);

    function onAllLinksDragOver(e: DragEvent) {
        e.preventDefault();
        allLinksDragOver = true;
        if (e.dataTransfer) e.dataTransfer.dropEffect = 'move';
    }

    function onAllLinksDragLeave() {
        allLinksDragOver = false;
    }

    async function onAllLinksDrop(e: DragEvent) {
        e.preventDefault();
        allLinksDragOver = false;

        const payload = idFromPayload(e.dataTransfer?.getData('text/plain'));
        if (!payload || payload.kind !== 'link') return;

        const link = links.find((l) => l.id === payload.id);
        if (!link) return;

        try {
            await api.updateLink(link, { folderId: null });
            await loadAll(selectedFolder?.id ?? null);
        } catch (err) {
            apiError(err, 'Failed to move link to all links');
        }
    }


    // Swaps every member to its committed object in one array assignment so
    // the keyed grids render the new order in a single flush: writing slots
    // one by one would transiently duplicate ids and crash the keyed each
    function commitLinkOrder(key: string, orderedIds: string[]) {
        const committed = new Map<string, LinkItem>();
        for (const id of orderedIds) {
            const link = idToLink.get(id);
            if (link) committed.set(id, { ...link, folderId: key === 'main' ? null : key });
        }
        allLinks = allLinks.map((l) => committed.get(l.id) ?? l);
        reorder.clearLinkPreview();
    }
</script>

<main class="min-h-screen px-4 py-8 max-w-5xl mx-auto">
    <header class="flex items-center justify-between gap-3 mb-6">
        <div class="min-w-0">
            <p class="text-gray-400 text-md md:text-xl font-bold">
                {selectedFolder ? `folder://${selectedFolder.name}` : 'read://links'}
            </p>
        </div>

        <div class="hidden md:flex flex-1 justify-center">
            <Clock />
        </div>

        <div class="flex items-center gap-2">
            <button
                class="btn-ghost !p-0 w-9 h-9 grid place-items-center"
                onclick={() => (showStats = true)}
                aria-label="Open stats"
                title="Stats"
            >
                <svg viewBox="0 0 24 24" class="w-5 h-5" fill="currentColor" aria-hidden="true">
                    <path d="M4 4.5h1.5v14.6H4zM10.5 8h1.5v11.1h-1.5zM17 11.5h1.5v7.6H17zM2.5 20.5h19V22h-19z"/>
                </svg>
            </button>
            <button class="btn-primary !p-0 w-9 h-9 grid place-items-center font-bold leading-none" onclick={openAddMenu}>+</button>
            <button
                class="btn-ghost !p-0 w-9 h-9 grid place-items-center"
                onclick={() => openSettings('account')}
                aria-label="Open settings"
                title="Settings"
            >
                <svg viewBox="0 0 24 24" class="w-5 h-5" fill="currentColor" aria-hidden="true">
                    <path d="M19.14 12.94c.04-.3.06-.61.06-.94 0-.32-.02-.64-.07-.94l2.03-1.58c.18-.14.23-.41.12-.61l-1.92-3.32c-.12-.22-.37-.29-.59-.22l-2.39.96c-.5-.38-1.03-.7-1.62-.94l-.36-2.54c-.04-.24-.24-.41-.48-.41h-3.84c-.24 0-.43.17-.47.41l-.36 2.54c-.59.24-1.13.57-1.62.94l-2.39-.96c-.22-.08-.47 0-.59.22L2.74 8.87c-.12.21-.08.47.12.61l2.03 1.58c-.05.3-.09.63-.09.94s.02.64.07.94l-2.03 1.58c-.18.14-.23.41-.12.61l1.92 3.32c.12.22.37.29.59.22l2.39-.96c.5.38 1.03.7 1.62.94l.36 2.54c.05.24.24.41.48.41h3.84c.24 0 .44-.17.47-.41l.36-2.54c.59-.24 1.13-.56 1.62-.94l2.39.96c.22.08.47 0 .59-.22l1.92-3.32c.12-.22.07-.47-.12-.61l-2.01-1.58zM12 15.6c-1.98 0-3.6-1.62-3.6-3.6s1.62-3.6 3.6-3.6 3.6 1.62 3.6 3.6-1.62 3.6-3.6 3.6z"/>
                </svg>
            </button>
        </div>
    </header>

    <div class="md:hidden mb-3 text-center">
        <Clock />
    </div>

    {#if showChangePassword}
        <ChangePasswordModal
            on:close={() => (showChangePassword = false)}
            on:submit={handleChangePassword}
        />
    {/if}

    {#if selectedFolder}
        <div class="mb-5 grid items-center gap-3 md:grid-cols-[auto_1fr_auto]">
            <button
                class={`btn-ghost transition ${allLinksDragOver ? 'border-[var(--nlm-accent)] bg-white/10 text-white' : ''}`}
                onclick={clearFolderFilter}
                ondragover={onAllLinksDragOver}
                ondragleave={onAllLinksDragLeave}
                ondrop={onAllLinksDrop}
            >
                ← All links
            </button>

            <div class="flex justify-center">
                <SearchBar
                    links={allLinks}
                    folders={folders}
                    on:select={(e) => openLink(e.detail)}
                />
            </div>

            <div class="hidden md:block min-w-[110px]"></div>
        </div>
    {:else}
        <div class="mb-5 flex justify-center">
            <SearchBar
                links={allLinks}
                folders={folders}
                on:select={(e) => openLink(e.detail)}
            />
        </div>
    {/if}

	{#if links.length > 0}
		<div class="mb-5 flex items-center justify-center gap-2">
			<button
				class="btn-ghost text-xs px-3 py-1.5 disabled:opacity-50"
				onclick={checkAllLinks}
				disabled={checking}
				title="Check every link and mark the dead ones"
			>
				{checking ? 'checking…' : 'check now'}
			</button>

			{#if deadCount > 0}
				<button
					class={`transition text-xs px-3 py-1.5 rounded-lg border font-mono ${deadOnly ? 'border-rose-400/60 bg-rose-500/15 text-rose-200' : 'border-white/25 text-gray-400 hover:text-gray-200 hover:border-white/50'}`}
					onclick={() => (deadOnly = !deadOnly)}
					aria-pressed={deadOnly}
				>
					{deadCount} dead
				</button>
			{/if}
		</div>
	{/if}

	{#snippet linkCard(link: LinkItem)}
		<LinkCompactCard
			{link}
			selected={selected.has(link.id)}
			on:select={(e) => onCardSelect(e.detail.link, e.detail.shift)}
			on:open={(e) => openLink(e.detail)}
			on:details={(e) => openDetails(e.detail)}
			on:edit={(e) => openEdit(e.detail)}
			on:addToFolder={(e) => openAddToFolder(e.detail)}
			on:delete={(e) => openDelete(e.detail)}
			on:removeFromFolder={(e) => removeFromFolder(e.detail)}
			on:iconError={(e) => toasts.error(e.detail, { duration: 0 })}
			on:iconUpdated={() => loadAll(selectedFolder?.id ?? null)}
		/>
	{/snippet}

	{#snippet folderCard(folder: FolderItem)}
		<FolderCard
			folder={folder}
			on:open={(e) => openFolder(e.detail)}
			on:rename={(e) => openRenameFolder(e.detail)}
			on:delete={(e) => openDeleteFolder(e.detail)}
			on:dropLink={dropLinkOnFolder}
		/>
	{/snippet}

	{#if loading}
		<p class="text-gray-400">Loading...</p>
	{:else if accountEmpty}
		<EmptyState
			tag="[empty]"
			title="nothing here yet"
			hint="add your first link or import bookmarks from another browser"
		>
			<button class="btn-primary" onclick={() => (showCreateModal = true)}>+ add link</button>
			<button
				class="btn-ghost"
				onclick={() => openSettings('data')}
				title="Bookmarks import lives in Settings > Data"
			>
				import bookmarks
			</button>
		</EmptyState>
	{:else if selectedFolder}
		<FolderDetailGrid
			folders={folders}
			selectedFolder={selectedFolder}
			linkCard={linkCard}
			folderCard={folderCard}
		/>
	{:else if settings.layout === 'sections'}
		<SectionsLayout folders={folders} linkCard={linkCard} onOpenFolder={openFolder} />
	{:else if settings.layout === 'unfolded'}
		<UnfoldedGrid folders={folders} linkCard={linkCard} folderCard={folderCard} />
	{:else}
		<GroupedGrid folders={folders} linkCard={linkCard} folderCard={folderCard} />
	{/if}
</main>

{#if showAddMenu}
	<AddMenuDialog
		on:close={() => (showAddMenu = false)}
		on:addLink={() => { showAddMenu = false; showCreateModal = true; }}
		on:addFolder={() => { showAddMenu = false; showFolderModal = true; }}
	/>
{/if}

{#if showCreateModal}
	<LinkModal mode="create" on:close={() => (showCreateModal = false)} on:save={createLink} />
{/if}

{#if showFolderModal}
	<FolderModal on:close={() => (showFolderModal = false)} on:save={createFolder} />
{/if}

{#if showEditModal && selectedLink}
	<LinkModal mode="edit" initial={selectedLink} on:close={() => { showEditModal = false; selectedLink = null; }} on:save={editLink} />
{/if}

{#if showDeleteModal && selectedLink}
	<ConfirmDialog
		title="Delete link"
		message={`Delete "${selectedLink.name}"? This action cannot be undone.`}
		on:close={() => { showDeleteModal = false; selectedLink = null; }}
		on:confirm={deleteLink}
	/>
{/if}

{#if showDetailsModal && selectedLink}
	<LinkDetailsDialog
		link={selectedLink}
		on:close={() => { showDetailsModal = false; selectedLink = null; }}
		on:open={(e) => openLink(e.detail)}
		on:edit={(e) => { showDetailsModal = false; openEdit(e.detail); }}
		on:delete={(e) => { showDetailsModal = false; openDelete(e.detail); }}
	/>
{/if}

{#if showRenameFolderModal && folderActionTarget}
	<FolderModal
		mode="edit"
		initial={folderActionTarget}
		on:close={() => { showRenameFolderModal = false; folderActionTarget = null; }}
		on:save={renameFolder}
	/>
{/if}

{#if showDeleteFolderModal && folderActionTarget}
	<ConfirmDialog
		title="Delete folder"
		message={`Delete "${folderActionTarget.name}"? Links inside will be moved back to the main dashboard.`}
		on:close={() => { showDeleteFolderModal = false; folderActionTarget = null; }}
		on:confirm={deleteFolder}
	/>
{/if}

{#if showAddToFolder && selectedLink}
	<AddToFolderDialog
		folders={folders}
		on:close={() => { showAddToFolder = false; selectedLink = null; }}
		on:choose={(e) => assignFolder(e.detail.folderId)}
	/>
{/if}

{#if selectionActive}
	<SelectionBar
		count={selected.size}
		moveOutVisible={moveOutVisible}
		on:move={() => (showBulkFolderDialog = true)}
		on:moveOut={() => bulkAssignFolder(null)}
		on:delete={() => (showBulkDelete = true)}
		on:clear={clearSelection}
	/>
{/if}

{#if showBulkFolderDialog}
	<AddToFolderDialog
		folders={folders}
		on:close={() => (showBulkFolderDialog = false)}
		on:choose={(e) => bulkAssignFolder(e.detail.folderId)}
	/>
{/if}

{#if showBulkDelete}
	<ConfirmDialog
		title="Delete links"
		message={`Delete ${selected.size} selected ${selected.size === 1 ? 'link' : 'links'}? This action cannot be undone.`}
		on:close={() => (showBulkDelete = false)}
		on:confirm={bulkDeleteLinks}
	/>
{/if}

{#if showSettings}
	<SettingsDialog
		initialTab={settingsTab}
		on:close={() => (showSettings = false)}
		on:register={() => goToRegister()}
		on:changePassword={() => (showChangePassword = true)}
		on:logout={doLogout}
		on:imported={() => loadAll(selectedFolder?.id ?? null)}
	/>
{/if}

{#if showStats}
	<StatsDialog on:close={() => (showStats = false)} />
{/if}
