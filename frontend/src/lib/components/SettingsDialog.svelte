<script lang="ts">
	import { createEventDispatcher } from 'svelte';
	import ConfirmDialog from './ConfirmDialog.svelte';
	import Modal from './Modal.svelte';
	import {
		DEFAULT_BACKGROUND,
		DEFAULT_WALLPAPER_BLUR,
		DEFAULT_WALLPAPER_DIM,
		settings,
		type LayoutSetting
	} from '$lib/settings.svelte';
	import { wallpaper } from '$lib/wallpaper.svelte';
	import { toasts } from '$lib/toasts.svelte';
	import { api } from '$lib/api';
	import {
		ACTION_LABELS,
		ACTIONS,
		DEFAULT_BINDINGS,
		comboFromEvent,
		formatCombo,
		hotkeys,
		isEditableTarget,
		isModifierOnly,
		type HotkeyAction
	} from '$lib/hotkeys.svelte';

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
		imported: void;
	}>();

	type TabId = 'account' | 'appearance' | 'shortcuts' | 'data';

	// Tab order defines the panel: Account opens first by default, callers
	// can seed another tab (e.g. the empty-state import shortcut)
	let { initialTab = 'account' }: { initialTab?: TabId } = $props();

	const TABS: Array<{ id: TabId; label: string }> = [
		{ id: 'account', label: 'Account' },
		{ id: 'appearance', label: 'Appearance' },
		{ id: 'shortcuts', label: 'Shortcuts' },
		{ id: 'data', label: 'Data' }
	];

	// svelte-ignore state_referenced_locally
	let activeTab = $state<TabId>(initialTab);

	// Classic dark greys (first entry is the app default) and a light row
	// of pale greys; the hex input stays free-form in both rows
	const DARK_PRESET_COLORS = [
		'#18181b',
		'#1e1f22',
		'#17191e',
		'#0f1115',
		'#1c1917',
		'#101418',
		'#0b0e14',
		'#202124'
	];

	const LIGHT_PRESET_COLORS = ['#f7f6f3', '#ececeb', '#e3e3e6', '#f4f1ec', '#fafafa'];

	let hexInput = $state(settings.background);
	let hexError = $state('');

	let fileInput = $state<HTMLInputElement | null>(null);
	let bookmarkInput = $state<HTMLInputElement | null>(null);
	let wallpaperUploading = $state(false);
	let wallpaperError = $state('');
	let showRemoveConfirm = $state(false);
	let importing = $state(false);
	let exporting = $state(false);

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

	async function onWallpaperPicked(event: Event) {
		const input = event.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		// Reset so picking the same file again still fires a change event
		input.value = '';
		if (!file) return;

		wallpaperUploading = true;
		wallpaperError = '';

		try {
			await wallpaper.setFromFile(file);
			toasts.ok('wallpaper saved');

			// Give a first-time wallpaper an ambient starting look
			if (settings.wallpaperBlur === DEFAULT_WALLPAPER_BLUR && settings.wallpaperDim === DEFAULT_WALLPAPER_DIM) {
				settings.setWallpaperBlur(10);
				settings.setWallpaperDim(30);
			}
		} catch (err) {
			wallpaperError = err instanceof Error ? err.message : 'Upload failed.';
		} finally {
			wallpaperUploading = false;
		}
	}

	async function onBookmarksPicked(event: Event) {
		const input = event.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		// Reset so picking the same file again still fires a change event
		input.value = '';
		if (!file) return;

		importing = true;
		try {
			const counts = await api.importBookmarks(file);

			const skipped = counts.linksSkipped > 0 ? ` (${counts.linksSkipped} skipped)` : '';
			toasts.ok(`imported ${counts.linksImported} links${skipped}`);
			dispatch('imported');
		} catch (err) {
			toasts.error(err instanceof Error ? err.message : 'Import failed.');
		} finally {
			importing = false;
		}
	}

	async function exportBookmarks(kind: 'html' | 'json') {
		exporting = true;
		try {
			if (kind === 'html') {
				await api.exportBookmarksHTML();
				toasts.ok('bookmarks.html exported');
			} else {
				await api.exportBookmarksJSON();
				toasts.ok('archive.json exported');
			}
		} catch (err) {
			toasts.error(err instanceof Error ? err.message : 'Export failed.');
		} finally {
			exporting = false;
		}
	}

	async function onWallpaperRemove() {
		showRemoveConfirm = false;
		wallpaperError = '';

		try {
			await wallpaper.remove();
			toasts.ok('wallpaper removed');
		} catch (err) {
			wallpaperError = err instanceof Error ? err.message : 'Could not remove the wallpaper.';
		}
	}

	function onBlurSlide(event: Event) {
		settings.setWallpaperBlur(Number((event.currentTarget as HTMLInputElement).value));
	}

	function onDimSlide(event: Event) {
		settings.setWallpaperDim(Number((event.currentTarget as HTMLInputElement).value));
	}

	// ---- shortcuts ----
	// While a row is armed every non-editable keypress is captured as the
	// new combo; a combo already owned by another action is refused, Escape
	// or Tab backs out. Capture-phase listener so it eats the Escape that
	// would otherwise close this dialog.
	let capturing = $state<HotkeyAction | null>(null);

	$effect(() => {
		if (!capturing) return;

		const onCapture = (e: KeyboardEvent) => {
			if (!capturing || isEditableTarget(e.target)) return;

			e.preventDefault();
			e.stopPropagation();

			if (isModifierOnly(e)) return;
			if (e.key === 'Escape' || e.key === 'Tab') {
				capturing = null;
				return;
			}

			const action = capturing;
			const combo = comboFromEvent(e);
			const owner = hotkeys.ownerOf(combo);
			if (owner && owner !== action) {
				toasts.error(`"${formatCombo(combo)}" is already used by "${ACTION_LABELS[owner]}"`);
				return;
			}

			capturing = null;
			applyBinding(action, combo);
		};

		document.addEventListener('keydown', onCapture, true);
		return () => document.removeEventListener('keydown', onCapture, true);
	});

	async function applyBinding(action: HotkeyAction, combo: string) {
		const previous = hotkeys.combo(action);
		hotkeys.setBinding(action, combo);

		try {
			await api.saveSetting('shortcuts', { ...hotkeys.bindings });
			toasts.ok('shortcut saved');
		} catch {
			hotkeys.setBinding(action, previous);
			toasts.error('failed to save shortcuts');
		}
	}

	function resetBinding(action: HotkeyAction) {
		if (capturing === action) capturing = null;
		applyBinding(action, DEFAULT_BINDINGS[action]);
	}

	function toggleCapture(action: HotkeyAction) {
		capturing = capturing === action ? null : action;
	}

	function close() { dispatch('close'); }
