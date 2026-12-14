<script lang="ts">
	import { createEventDispatcher, onMount } from 'svelte';
	import Modal from './Modal.svelte';
	import { api } from '$lib/api';
	import type { StatsSummary } from '$lib/types';

	const dispatch = createEventDispatcher<{ close: void }>();

	const WINDOW_DAYS = 30;

	let summary: StatsSummary | null = $state(null);
	let error = $state('');

	const peak = $derived(maxClicks(summary));

	onMount(() => {
		api.getStats(WINDOW_DAYS)
			.then((s) => (summary = s))
			.catch(() => (error = 'failed to load stats'));
	});

	function close() {
		dispatch('close');
	}

	function maxClicks(s: StatsSummary | null): number {
		if (!s) return 0;
		return Math.max(0, ...s.clicksOverTime.map((p) => p.clicks));
	}
</script>

<Modal size="lg" padding={5} on:close={close}>
	<div class="flex items-start justify-between gap-3">
		<h3 class="font-semibold text-white">stats://</h3>
		<button class="btn-ghost !px-2 !py-1" onclick={close}>✕</button>
	</div>

	{#if error}
		<p class="text-red-400 text-sm mt-4">{error}</p>
	{:else if !summary}
		<p class="text-gray-400 text-sm mt-4">loading...</p>
	{:else}
		<p class="text-sm font-mono text-gray-400 mt-4">
			total_clicks: <span class="text-white">{summary.totalClicks}</span>
		</p>

		<div class="mt-5">
			<p class="text-xs uppercase tracking-widest text-gray-500 mb-2">Top links</p>
			{#if summary.topLinks.length === 0}
				<p class="text-sm text-gray-500">no clicks recorded yet</p>
			{:else}
				<ul class="space-y-2">
					{#each summary.topLinks as link, i}
						<li class="flex items-center gap-3 text-sm">
							<span class="font-mono text-gray-500 w-5 text-right shrink-0">{i + 1}.</span>
							<span class="truncate text-white/90">{link.name}</span>
							<span class="ml-auto font-mono text-xs text-gray-400 shrink-0">{link.clicks ?? 0}×</span>
						</li>
					{/each}
				</ul>
			{/if}
		</div>

		<div class="mt-5">
			<p class="text-xs uppercase tracking-widest text-gray-500 mb-2">Last {WINDOW_DAYS} days</p>
			{#if peak === 0}
				<p class="text-sm text-gray-500 mb-2">no activity in this window</p>
			{/if}
			<div
				class="flex items-end gap-[3px] h-24 border-b border-white/15"
				role="img"
				aria-label="clicks per day, last {WINDOW_DAYS} days"
			>
				{#each summary.clicksOverTime as point}
					<div class="flex-1 h-full flex items-end" title="{point.date}: {point.clicks}">
						{#if point.clicks > 0}
							<div
								class="w-full bg-white/50 hover:bg-white/80 rounded-t-[2px]"
								style={`height: ${Math.max(8, Math.round((point.clicks / peak) * 100))}%`}
							></div>
						{/if}
					</div>
				{/each}
			</div>
			<div class="flex justify-between font-mono text-[10px] text-gray-500 mt-1">
				<span>{summary.clicksOverTime[0]?.date}</span>
				<span>{summary.clicksOverTime[summary.clicksOverTime.length - 1]?.date}</span>
			</div>
		</div>
	{/if}
</Modal>
