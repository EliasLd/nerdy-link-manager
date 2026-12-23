<script lang="ts">
	import '../app.css';
	import favicon from '$lib/assets/favicon.svg';
	import { onMount } from 'svelte';
	import { settings, isLightBackground } from '$lib/settings.svelte';
	import { wallpaper } from '$lib/wallpaper.svelte';
	import { toasts } from '$lib/toasts.svelte';
	import ToastContainer from '$lib/components/ToastContainer.svelte';

	let { children } = $props();

	// Hydrate browser-side preferences once at app root, then apply them
	onMount(() => {
		settings.load();
		wallpaper.load();
	});
	// Reflect the chosen background and wallpaper on the page and its derived surfaces
	$effect(() => {
		document.documentElement.style.setProperty('--nlm-bg', settings.background);
		document.documentElement.style.setProperty(
			'--nlm-wallpaper-image',
			wallpaper.objectUrl ? `url("${wallpaper.objectUrl}")` : 'none'
		);
		document.documentElement.style.setProperty('--nlm-wallpaper-blur', `${settings.wallpaperBlur}px`);
		document.documentElement.style.setProperty('--nlm-wallpaper-dim', `${settings.wallpaperDim}`);
		// The theme mode follows the picked background; the wallpaper veil
		// flips with it so the dim dial keeps helping contrast (black veil
		// under light text, white veil under dark text)
		const light = isLightBackground(settings.background);
		document.documentElement.dataset.theme = light ? 'light' : 'dark';
		document.documentElement.style.setProperty('--nlm-wallpaper-veil', light ? '#ffffff' : '#000000');
		// Accent: the wallpaper's dominant hue when enabled and sampleable,
		// the theme's white-axis look otherwise (guards keep it readable)
		const sample = wallpaper.accent;
		const accent =
			settings.accentFromWallpaper && sample
				? light
					? `hsl(${Math.round(sample.h)} 50% 42%)`
					: `hsl(${Math.round(sample.h)} 58% 64%)`
				: light
					? '#101114'
					: '#ffffff';
		document.documentElement.style.setProperty('--nlm-accent', accent);
	});
</script>

<svelte:head>
	<title>Link Manager</title>
	<link rel="icon" href={favicon} />
</svelte:head>
<div class="nlm-wallpaper" aria-hidden="true"></div>
<div class="nlm-wallpaper-dim" aria-hidden="true"></div>
{@render children()}
<ToastContainer />