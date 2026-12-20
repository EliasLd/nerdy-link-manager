<script lang="ts">
	import { flip } from 'svelte/animate';
	import type { Snippet } from 'svelte';
	import { reorder } from './reorder.svelte';
	import type { FolderItem, LinkItem } from '$lib/types';

	let {
		folders,
		linkCard,
		onOpenFolder
	}: {
		folders: FolderItem[];
		linkCard: Snippet<[LinkItem]>;
		onOpenFolder: (folder: FolderItem) => void;
	} = $props();
</script>

<div class="mb-6">
	<div class="flex items-center gap-3 mb-2">
		<span class="text-sm font-semibold text-gray-300">unsorted</span>
		<span class="text-xs text-gray-500">{reorder.containerLinks('main').length} links</span>
		<span class="flex-1 h-px bg-white/10"></span>
	</div>
	<div
		class="grid grid-cols-4 sm:grid-cols-7 lg:grid-cols-10 gap-2"
		role="list"
		aria-label="links"
		ondragover={reorder.onGridDragOver}
		ondrop={(e) => reorder.onGridDrop(e, 'main')}
	>
		{#each reorder.containerLinks('main') as link, i (link.id)}
			<div
				role="listitem"
				animate:flip={{ duration: 150 }}
				class:opacity-40={reorder.isDraggedLink(link)}
				ondragover={(e) => reorder.onLinkCardDragOver(e, 'main', reorder.containerLinks('main'), i)}
			>
				{@render linkCard(link)}
			</div>
		{/each}
	</div>
</div>

{#each reorder.orderedFolders(folders) as folder, fi (folder.id)}
	<div class="mb-6" animate:flip={{ duration: 150 }}>
		<button
			class={`flex w-full items-center gap-3 mb-2 text-left cursor-pointer group ${reorder.isDraggedFolder(folder) ? 'opacity-40' : ''}`}
			onclick={() => onOpenFolder(folder)}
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
			role="list"
			aria-label={`links in ${folder.name}`}
			ondragover={reorder.onGridDragOver}
			ondrop={(e) => reorder.onGridDrop(e, folder.id)}
		>
			{#if reorder.containerLinks(folder.id).length === 0}
				<p class="text-xs text-gray-500">no links</p>
			{:else}
				{#each reorder.containerLinks(folder.id) as link, i (link.id)}
					<div
						role="listitem"
						animate:flip={{ duration: 150 }}
						class:opacity-40={reorder.isDraggedLink(link)}
						ondragover={(e) => reorder.onLinkCardDragOver(e, folder.id, reorder.containerLinks(folder.id), i)}
					>
						{@render linkCard(link)}
					</div>
				{/each}
			{/if}
		</div>
	</div>
{/each}
