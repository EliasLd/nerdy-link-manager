<script lang="ts">
	import '../app.css';
	import favicon from '$lib/assets/favicon.svg';
	import { onMount } from 'svelte';
	import { settings } from '$lib/settings.svelte';

	let { children } = $props();

	// Hydrate browser-side preferences once at app root, then apply them
	onMount(() => settings.load());
	// Reflect the chosen background on the page and its derived surfaces
	$effect(() => {
		document.documentElement.style.setProperty('--nlm-bg', settings.background);
	});
</script>

<svelte:head>
	<title>Link Manager</title>
	<link rel="icon" href={favicon} />
</svelte:head>
{@render children()}
