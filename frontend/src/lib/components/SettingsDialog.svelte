<script lang="ts">
	import { createEventDispatcher, onMount } from 'svelte';

	const dispatch = createEventDispatcher<{
		close: void;
		register: void;
		changePassword: void;
		logout: void;
	}>();

	function close() { dispatch('close'); }
	function onBackdropClick(e: MouseEvent) { if (e.target === e.currentTarget) close(); }
	function onEscape(e: KeyboardEvent) { if (e.key === 'Escape') close(); }

	onMount(() => {
		document.addEventListener('keydown', onEscape);
		return () => document.removeEventListener('keydown', onEscape);
	});
</script>

<div class="fixed inset-0 z-50 bg-black/55 backdrop-blur-[1px] grid place-items-center px-4" onclick={onBackdropClick}>
	<div class="w-full max-w-md border border-cyan-500/30 bg-gray-950/95 rounded-2xl p-6 animate-[modalIn_.18s_ease-out]">
		<h2 class="text-xl font-bold text-cyan-300 mb-1">Settings</h2>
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
			<p class="text-sm text-gray-500">Background color and layout options will land here.</p>
		</div>
	</div>
</div>

<style>
	@keyframes modalIn {
		from { opacity: 0; transform: translateY(8px) scale(0.98); }
		to { opacity: 1; transform: translateY(0) scale(1); }
	}
</style>
