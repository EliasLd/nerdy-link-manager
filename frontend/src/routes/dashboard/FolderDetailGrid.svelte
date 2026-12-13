<script lang="ts">
	import { flip } from 'svelte/animate';
	import type { Snippet } from 'svelte';
	import { reorder } from './reorder.svelte';
	import type { FolderItem, LinkItem } from '$lib/types';

	let {
		folders,
		selectedFolder,
		linkCard,
		folderCard
	}: {
		folders: FolderItem[];
		selectedFolder: FolderItem;
		linkCard: Snippet<[LinkItem]>;
		folderCard: Snippet<[FolderItem]>;
	} = $props();
</script>

<div
	class="grid grid-cols-4 sm:grid-cols-7 lg:grid-cols-10 gap-2"
	role="list"
	aria-label="folders and links"
	ondragover={reorder.onGridDragOver}
	ondrop={(e) => reorder.onGridDrop(e, selectedFolder.id)}
>
	{#each folders as folder (folder.id)}
		{#if folder.id === selectedFolder.id}
			{@render folderCard(folder)}
			{#each reorder.containerLinks(selectedFolder.id) as link, i (link.id)}
				<div
					role="listitem"
					animate:flip={{ duration: 150 }}
					class:opacity-40={reorder.isDraggedLink(link)}
					ondragover={(e) => reorder.onLinkCardDragOver(e, selectedFolder.id, reorder.containerLinks(selectedFolder.id), i)}
				>
					{@render linkCard(link)}
				</div>
			{/each}
		{:else}
			{@render folderCard(folder)}
		{/if}
	{/each}
</div>
