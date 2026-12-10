<script lang="ts">
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';
	import { flip } from 'svelte/animate';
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
	import SearchBar from '$lib/components/SearchBar.svelte';
	import ChangePasswordModal from '$lib/components/ChangePasswordModal.svelte';
	import SettingsDialog from '$lib/components/SettingsDialog.svelte';
    import Clock from '$lib/components/Clock.svelte';
    import { settings } from '$lib/settings.svelte';
    import { idFromPayload } from '$lib/dnd.svelte';
    import { reorder } from './reorder.svelte';

	let links = $state<LinkItem[]>([]);
    let allLinks = $state<LinkItem[]>([]);
	let folders = $state<FolderItem[]>([]);
	let loading = $state(true);
	let error = $state('');

	let showAddMenu = $state(false);
	let showCreateModal = $state(false);
	let showFolderModal = $state(false);
	let showEditModal = $state(false);
	let showDeleteModal = $state(false);
	let showDetailsModal = $state(false);
	let showAddToFolder = $state(false);
	let showChangePassword = $state(false);
	let showSettings = $state(false);

	let selectedLink = $state<LinkItem | null>(null);
	let selectedFolder = $state<FolderItem | null>(null);

	let showRenameFolderModal = $state(false);
	let showDeleteFolderModal = $state(false);
	let folderActionTarget = $state<FolderItem | null>(null);

	// ---- reorder wiring ----
	// The reorder store previews orders over this page's data; the page owns
	// the api calls that commit a previewed order
	reorder.setSources({
		loose: () => looseLinks,
		byFolder: (id) => linksByFolder.get(id) ?? [],
		all: () => allLinks,
		folders: () => folders
	});

	reorder.setCommits({
		links: (key, orderedIds) => {
			commitLinkOrder(key, orderedIds);
			api.reorderLinks(key === 'main' ? null : key, orderedIds)
				.then(() => loadAll(selectedFolder?.id ?? null, true))
				.catch((err) => {
					error = err instanceof Error ? err.message : 'Failed to reorder links';
					setTimeout(() => (error = ''), 4000);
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
					error = err instanceof Error ? err.message : 'Failed to reorder folders';
					setTimeout(() => (error = ''), 4000);
					loadAll(selectedFolder?.id ?? null);
				});
		}
	});

	// Layout sources for the main dashboard view (allLinks is always the full list)
	let looseLinks = $derived(allLinks.filter((l) => !l.folderId));
	let linksByFolder = $derived(
		new Map(folders.map((f) => [f.id, allLinks.filter((l) => l.folderId === f.id)]))
	);
	let idToLink = $derived(new Map(allLinks.map((l) => [l.id, l])));
	// Container key of the folder drill-down ('' renders nothing)
	let drillKey = $derived(selectedFolder?.id ?? '');

	let folderById = $derived(new Map(folders.map((f) => [f.id, f])));
	let foldersInOrder = $derived(
		reorder.orderedFolders(folders)
	);

    onMount(() => {
        // Keep onMount callback sync so Svelte picks up the returned cleanup
        let cleanup: (() => void) | undefined;

        (async () => {
            if (!isAuthenticated()) {
                await goto('/auth');
                return;
            }
            await loadAll();

            const onKeydown = (e: KeyboardEvent) => {
                // Don't trigger shortcuts when typing in an input/textarea/contenteditable
                if (isEditableTarget(e.target)) return;

                // If another modal/dialog is open, ignore shortcuts (optional but safer)
                if (
                    showCreateModal ||
                    showFolderModal ||
                    showEditModal ||
                    showDetailsModal ||
                    showDeleteModal ||
                    showAddToFolder ||
                    showRenameFolderModal ||
                    showDeleteFolderModal ||
                    showChangePassword ||
                    showSettings
                ) {
                    return;
                }

                // If AddMenu is open: handle L/F/Escape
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

                // Open AddMenu with "a"
                if (e.key.toLowerCase() === 'a') {
                    e.preventDefault();
                    showAddMenu = true;
                }
            };

            document.addEventListener('keydown', onKeydown);
            document.addEventListener('dragend', reorder.clearAllDnd);
            cleanup = () => {
                document.removeEventListener('keydown', onKeydown);
                document.removeEventListener('dragend', reorder.clearAllDnd);
            };
        })();

        return () => cleanup?.();
    });

    async function loadAll(folderId?: string | null, silent = false) {
        if (!silent) loading = true;
        error = '';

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
            error = e instanceof Error ? e.message : 'Failed to load data';
        } finally {
            loading = false;
        }
    }

	async function openLink(link: LinkItem) {
		try {
			await api.registerClick(link.id);
			await loadAll(selectedFolder?.id ?? null);
		} catch {}
		window.open(link.url, '_blank', 'noopener,noreferrer');
	}

	function openAddMenu() { showAddMenu = true; }
	function openCreate() { showCreateModal = true; }
	function openFolderCreate() { showFolderModal = true; }

    function isEditableTarget(target: EventTarget | null) {
        const el = target as HTMLElement | null;
        return !!(
            el &&
            (el.tagName === 'INPUT' ||
                el.tagName === 'TEXTAREA' ||
                (el as HTMLElement).isContentEditable)
        );
    }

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
			error = e instanceof Error ? e.message : 'Failed to create link';
            setTimeout(() => (error = ''), 4000);
		}
	}

	async function createFolder(e: CustomEvent<CreateFolderPayload>) {
		try {
			await api.createFolder(e.detail);
			showFolderModal = false;
			await loadAll(selectedFolder?.id ?? null);
		} catch (e) {
			error = e instanceof Error ? e.message : 'Failed to create folder';
            setTimeout(() => (error = ''), 4000);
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
            error = e instanceof Error ? e.message : 'Failed to update link';
            setTimeout(() => (error = ''), 4000);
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
            error = e instanceof Error ? e.message : 'Failed to update link folder';
            setTimeout(() => (error = ''), 4000);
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
			error = e instanceof Error ? e.message : 'Failed to delete link';
            setTimeout(() => (error = ''), 4000);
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
			error = e instanceof Error ? e.message : 'Failed to rename folder';
            setTimeout(() => (error = ''), 4000);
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
			error = e instanceof Error ? e.message : 'Failed to delete folder';
            setTimeout(() => (error = ''), 4000);
		}
	}

	async function removeFromFolder(link: LinkItem) {
		try {
			await api.updateLink(link, { folderId: null });
			await loadAll(selectedFolder?.id ?? null);
		} catch (e) {
			error = e instanceof Error ? e.message : 'Failed to remove from folder';
            setTimeout(() => (error = ''), 4000);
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
			error = err instanceof Error ? err.message : 'Failed to change password';
            setTimeout(() => (error = ''), 4000);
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
            error = err instanceof Error ? err.message : 'Failed to move link to folder';
            setTimeout(() => (error = ''), 4000);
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
            error = err instanceof Error ? err.message : 'Failed to move link to all links';
            setTimeout(() => (error = ''), 4000);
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
            <button class="btn-primary !p-0 w-9 h-9 grid place-items-center font-bold leading-none" onclick={openAddMenu}>+</button>
            <button
                class="btn-ghost !p-0 w-9 h-9 grid place-items-center"
                onclick={() => (showSettings = true)}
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
                class={`btn-ghost transition ${allLinksDragOver ? 'border-white/80 bg-white/10 text-white' : ''}`}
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

    {#if error}
        <div class="mb-4 rounded-lg border border-red-500/40 bg-red-500/10 text-red-300 px-4 py-3 flex items-start gap-3 w-sm">
            <div class="flex-1 text-sm">{error}</div>
            <button
                type="button"
                class="text-red-300 hover:text-red-200 transition"
                onclick={() => (error = '')}
                aria-label="Dismiss error"
            >
                ✕
            </button>
        </div>
    {/if}

	{#snippet linkCard(link: LinkItem)}
		<LinkCompactCard
			{link}
			on:open={(e) => openLink(e.detail)}
			on:details={(e) => openDetails(e.detail)}
			on:edit={(e) => openEdit(e.detail)}
			on:addToFolder={(e) => openAddToFolder(e.detail)}
			on:delete={(e) => openDelete(e.detail)}
			on:removeFromFolder={(e) => removeFromFolder(e.detail)}
			on:iconError={(e) => (error = e.detail)}
			on:iconUpdated={() => loadAll(selectedFolder?.id ?? null)}
		/>
	{/snippet}

	{#if loading}
		<p class="text-gray-400">Loading...</p>
	{:else if selectedFolder}
		<div
			class="grid grid-cols-4 sm:grid-cols-7 lg:grid-cols-10 gap-2"
			ondragover={reorder.onGridDragOver}
			ondrop={(e) => reorder.onGridDrop(e, drillKey)}
		>
			{#each folders as folder (folder.id)}
				{#if folder.id === selectedFolder.id}
					<FolderCard
						folder={folder}
						on:open={(e) => openFolder(e.detail)}
						on:rename={(e) => openRenameFolder(e.detail)}
						on:delete={(e) => openDeleteFolder(e.detail)}
						on:dropLink={dropLinkOnFolder}
					/>
					{#each reorder.containerLinks(drillKey) as link, i (link.id)}
						<div
							animate:flip={{ duration: 150 }}
							class:opacity-40={reorder.isDraggedLink(link)}
							ondragover={(e) => reorder.onLinkCardDragOver(e, drillKey, reorder.containerLinks(drillKey), i)}
						>
							{@render linkCard(link)}
						</div>
					{/each}
				{:else}
					<FolderCard
						folder={folder}
						on:open={(e) => openFolder(e.detail)}
						on:rename={(e) => openRenameFolder(e.detail)}
						on:delete={(e) => openDeleteFolder(e.detail)}
						on:dropLink={dropLinkOnFolder}
					/>
				{/if}
			{/each}
		</div>
	{:else if settings.layout === 'sections'}
		<div class="mb-6">
			<div class="flex items-center gap-3 mb-2">
				<span class="text-sm font-semibold text-gray-300">unsorted</span>
				<span class="text-xs text-gray-500">{looseLinks.length} links</span>
				<span class="flex-1 h-px bg-white/10"></span>
			</div>
			<div
				class="grid grid-cols-4 sm:grid-cols-7 lg:grid-cols-10 gap-2"
				ondragover={reorder.onGridDragOver}
				ondrop={(e) => reorder.onGridDrop(e, 'main')}
			>
				{#each reorder.containerLinks('main') as link, i (link.id)}
					<div
						animate:flip={{ duration: 150 }}
						class:opacity-40={reorder.isDraggedLink(link)}
						ondragover={(e) => reorder.onLinkCardDragOver(e, 'main', reorder.containerLinks('main'), i)}
					>
						{@render linkCard(link)}
					</div>
				{/each}
			</div>
		</div>

		{#each foldersInOrder as folder, fi (folder.id)}
			<div class="mb-6" animate:flip={{ duration: 150 }}>
				<button
					class={`flex w-full items-center gap-3 mb-2 text-left cursor-pointer group ${reorder.isDraggedFolder(folder) ? 'opacity-40' : ''}`}
					onclick={() => openFolder(folder)}
					title="Open folder"
					draggable="true"
					ondragstart={(e) => reorder.startFolderDrag(e, folder.id)}
					ondragover={(e) => reorder.onFolderDragOver(e, fi)}
					ondrop={reorder.onFolderSurfaceDrop}
				>
					<span class="text-sm font-semibold text-gray-300 group-hover:text-white transition">{folder.name}</span>
					<span class="text-xs text-gray-500">{reorder.containerLinks(folder.id).length} links</span>
					<span class="flex-1 h-px bg-white/10 group-hover:bg-white/25 transition"></span>
				</button>
				<div
					class="grid grid-cols-4 sm:grid-cols-7 lg:grid-cols-10 gap-2"
					ondragover={reorder.onGridDragOver}
					ondrop={(e) => reorder.onGridDrop(e, folder.id)}
				>
					{#each reorder.containerLinks(folder.id) as link, i (link.id)}
						<div
							animate:flip={{ duration: 150 }}
							class:opacity-40={reorder.isDraggedLink(link)}
							ondragover={(e) => reorder.onLinkCardDragOver(e, folder.id, reorder.containerLinks(folder.id), i)}
						>
							{@render linkCard(link)}
						</div>
					{/each}
				</div>
			</div>
		{/each}
	{:else if settings.layout === 'unfolded'}
		<div
			class="grid grid-cols-4 sm:grid-cols-7 lg:grid-cols-10 gap-2"
			ondragover={reorder.onGridDragOver}
			ondrop={(e) => reorder.onGridDrop(e, null)}
		>
			{#each reorder.containerLinks('main') as link, i (link.id)}
				<div
					animate:flip={{ duration: 150 }}
					class:opacity-40={reorder.isDraggedLink(link)}
					ondragover={(e) => reorder.onLinkCardDragOver(e, 'main', reorder.containerLinks('main'), i)}
				>
					{@render linkCard(link)}
				</div>
			{/each}
			{#each foldersInOrder as folder, fi (folder.id)}
				<div ondragover={(e) => reorder.onFolderDragOver(e, fi)} ondrop={reorder.onFolderSurfaceDrop}>
					<FolderCard
						folder={folder}
						on:open={(e) => openFolder(e.detail)}
						on:rename={(e) => openRenameFolder(e.detail)}
						on:delete={(e) => openDeleteFolder(e.detail)}
						on:dropLink={dropLinkOnFolder}
					/>
				</div>
				{#each reorder.containerLinks(folder.id) as link, i (link.id)}
					<div
						animate:flip={{ duration: 150 }}
						class:opacity-40={reorder.isDraggedLink(link)}
						ondragover={(e) => reorder.onLinkCardDragOver(e, folder.id, reorder.containerLinks(folder.id), i)}
					>
						{@render linkCard(link)}
					</div>
				{/each}
			{/each}
		</div>
	{:else}
		<div
			class="grid grid-cols-4 sm:grid-cols-7 lg:grid-cols-10 gap-2"
			ondragover={reorder.onGridDragOver}
			ondrop={(e) => reorder.onGridDrop(e, null)}
		>
			{#each foldersInOrder as folder, fi (folder.id)}
				<div animate:flip={{ duration: 150 }} ondragover={(e) => reorder.onFolderDragOver(e, fi)} ondrop={reorder.onFolderSurfaceDrop}>
					<FolderCard
						folder={folder}
						on:open={(e) => openFolder(e.detail)}
						on:rename={(e) => openRenameFolder(e.detail)}
						on:delete={(e) => openDeleteFolder(e.detail)}
						on:dropLink={dropLinkOnFolder}
					/>
				</div>
			{/each}

			{#each reorder.containerLinks('main') as link, i (link.id)}
				<div
					animate:flip={{ duration: 150 }}
					class:opacity-40={reorder.isDraggedLink(link)}
					ondragover={(e) => reorder.onLinkCardDragOver(e, 'main', reorder.containerLinks('main'), i)}
				>
					{@render linkCard(link)}
				</div>
			{/each}
		</div>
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

{#if showSettings}
	<SettingsDialog
		on:close={() => (showSettings = false)}
		on:register={() => goToRegister()}
		on:changePassword={() => (showChangePassword = true)}
		on:logout={doLogout}
	/>
{/if}
