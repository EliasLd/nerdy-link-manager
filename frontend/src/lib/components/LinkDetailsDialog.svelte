<script lang="ts">
	import { createEventDispatcher } from 'svelte';
	import Modal from './Modal.svelte';
	import type { LinkItem } from '$lib/types';
	import { isLinkAlive } from '$lib/link-status';
	import { timeAgo } from '$lib/time';

	let { link }: { link: LinkItem } = $props();

	const dispatch = createEventDispatcher<{
		close: void;
		open: LinkItem;
		edit: LinkItem;
		delete: LinkItem;
	}>();

	function close() { dispatch('close'); }
</script>

<Modal size="lg" padding={5} on:close={close}>
	<div class="flex items-start justify-between gap-3">
		<div class="min-w-0">
			<h3 class="text-white font-semibold truncate">{link.name}</h3>
			<p class="text-sm text-white/80 break-all mt-1">{link.url}</p>
			{#if link.description}
				<p class="text-gray-400 text-sm mt-2">{link.description}</p>
			{/if}
		</div>
		<button class="btn-ghost !px-2 !py-1" onclick={close}>✕</button>
	</div>

	<div class="flex items-center justify-between gap-2 text-xs font-mono text-gray-400 mt-4">
		<span>clicks: <span class="text-white">{link.clicks ?? 0}</span></span>
		<span>
			{#if link.lastStatus != null}
				status: <span class={isLinkAlive(link.lastStatus) ? 'text-white' : 'text-rose-300'}>{link.lastStatus}</span>
				· checked <span class="text-white">{link.lastCheckedAt ? timeAgo(link.lastCheckedAt) : 'just now'}</span>
			{:else}
				status: <span class="text-white">never checked</span>
			{/if}
		</span>
	</div>

	<div class="mt-5 flex items-center justify-end gap-2">
		<button class="btn-ghost" onclick={() => dispatch('open', link)}>Open</button>
		<button class="btn-ghost" onclick={() => dispatch('edit', link)}>Edit</button>
		<button class="px-4 py-2 rounded-lg border border-red-500/35 text-red-300 hover:bg-red-500/15 transition" onclick={() => dispatch('delete', link)}>Delete</button>
	</div>
</Modal>
