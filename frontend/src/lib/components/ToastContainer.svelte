<script lang="ts">
	import { toasts } from '$lib/toasts.svelte';

	const KIND_LABEL = {
		ok: '[ok]',
		error: '[error]'
	} as const;
</script>

<!-- Always present so the live region announces reliably; entries stack
     newest-last and sit above the dialog overlay (z-50) -->
<div class="fixed bottom-4 right-4 z-[60] flex flex-col items-end gap-2 pointer-events-none" role="status" aria-live="polite">
	{#each toasts.list as toast (toast.id)}
		<button
			type="button"
			class="pointer-events-auto text-left px-4 py-2.5 rounded-lg border {toast.kind === 'error' ? 'border-red-500/40 bg-red-500/10' : 'border-white/25 bg-surface'} hover:bg-white/10 transition"
			title="Dismiss"
			onclick={() => toasts.dismiss(toast.id)}
		>
			<span class={`text-sm ${toast.kind === 'error' ? 'text-red-400' : 'text-gray-100'}`}>
				{KIND_LABEL[toast.kind]}
			</span>
			<span class={`text-sm ${toast.kind === 'error' ? 'text-red-300' : 'text-gray-300'}`}>
				{toast.message}
			</span>
		</button>
	{/each}
</div>