</script>

<Modal size="xl" padding={6} name="settings" on:close={close}>
	<h2 class="text-xl font-bold text-white mb-1">Settings</h2>
	<p class="text-sm text-gray-400 mb-4">[config] system://settings</p>

	<div class="grid grid-cols-4 gap-1 rounded-lg border border-white/20 bg-input p-1 mb-5">
		{#each TABS as tab (tab.id)}
			<button
				type="button"
				class={`px-2 py-1.5 rounded-md text-sm font-semibold transition ${activeTab === tab.id ? 'bg-white/15 text-white' : 'text-gray-400 hover:text-gray-200'}`}
				onclick={() => (activeTab = tab.id)}
				aria-pressed={activeTab === tab.id}
			>
				{tab.label}
			</button>
		{/each}
	</div>

	<div class="max-h-[65vh] overflow-y-auto pr-1">
		{#if activeTab === 'account'}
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
		{:else if activeTab === 'appearance'}
			<p class="text-sm text-gray-400 mb-2">Background color</p>
			<div class="flex items-center gap-2 mb-2">
				<button
					type="button"
					title="Default background"
					class={`w-7 h-7 rounded-md border transition ${isCurrentBackground(DEFAULT_BACKGROUND) ? 'border-[var(--nlm-accent)]' : 'border-white/30 hover:border-white/60'}`}
					style={`background-color: ${DEFAULT_BACKGROUND}`}
					onclick={() => settings.setBackground(DEFAULT_BACKGROUND)}
					aria-label="Reset to default background color"
				></button>

				{#each DARK_PRESET_COLORS as color (color)}
					<button
						type="button"
						class={`w-7 h-7 rounded-md border transition ${isCurrentBackground(color) ? 'border-[var(--nlm-accent)]' : 'border-white/30 hover:border-white/60'}`}
						style={`background-color: ${color}`}
						onclick={() => settings.setBackground(color)}
						aria-label={`Use ${color} as background`}
					></button>
				{/each}
			</div>
			<div class="flex items-center gap-2 mb-3">
				{#each LIGHT_PRESET_COLORS as color (color)}
					<button
						type="button"
						class={`w-7 h-7 rounded-md border transition ${isCurrentBackground(color) ? 'border-[var(--nlm-accent)]' : 'border-white/30 hover:border-white/60'}`}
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

			<p class="text-sm text-gray-400 mt-4 mb-2">Wallpaper</p>
			{#if wallpaper.objectUrl}
				<img
					src={wallpaper.objectUrl}
					alt="Current wallpaper preview"
					class="mb-2 h-16 w-full rounded-lg border border-white/20 object-cover"
				/>
			{/if}
			<div class="flex gap-2">
				<button
					type="button"
					class="btn-ghost flex-1 disabled:opacity-50"
					onclick={() => fileInput?.click()}
					disabled={wallpaperUploading}
				>
					{wallpaperUploading ? 'Uploading…' : 'Upload wallpaper'}
				</button>
				{#if wallpaper.objectUrl}
					<button
						type="button"
						class="px-4 py-2 rounded-lg border border-red-500/35 text-red-300 hover:bg-red-500/15 transition whitespace-nowrap"
						onclick={() => (showRemoveConfirm = true)}
					>
						Remove
					</button>
				{/if}
			</div>
			<input
				bind:this={fileInput}
				type="file"
				accept="image/png,image/jpeg,image/webp"
				class="hidden"
				onchange={onWallpaperPicked}
			/>
			{#if wallpaperError}
				<p class="text-red-400 text-xs mt-1.5">{wallpaperError}</p>
			{/if}

			<p class="text-sm text-gray-400 mt-4 mb-2">
				Blur <span class="text-gray-500">{settings.wallpaperBlur}px</span>
			</p>
			<input
				type="range"
				min="0"
				max="40"
				step="1"
				value={settings.wallpaperBlur}
				oninput={onBlurSlide}
				disabled={!wallpaper.objectUrl}
				class="w-full accent-[var(--nlm-accent)] disabled:opacity-50"
			/>

			<p class="text-sm text-gray-400 mt-4 mb-2">
				Dim <span class="text-gray-500">{settings.wallpaperDim}%</span>
			</p>
			<input
				type="range"
				min="0"
				max="80"
				step="5"
				value={settings.wallpaperDim}
				oninput={onDimSlide}
				disabled={!wallpaper.objectUrl}
				class="w-full accent-[var(--nlm-accent)] disabled:opacity-50"
			/>

			<label
				class={`flex items-center gap-2 mt-4 text-sm text-gray-300 ${wallpaper.objectUrl ? 'cursor-pointer select-none' : 'cursor-not-allowed opacity-50'}`}
			>
				<input
					type="checkbox"
					checked={settings.accentFromWallpaper}
					onchange={(e) => settings.setAccentFromWallpaper((e.currentTarget as HTMLInputElement).checked)}
					disabled={!wallpaper.objectUrl}
					class="accent-[var(--nlm-accent)]"
				/>
				accent from wallpaper
			</label>

		{:else if activeTab === 'shortcuts'}
			<p class="text-xs text-gray-500 mb-2">Click a binding, then press the new key combo. Escape backs out. Saved on your account.</p>
			<div class="space-y-1">
				{#each ACTIONS as action (action)}
					<div class="flex items-center justify-between gap-2 px-3 py-2 rounded-lg border border-white/15 bg-input">
						<span class="text-sm text-gray-300">{ACTION_LABELS[action]}</span>
						<div class="flex items-center gap-1.5">
							<button
								type="button"
								class={`font-mono text-xs px-2.5 py-1 rounded-md transition ${capturing === action ? 'bg-white/15 text-white border border-white/60' : 'text-gray-300 border border-white/25 hover:border-white/50'}`}
								onclick={() => toggleCapture(action)}
								title="Record a new combo"
							>
								{capturing === action ? 'press a key…' : formatCombo(hotkeys.combo(action))}
							</button>
							{#if !hotkeys.isDefault(action)}
								<button
									type="button"
									class="text-gray-500 hover:text-gray-200 text-sm px-1"
									onclick={() => resetBinding(action)}
									title="Reset to default"
									aria-label={`Reset ${ACTION_LABELS[action]} to its default combo`}
								>
									↺
								</button>
							{/if}
						</div>
					</div>
				{/each}
			</div>
		{:else}
			<div class="space-y-2">
				<button
					class="btn-ghost w-full text-left disabled:opacity-50"
					onclick={() => bookmarkInput?.click()}
					disabled={importing}
				>
					{importing ? 'Importing…' : 'Import bookmarks file'}
				</button>
				<button
					class="btn-ghost w-full text-left disabled:opacity-50"
					onclick={() => exportBookmarks('html')}
					disabled={exporting}
				>
					Export bookmarks.html
				</button>
				<button
					class="btn-ghost w-full text-left disabled:opacity-50"
					onclick={() => exportBookmarks('json')}
					disabled={exporting}
				>
					Export archive.json
				</button>
			</div>
			<input
				bind:this={bookmarkInput}
				type="file"
				accept=".html,.htm"
				class="hidden"
				onchange={onBookmarksPicked}
			/>
		{/if}
	</div>
</Modal>

{#if showRemoveConfirm}
	<ConfirmDialog
		title="Remove wallpaper"
		message="The image is deleted from the server and on this browser. Other devices keep it until their next visit."
		on:close={() => (showRemoveConfirm = false)}
		on:confirm={onWallpaperRemove}
	/>
{/if}
