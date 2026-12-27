<script lang="ts">
	import { createEventDispatcher, onMount, tick } from 'svelte';
	import type { LinkItem } from '$lib/types';
	import { getFaviconCandidates } from '$lib/favicon';
	import { api } from '$lib/api';
	import { timeAgo } from '$lib/time';
	import { isLinkDead } from '$lib/link-status';
	import { DRAG_LINK_PREFIX, dragState } from '$lib/dnd.svelte';
	import LetterTile from '$lib/components/LetterTile.svelte';

	let { link, selected = false }: { link: LinkItem; selected?: boolean } = $props();

    const dispatch = createEventDispatcher<{
        open: LinkItem;
        details: LinkItem;
        edit: LinkItem;
        delete: LinkItem;
        addToFolder: LinkItem;
        removeFromFolder: LinkItem;
        select: { link: LinkItem; shift: boolean };
        iconError: string;
        iconUpdated: void;
    }>();

	const MAX_ICON_SIZE = 64;
	const MAX_ICON_BYTES = 200 * 1024;

	let menuOpen = $state(false);
	let rootRef: HTMLDivElement | null = null;
	let menuRef = $state<HTMLDivElement | null>(null);
	let fileInput: HTMLInputElement | null = null;

	let menuStyle = $state('right: 0.375rem; top: 1.75rem;');

	// Icon sources of the link, in the order the error-walk tries them:
	// the custom upload always wins, then the persisted favicon, then the
	// speculative candidates
	const candidates = $derived.by(() => {
		const { url, faviconUrl, customIcon } = link;
		const baseCandidates = getFaviconCandidates(url);
		return customIcon
			? [customIcon]
			: [
					...(faviconUrl ? [faviconUrl] : []),
					...baseCandidates.filter((c) => c !== faviconUrl)
				];
	});

	let faviconIndex = $state(0);
	const faviconSrc = $derived(candidates[faviconIndex] ?? '');

	// The grids key cards by id, so one instance survives link data
	// updates: restart the walk from the top when the sources change
	let candidatesKey = '';
	$effect(() => {
		const key = candidates.join('|');
		if (key !== candidatesKey) {
			candidatesKey = key;
			faviconIndex = 0;
		}
	});

	function onFaviconError() {
		if (link.customIcon) return;
		faviconIndex += 1;
	}

    async function onFaviconLoad() {
        if (link.customIcon || !faviconSrc) return;

        if (faviconSrc !== link.faviconUrl) {
            try {
                await api.updateLink(link, { faviconUrl: faviconSrc });
            } catch {}
        }
    }
	async function openMenu() {
		menuOpen = true;
		await tick();
		positionMenu();
	}

	function closeMenu() {
		menuOpen = false;
	}

	function toggleMenu() {
		if (menuOpen) closeMenu();
		else openMenu();
	}

	function positionMenu() {
		if (!rootRef || !menuRef) return;

		const root = rootRef.getBoundingClientRect();
		const menu = menuRef.getBoundingClientRect();
		const pad = 8;

		let left = root.width - menu.width - 6;
		if (root.left + left < pad) left = 6;
		if (root.left + left + menu.width > window.innerWidth - pad) {
			left = Math.max(pad - root.left, window.innerWidth - pad - root.left - menu.width);
		}

		let top = 28;
		if (root.top + top + menu.height > window.innerHeight - pad) {
			top = Math.max(6, root.height - menu.height - 6);
		}

		menuStyle = `left:${left}px; top:${top}px;`;
	}

	function handleClickOutside(e: MouseEvent) {
		if (!rootRef) return;
		if (!rootRef.contains(e.target as Node)) closeMenu();
	}

	function handleEscape(e: KeyboardEvent) {
		if (e.key === 'Escape') closeMenu();
	}

	function handleResizeOrScroll() {
		if (menuOpen) positionMenu();
	}

	function fileToDataUrl(file: File): Promise<string> {
		return new Promise((resolve, reject) => {
			const reader = new FileReader();
			reader.onload = () => resolve(String(reader.result));
			reader.onerror = () => reject(reader.error);
			reader.readAsDataURL(file);
		});
	}

	async function resizeImage(file: File): Promise<string> {
		const dataUrl = await fileToDataUrl(file);
		const img = new Image();

		await new Promise<void>((resolve, reject) => {
			img.onload = () => resolve();
			img.onerror = () => reject(new Error('Invalid image'));
			img.src = dataUrl;
		});

		const scale = Math.min(1, MAX_ICON_SIZE / Math.max(img.width, img.height));
		const w = Math.round(img.width * scale);
		const h = Math.round(img.height * scale);

		const canvas = document.createElement('canvas');
		canvas.width = w;
		canvas.height = h;

		const ctx = canvas.getContext('2d');
		if (!ctx) throw new Error('Canvas error');
		ctx.drawImage(img, 0, 0, w, h);

		return canvas.toDataURL('image/png');
	}

	// Modifier clicks drive the selection; only plain clicks open
	function onOpenClick(e: MouseEvent) {
		if (e.shiftKey || e.ctrlKey || e.metaKey) {
			dispatch('select', { link, shift: e.shiftKey });
			return;
		}
		dispatch('open', link);
	}

	function onDragStart(e: DragEvent) {
		// While a selection is active drag and drop is off altogether
		if (dragState.disabled) {
			e.preventDefault();
			return;
		}
		if (!e.dataTransfer) return;
		e.dataTransfer.setData('text/plain', `${DRAG_LINK_PREFIX}${link.id}`);
		e.dataTransfer.effectAllowed = 'move';
		dragState.start('link', link.id);
	}

    async function onIconFile(e: Event) {
        const input = e.currentTarget as HTMLInputElement;
        const file = input.files?.[0];
        input.value = '';
        if (!file) return;

        if (!file.type.startsWith('image/')) {
            dispatch('iconError', 'Selected file is not an image.');
            return;
        }
        if (file.size > MAX_ICON_BYTES) {
            dispatch('iconError', 'Image is too large. Max 200KB.');
            return;
        }

        try {
            const dataUrl = await resizeImage(file);
            await api.updateLink(link, { customIcon: dataUrl });
        } catch {
            dispatch('iconError', 'Failed to process image.');
        }
        dispatch('iconUpdated');
    }

	async function removeIcon() {
        try {
            await api.updateLink(link, { customIcon: null });
        } catch {
            dispatch('iconError', 'Failed to remove custom icon.');
        }
        dispatch('iconUpdated');
    }

	function triggerIconPicker() {
		fileInput?.click();
	}

	onMount(() => {
		document.addEventListener('click', handleClickOutside);
		document.addEventListener('keydown', handleEscape);
		window.addEventListener('resize', handleResizeOrScroll);
		window.addEventListener('scroll', handleResizeOrScroll, true);

		return () => {
			document.removeEventListener('click', handleClickOutside);
			document.removeEventListener('keydown', handleEscape);
			window.removeEventListener('resize', handleResizeOrScroll);
			window.removeEventListener('scroll', handleResizeOrScroll, true);
		};
	});
