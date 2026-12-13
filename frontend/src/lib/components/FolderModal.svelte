<script lang="ts">
	import { createEventDispatcher, onMount } from 'svelte';
	import Modal from './Modal.svelte';
	import type { FolderItem } from '$lib/types';

	const dispatch = createEventDispatcher<{ close: void; save: { name: string } }>();

	let {
		mode = 'create',
		initial
	}: { mode?: 'create' | 'edit'; initial?: FolderItem | null } = $props();

	// svelte-ignore state_referenced_locally
	const seed = initial ?? null;
	let name = $state(seed?.name ?? '');
	let error = $state('');
	let nameInput: HTMLInputElement;

	function close() { dispatch('close'); }
	function submit() {
		error = '';
		if (!name.trim()) {
			error = 'Folder name is required';
			return;
		}
		dispatch('save', { name: name.trim() });
	}

	onMount(() => {
		nameInput?.focus();
	});
</script>

<Modal size="lg" padding={6} on:close={close}>
	<h2 class="text-xl font-bold text-white mb-1">
		{mode === 'create' ? 'Add folder' : 'Rename folder'}
	</h2>
	<p class="text-sm text-gray-400 mb-5">
		{mode === 'create' ? '[create] mkdir://new-folder' : '[edit] mv://folder-name'}
	</p>

	<div class="space-y-3">
		<input bind:this={nameInput} class="w-full input-nerd" placeholder="Folder name" bind:value={name} />
	</div>

	{#if error}<p class="text-red-400 text-sm mt-3">{error}</p>{/if}

	<div class="mt-5 flex items-center justify-end gap-2">
		<button class="btn-ghost" type="button" onclick={close}>Cancel</button>
		<button class="btn-primary" type="button" onclick={submit}>
			{mode === 'create' ? 'Create' : 'Save'}
		</button>
	</div>
</Modal>
