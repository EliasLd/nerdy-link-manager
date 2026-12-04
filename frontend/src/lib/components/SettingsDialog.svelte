<script lang="ts">
	import { createEventDispatcher, onMount } from 'svelte';
	import { DEFAULT_BACKGROUND, settings, type LayoutSetting } from '$lib/settings.svelte';

	// description shown under the segmented control for the selected option
	const LAYOUT_OPTIONS: Array<{ value: LayoutSetting; label: string; description: string }> = [
		{ value: 'grouped', label: 'Grouped', description: 'Folder cards first, then un-foldered links.' },
		{ value: 'sections', label: 'Sections', description: 'One section per folder, un-foldered links on top.' },
		{ value: 'unfolded', label: 'Unfolded', description: 'One grid, folder cards inline with their links.' }
	];

	const dispatch = createEventDispatcher<{
		close: void;
		register: void;
		changePassword: void;
		logout: void;
	}>();

	// Classic dark greys, first entry is the app default
	const PRESET_COLORS = [
		'#18181b',
		'#1e1f22',
		'#17191e',
		'#0f1115',
		'#1c1917',
		'#101418',
		'#0b0e14',
		'#202124'
	];

	let hexInput = $state(settings.background);
	let hexError = $state('');

	// Keep the field in sync when the background changes from a preset click
	$effect(() => {
		hexInput = settings.background;
	});

	function applyHexInput() {
		const value = hexInput.trim();
		hexError = '';

		if (!value) return;

		// Stay silent while it can still be a #RRGGBB being typed
		if (/^#[0-9a-f]*$/i.test(value) && value.length < 7) return;

		if (!/^#[0-9a-f]{6}$/i.test(value)) {
			hexError = 'Invalid hex color (use #RRGGBB).';
			return;
		}

		settings.setBackground(value.toLowerCase());
	}

	function isCurrentBackground(color: string) {
		return settings.background.toLowerCase() === color.toLowerCase();
	}

	function close() { dispatch('close'); }
	function onBackdropClick(e: MouseEvent) { if (e.target === e.currentTarget) close(); }
	function onEscape(e: KeyboardEvent) { if (e.key === 'Escape') close(); }

	onMount(() => {
		document.addEventListener('keydown', onEscape);
		return () => document.removeEventListener('keydown', onEscape);
	});
</script>

<div class="fixed inset-0 z-50 bg-black/55 backdrop-blur-[1px] grid place-items-center px-4" onclick={onBackdropClick}>
	<div class="w-full max-w-md border border-white/25 bg-surface rounded-2xl p-6 animate-[modalIn_.18s_ease-out]">
		<h2 class="text-xl font-bold text-white mb-1">Settings</h2>
		<p class="text-sm text-gray-400 mb-5">[config] system://settings</p>

		<p class="text-xs uppercase tracking-widest text-gray-500 mb-2">Account</p>
		<div class="space-y-2">
			<button
				class="btn-ghost w-full text-left"
				onclick={() => { close(); dispatch('register'); }}
			>
				Register new account
			</button>
			<button
				class="btn-ghost w-full text-left"
				onclick={() => { close(); dispatch('changePassword'); }}
			>
				Change password
			</button>
			<button
				class="w-full text-left px-4 py-2 rounded-lg border border-red-500/35 text-red-300 hover:bg-red-500/15 transition"
				onclick={() => { close(); dispatch('logout'); }}
			>
				Logout
			</button>
		</div>

		<div class="mt-5">
			<p class="text-xs uppercase tracking-widest text-gray-500 mb-2">Settings</p>

			<p class="text-sm text-gray-400 mb-2">Background color</p>
			<div class="flex items-center gap-2 mb-3">
				<button
					type="button"
					title="Default background"
					class={`w-7 h-7 rounded-md border transition ${isCurrentBackground(DEFAULT_BACKGROUND) ? 'border-white/70' : 'border-white/30 hover:border-white/60'}`}
					style={`background-color: ${DEFAULT_BACKGROUND}`}
					onclick={() => settings.setBackground(DEFAULT_BACKGROUND)}
					aria-label="Reset to default background color"
				></button>

				{#each PRESET_COLORS as color (color)}
					<button
						type="button"
						class={`w-7 h-7 rounded-md border transition ${isCurrentBackground(color) ? 'border-white/70' : 'border-white/30 hover:border-white/60'}`}
						style={`background-color: ${color}`}
						onclick={() => settings.setBackground(color)}
						aria-label={`Use ${color} as background`}
					></button>
				{/each}
			</div>

			<input
				class="w-full input-nerd"
				placeholder="#RRGGBB"
				bind:value={hexInput}
				oninput={applyHexInput}
			/>
			{#if hexError}
				<p class="text-red-400 text-xs mt-1.5">{hexError}</p>
			{/if}

			<p class="text-sm text-gray-400 mt-4 mb-2">Layout</p>
			<div class="grid grid-cols-3 gap-1 rounded-lg border border-white/20 bg-input p-1">
				{#each LAYOUT_OPTIONS as option (option.value)}
					<button
						type="button"
						class={`px-2 py-1.5 rounded-md text-sm font-semibold transition ${settings.layout === option.value ? 'bg-white/15 text-white' : 'text-gray-400 hover:text-gray-200'}`}
						onclick={() => settings.setLayout(option.value)}
						aria-pressed={settings.layout === option.value}
					>
						{option.label}
					</button>
				{/each}
			</div>
			<p class="text-xs text-gray-500 mt-1.5">
				{LAYOUT_OPTIONS.find((o) => o.value === settings.layout)?.description}
			</p>
		</div>
	</div>
</div>

<style>
	@keyframes modalIn {
		from { opacity: 0; transform: translateY(8px) scale(0.98); }
		to { opacity: 1; transform: translateY(0) scale(1); }
	}
</style>