</script>

<input type="file" accept="image/*" class="hidden" bind:this={fileInput} onchange={onIconFile} />

<div
	role="group"
	class={`cursor-pointer relative rounded-2xl border bg-black/30 p-1.5 transition-all duration-300 ease-out overflow-visible
    shadow-[0_0_0_1px_rgba(255,255,255,0.12),0_0_18px_rgba(255,255,255,0.06)]
    hover:shadow-[0_0_0_1px_rgba(255,255,255,0.35),0_0_26px_rgba(255,255,255,0.16)]
    ${selected ? 'border-[var(--nlm-accent)] bg-white/15' : 'border-white/20 hover:border-white/60'}`}
    bind:this={rootRef}
	draggable="true"
	ondragstart={onDragStart}
	ondragend={() => dragState.clear()}
>
    <button
		class="absolute top-1.5 right-1.5 text-gray-400 hover:text-white transition text-lg leading-none cursor-pointer"
		onclick={toggleMenu}
		aria-label="Open actions menu"
	>
		⋯
	</button>

	{#if (link.clicks ?? 0) > 0}
		<span
			class="absolute top-1.5 left-1.5 z-10 font-mono text-[10px] leading-4 text-[#a3a6ad] bg-black/60 rounded px-1"
			title={link.lastClickAt ? `last opened ${timeAgo(link.lastClickAt)}` : undefined}
		>
			{link.clicks}×
		</span>
	{/if}

	{#if menuOpen}
		<div
			bind:this={menuRef}
			class="absolute z-[60] w-44 rounded-lg border border-white/25 bg-surface p-1 shadow-xl cursor-pointer"
			style={menuStyle}
		>
			<button class="w-full text-left px-2 py-1.5 hover:bg-white/10 rounded" onclick={() => { closeMenu(); dispatch('details', link); }}>Open details</button>
			<button class="w-full text-left px-2 py-1.5 hover:bg-white/10 rounded" onclick={() => { closeMenu(); dispatch('edit', link); }}>Edit</button>
			<button class="w-full text-left px-2 py-1.5 hover:bg-white/10 rounded" onclick={() => { closeMenu(); dispatch('addToFolder', link); }}>Add to folder</button>

			<button class="w-full text-left px-2 py-1.5 hover:bg-white/10 rounded" onclick={() => { closeMenu(); triggerIconPicker(); }}>
				Set custom icon
			</button>

			{#if link.customIcon}
				<button class="w-full text-left px-2 py-1.5 hover:bg-red-500/15 text-red-300 rounded" onclick={() => { closeMenu(); removeIcon(); }}>
					Remove custom icon
				</button>
			{/if}

			{#if link.folderId}
				<button class="w-full text-left px-2 py-1.5 hover:bg-red-500/15 text-red-300 rounded" onclick={() => { closeMenu(); dispatch('removeFromFolder', link); }}>
					Remove from folder
				</button>
			{/if}

			<button class="w-full text-left px-2 py-1.5 hover:bg-red-500/15 text-red-300 rounded" onclick={() => { closeMenu(); dispatch('delete', link); }}>
				Delete
			</button>
		</div>
	{/if}

	<button class="w-full aspect-square grid place-items-center cursor-pointer" onclick={onOpenClick}>
		{#if faviconSrc}
			<img
				src={faviconSrc}
				alt=""
				loading="lazy"
				decoding="async"
				class="w-10 h-10 rounded-sm"
				onerror={onFaviconError}
				onload={onFaviconLoad}
				draggable="false"
			/>
		{:else}
			<LetterTile name={link.name} url={link.url} />
		{/if}
	</button>

	<p class="absolute bottom-1 left-1 right-1 flex items-center justify-center gap-1 text-center text-[11px] text-[#f2f2f4] px-1 bg-black/60 rounded">
		{#if isLinkDead(link.lastStatus)}
			<span
				class="w-1.5 h-1.5 shrink-0 rounded-full bg-rose-400/90"
				title={`dead · ${link.lastStatus} · checked ${link.lastCheckedAt ? timeAgo(link.lastCheckedAt) : ''}`}
			></span>
		{/if}
		<span class="truncate min-w-0">{link.name}</span>
	</p>
</div>
