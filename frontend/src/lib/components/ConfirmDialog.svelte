<script lang="ts">
	import { createEventDispatcher } from 'svelte';
	import Modal from './Modal.svelte';

	const dispatch = createEventDispatcher<{ close: void; confirm: void }>();

	let { title = 'Confirm action', message = 'Are you sure?' }: { title?: string; message?: string } = $props();

	function close() {
		dispatch('close');
	}
	function confirm() {
		dispatch('confirm');
	}
</script>

<Modal size="md" padding={6} danger on:close={close}>
	<h2 class="text-xl font-bold text-red-300 mb-2">{title}</h2>
	<p class="text-sm text-gray-300">{message}</p>

	<div class="mt-5 flex items-center justify-end gap-2">
		<button class="btn-ghost" type="button" onclick={close}>Cancel</button>
		<button
			type="button"
			class="px-4 py-2 rounded-lg border border-red-500/35 text-red-300 hover:bg-red-500/15 transition"
			onclick={confirm}
		>
			Delete
		</button>
	</div>
</Modal>
