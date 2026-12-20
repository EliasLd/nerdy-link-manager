<script lang="ts">
	import type { Snippet } from 'svelte';

	let {
		tag,
		title,
		hint,
		children
	}: {
		tag: string;
		title: string;
		hint?: string;
		children?: Snippet;
	} = $props();
</script>

<div class="mx-auto max-w-md border border-white/10 rounded-xl px-8 py-10 text-center">
	<span class="font-mono text-xs text-gray-500">{tag}</span>
	<p class="mt-1 text-gray-300">{title}</p>
	{#if hint}
		<p class="mt-1 text-xs text-gray-500">{hint}</p>
	{/if}
	{#if children}
		<div class="mt-5 flex items-center justify-center gap-2">
			{@render children()}
		</div>
	{/if}
</div>
