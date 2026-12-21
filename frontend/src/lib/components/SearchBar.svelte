<script lang="ts">
	import { createEventDispatcher, onMount } from 'svelte';
	import type { LinkItem, FolderItem } from '$lib/types';
	import { onHotkey } from '$lib/hotkeys.svelte';
	import LetterTile from '$lib/components/LetterTile.svelte';

	type MatchSegment = { text: string; match: boolean };

	type SearchResult = {
		link: LinkItem;
		nameSegments: MatchSegment[];
		descSegments: MatchSegment[];
		score: number;
		folderName?: string;
	};

	let { links = [] as LinkItem[], folders = [] as FolderItem[] } = $props();

	const dispatch = createEventDispatcher<{ select: LinkItem }>();

	let query = $state('');
	let open = $state(false);
	let inputRef: HTMLInputElement | null = null;

	const folderMap = $derived.by(() => {
		const map = new Map<string, string>();
		for (const f of folders) map.set(f.id, f.name);
		return map;
	});

	onMount(() => {
		// The global combo lives in the hotkey registry; only the local
		// close-on-escape stays here
		const stopHotkey = onHotkey('search', openSearch);

		const onKeydown = (e: KeyboardEvent) => {
			if (e.key === 'Escape' && open) {
				e.preventDefault();
				closeSearch();
			}
		};

		document.addEventListener('keydown', onKeydown);

		return () => {
			stopHotkey();
			document.removeEventListener('keydown', onKeydown);
		};
	});

	function openSearch() {
		open = true;
		requestAnimationFrame(() => inputRef?.focus());
	}

    function closeSearch() {
        open = false;
        query = '';
        inputRef?.blur();
    }

	function normalizeText(value: string) {
		return value.toLowerCase().trim();
	}

	function fuzzyMatch(text: string, q: string) {
		const t = normalizeText(text);
		const queryText = normalizeText(q);

		let ti = 0;
		let qi = 0;

		const indices: number[] = [];

		while (ti < t.length && qi < queryText.length) {
			if (t[ti] === queryText[qi]) {
				indices.push(ti);
				qi += 1;
			}

			ti += 1;
		}

		if (qi !== queryText.length) return null;

		const span =
			indices.length > 0
				? indices[indices.length - 1] - indices[0]
				: 0;

		const score = span + t.length * 0.1;

		return { indices, score };
	}

	function buildSegments(text: string, indices: number[]) {
		if (!indices.length) {
			return [{ text, match: false }];
		}

		const segments: MatchSegment[] = [];

		let lastIndex = 0;

		for (const idx of indices) {
			if (idx > lastIndex) {
				segments.push({
					text: text.slice(lastIndex, idx),
					match: false
				});
			}

			segments.push({
				text: text[idx],
				match: true
			});

			lastIndex = idx + 1;
		}

		if (lastIndex < text.length) {
			segments.push({
				text: text.slice(lastIndex),
				match: false
			});
		}

		return segments;
	}

	function getLinkIcon(link: LinkItem) {
		// Only known-good icons render as images here: custom upload or
		// faviconUrl persisted after the card walk proved a candidate works.
		// Speculative origin guesses stay out, those just render broken
		// images for links the cards tile instead.
		return link.customIcon || link.faviconUrl || '';
	}

	const results = $derived.by(() => {
		const q = query.trim();

		if (!q) return [];

		const list: SearchResult[] = [];

		for (const link of links) {
			const nameMatch = fuzzyMatch(link.name, q);

			const descMatch = link.description
				? fuzzyMatch(link.description, q)
				: null;

			if (nameMatch || descMatch) {
				const score = Math.min(
					nameMatch?.score ?? Infinity,
					descMatch?.score ?? Infinity
				);

				list.push({
					link,
					nameSegments: buildSegments(
						link.name,
						nameMatch?.indices ?? []
					),
					descSegments: link.description
						? buildSegments(
								link.description,
								descMatch?.indices ?? []
							)
						: [],
					score,
					folderName: link.folderId ? folderMap.get(link.folderId) : undefined
				});
			}
		}

		return list
			.sort((a, b) => a.score - b.score)
			.slice(0, 20);
	});
</script>

<div class="relative z-40 w-full max-w-xl">
	<div class={`relative transition ${open ? 'scale-[1.02]' : ''}`}>
		<span class="absolute left-3 top-1/2 -translate-y-1/2 text-gray-400">
			<svg
				viewBox="0 0 24 24"
				class="w-4 h-4"
				fill="currentColor"
				aria-hidden="true"
			>
				<path
					d="M10 2a8 8 0 105.293 14.293l4.207 4.207 1.414-1.414-4.207-4.207A8 8 0 0010 2zm0 2a6 6 0 110 12 6 6 0 010-12z"
				/>
			</svg>
		</span>

		<input
			class="w-full input-nerd !pl-9 !pr-12 transition"
			placeholder="search"
			bind:value={query}
			onfocus={openSearch}
			bind:this={inputRef}
		/>

		<span
			class="absolute right-3 top-1/2 -translate-y-1/2 text-xs text-gray-400 border border-gray-700 rounded px-1.5 py-0.5"
		>
			/
		</span>
	</div>

	{#if open && query.trim()}
        <div
            class="absolute mt-2 w-full rounded-xl border border-white/25 bg-surface shadow-xl p-2 max-h-80 overflow-auto"
        >
			{#if query && results.length === 0}
				<p class="text-gray-500 text-sm px-2 py-2">
					no results for "{query.trim()}"
				</p>
			{/if}

			{#each results as result (result.link.id)}
				<button
					class="w-full text-left px-2 py-2 rounded-lg hover:bg-white/10 transition flex items-center gap-3"
					onclick={() => {
						closeSearch();
						dispatch('select', result.link);
					}}
				>
					{#if getLinkIcon(result.link)}
						<img
							src={getLinkIcon(result.link)}
							alt=""
							loading="lazy"
							decoding="async"
							class="w-5 h-5 rounded-sm"
							draggable="false"
						/>
					{:else}
						<LetterTile name={result.link.name} url={result.link.url} size="sm" />
					{/if}

					<div class="min-w-0 flex-1">
						<div class="truncate">
							{#each result.nameSegments as segment}
								<span
									class={segment.match
										? 'text-white font-semibold'
										: ''}
								>
									{segment.text}
								</span>
							{/each}
						</div>

						<div class="text-xs text-gray-400 truncate">
							{#if result.folderName}
								<span class="text-white/70 tracking-wide">{result.folderName}</span>
                                {#if result.link.description}
                                    <span> - </span>
                                {/if}
							{/if}
							{#if result.link.description}
								{#each result.descSegments as segment}
									<span
										class={segment.match
											? 'text-white font-semibold'
											: ''}
									>
										{segment.text}
									</span>
								{/each}
							{/if}
						</div>
					</div>
				</button>
			{/each}
		</div>
	{/if}
</div>

{#if open}
	<div
		class="fixed inset-0 bg-black/40 backdrop-blur-sm z-30"
		role="presentation"
		onclick={closeSearch}
	></div>
{/if}
