<script lang="ts">
	import { createEventDispatcher } from 'svelte';

	// Floating action bar for an active card selection; the dashboard owns
	// the api calls, the bar only offers the actions.
	const dispatch = createEventDispatcher<{ move: void; moveOut: void; delete: void; clear: void }>();

	let { count, moveOutVisible = false }: { count: number; moveOutVisible?: boolean } = $props();
</script>

<div
	class="fixed bottom-4 left-1/2 -translate-x-1/2 z-40 flex items-center gap-2 rounded-xl border border-[var(--nlm-accent)] bg-surface px-3 py-2 shadow-[0_8px_30px_rgba(0,0,0,0.55)]"
>
	<span class="font-mono text-xs text-gray-400 whitespace-nowrap">{count} selected</span>
	<button class="btn-ghost text-xs px-3 py-1.5 whitespace-nowrap" onclick={() => dispatch('move')}>
		move to folder
	</button>
	{#if moveOutVisible}
		<button
			class="btn-ghost text-xs px-3 py-1.5 whitespace-nowrap"
			onclick={() => dispatch('moveOut')}
			title="Send the selected links back to the main dashboard"
		>
			move out
		</button>
	{/if}
	<button
		class="text-xs px-3 py-1.5 rounded-lg border border-red-500/35 text-red-300 hover:bg-red-500/15 transition whitespace-nowrap"
		onclick={() => dispatch('delete')}
	>
		delete
	</button>
	<button
		class="text-gray-500 hover:text-gray-200 text-sm px-1.5"
		title="Clear selection"
		aria-label="Clear selection"
		onclick={() => dispatch('clear')}
	>
		×
	</button>
</div>
