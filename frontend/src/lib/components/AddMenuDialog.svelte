<script lang="ts">
	import { createEventDispatcher } from 'svelte';
	import Modal from './Modal.svelte';

	const dispatch = createEventDispatcher<{ close: void; addLink: void; addFolder: void }>();

	function close() { dispatch('close'); }
</script>

<Modal size="sm" padding={5} on:close={close}>
	<h2 class="text-xl font-bold text-white mb-1">Create</h2>
	<p class="text-sm text-gray-400 mb-5">[add] choose target</p>

	<div class="space-y-2">
		<button class="btn-primary w-full" onclick={() => dispatch('addLink')}>+ Add link</button>
		<button class="btn-ghost w-full" onclick={() => dispatch('addFolder')}>+ Add folder</button>
	</div>
</Modal>
