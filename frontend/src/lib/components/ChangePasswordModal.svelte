<script lang="ts">
	import { createEventDispatcher } from 'svelte';
	import Modal from './Modal.svelte';

	const dispatch = createEventDispatcher<{ close: void; submit: { current: string; next: string } }>();

	let currentPassword = $state('');
	let newPassword = $state('');
	let confirmPassword = $state('');
	let error = $state('');

	function close() { dispatch('close'); }

	function submit() {
		error = '';
		if (!currentPassword.trim() || !newPassword.trim() || !confirmPassword.trim()) {
			error = 'All fields are required';
			return;
		}
		if (newPassword !== confirmPassword) {
			error = 'Passwords do not match';
			return;
		}
		dispatch('submit', { current: currentPassword, next: newPassword });
	}
</script>

<Modal size="md" padding={6} on:close={close}>
	<h2 class="text-xl font-bold text-white mb-1">Change password</h2>
	<p class="text-sm text-gray-400 mb-5">[auth] update://password</p>

	<div class="space-y-3">
		<input class="w-full input-nerd" placeholder="current password" type="password" bind:value={currentPassword} />
		<input class="w-full input-nerd" placeholder="new password" type="password" bind:value={newPassword} />
		<input class="w-full input-nerd" placeholder="confirm new password" type="password" bind:value={confirmPassword} />
	</div>

	{#if error}<p class="text-red-400 text-sm mt-3">{error}</p>{/if}

	<div class="mt-5 flex items-center justify-end gap-2">
		<button class="btn-ghost" type="button" onclick={close}>Cancel</button>
		<button class="btn-primary" type="button" onclick={submit}>Update</button>
	</div>
</Modal>
