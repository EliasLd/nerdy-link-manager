<script lang="ts">
	import { flip } from 'svelte/animate';
	import type { Snippet } from 'svelte';
	import { reorder } from './reorder.svelte';
	import type { FolderItem, LinkItem } from '$lib/types';

	let {
		folders,
		linkCard,
		folderCard
	}: {
		folders: FolderItem[];
		linkCard: Snippet<[LinkItem]>;
		folderCard: Snippet<[FolderItem]>;
	} = $props();
</script>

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
	{#each reorder.orderedFolders(folders) as folder, fi (folder.id)}
		<div ondragover={(e) => reorder.onFolderDragOver(e, fi)} ondrop={reorder.onFolderSurfaceDrop}>
			{@render folderCard(folder)}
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
