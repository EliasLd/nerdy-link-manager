<script lang="ts">
	import { createEventDispatcher } from 'svelte';
	import Modal from './Modal.svelte';
	import type { FolderItem } from '$lib/types';

	let { folders = [] as FolderItem[] } = $props();

	const dispatch = createEventDispatcher<{ close: void; choose: { folderId: string | null } }>();

	function close() { dispatch('close'); }
</script>

<Modal size="sm" padding={5} on:close={close}>
	<h2 class="text-lg font-bold text-white mb-1">Add to folder</h2>
	<p class="text-xs text-gray-400 mb-4">select target folder</p>

	<div class="space-y-2 max-h-72 overflow-auto">
		{#if folders.length === 0}
			<button
				class="btn-ghost w-full text-left"
				onclick={() => dispatch('choose', { folderId: null })}
			>
				No folder
			</button>
		{/if}

		{#each folders as folder (folder.id)}
			<button
				class="btn-ghost w-full text-left"
				onclick={() => dispatch('choose', { folderId: folder.id })}
			>
				{folder.name}
			</button>
		{/each}
	</div>
</Modal>
