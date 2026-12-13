<script lang="ts">
	import { createEventDispatcher, onMount } from 'svelte';
	import Modal from './Modal.svelte';
	import type { LinkItem } from '$lib/types';

	const dispatch = createEventDispatcher<{
		close: void;
		save: { name: string; url: string; description?: string };
	}>();

	let {
		mode = 'create',
		initial
	}: { mode?: 'create' | 'edit'; initial?: LinkItem | null } = $props();

	// svelte-ignore state_referenced_locally
	const seed = initial ?? null;
	let name = $state(seed?.name ?? '');
	let url = $state(seed?.url ?? '');
	let description = $state(seed?.description ?? '');
	let error = $state('');
	let nameInput: HTMLInputElement;

	function close() {
		dispatch('close');
	}

	function submit() {
		error = '';
		if (!name.trim()) {
			error = 'Name is required';
			return;
		}
		if (!url.trim()) {
			error = 'URL is required';
			return;
		}

		dispatch('save', {
			name: name.trim(),
			url: url.trim(),
			description: description.trim() || undefined
		});
	}

	onMount(() => {
		nameInput?.focus();
	});
</script>

<Modal size="lg" padding={6} on:close={close}>
	<h2 class="text-xl font-bold text-white mb-1">
		{mode === 'create' ? 'Add link' : 'Edit link'}
	</h2>
	<p class="text-sm text-gray-400 mb-5">
		{mode === 'create' ? '[create] insert://new-link' : '[edit] patch://existing-link'}
	</p>

	<div class="space-y-3">
		<input bind:this={nameInput} class="w-full input-nerd" placeholder="name" bind:value={name} />
		<input class="w-full input-nerd" placeholder="https://example.com" bind:value={url} />
		<textarea class="w-full input-nerd min-h-24" placeholder="description (optional)" bind:value={description}></textarea>
	</div>

	{#if error}<p class="text-red-400 text-sm mt-3">{error}</p>{/if}

	<div class="mt-5 flex items-center justify-end gap-2">
		<button class="btn-ghost" type="button" onclick={close}>Cancel</button>
		<button class="btn-primary" type="button" onclick={submit}>
			{mode === 'create' ? 'Create' : 'Save changes'}
		</button>
	</div>
</Modal>
