<script lang="ts">
	import { createEventDispatcher, onMount } from 'svelte';
	import type { Snippet } from 'svelte';

	let {
		children,
		size = 'md',
		padding = 6,
		danger = false,
		name = ''
	}: {
		children: Snippet;
		size?: 'sm' | 'md' | 'lg' | 'xl';
		padding?: 5 | 6;
		danger?: boolean;
		// Owning hotkey action id: the gate in $lib/hotkeys.svelte keeps
		// that action's toggle key alive while this dialog is open
		name?: string;
	} = $props();

	const dispatch = createEventDispatcher<{ close: void }>();

	// Whole class names in plain strings so Tailwind sees them; building
	// them dynamically would be invisible to the class scanner
	const SIZE_CLASSES: Record<'sm' | 'md' | 'lg' | 'xl', string> = {
		sm: 'max-w-sm',
		md: 'max-w-md',
		lg: 'max-w-lg',
		xl: 'max-w-2xl'
	};
	const PADDING_CLASSES: Record<5 | 6, string> = { 5: 'p-5', 6: 'p-6' };

	function close() {
		dispatch('close');
	}

	function onBackdropClick(e: MouseEvent) {
		if (e.target === e.currentTarget) close();
	}

	function onEscape(e: KeyboardEvent) {
		if (e.key === 'Escape') close();
	}

	onMount(() => {
		document.addEventListener('keydown', onEscape);
		return () => document.removeEventListener('keydown', onEscape);
	});
</script>

<div class="fixed inset-0 z-50 bg-black/55 backdrop-blur-[1px] flex overflow-y-auto overscroll-contain px-4 py-3" role="presentation" data-open-dialog={name} onclick={onBackdropClick}>
	<div class={`m-auto w-full ${SIZE_CLASSES[size]} border ${danger ? 'border-red-500/30' : 'border-white/25'} bg-surface rounded-2xl ${PADDING_CLASSES[padding]}`}>
		{@render children()}
	</div>
</div>
