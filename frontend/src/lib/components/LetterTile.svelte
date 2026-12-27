<script lang="ts">
	// Muted tile shown when a link has no resolvable favicon. The hue is a
	// simple string hash of the hostname, so a domain always lands on the
	// same quiet color; fixed saturation/lightness keeps it near the dark
	// surface palette and the letter keeps a light ink on both themes.
	let { name, url, size = 'md' }: { name: string; url: string; size?: 'md' | 'sm' } = $props();

	const initial = $derived((name ?? '?').trim().charAt(0).toUpperCase() || '?');

	const hue = $derived.by(() => {
		try {
			const host = new URL(url).hostname;
			let h = 0;
			for (let i = 0; i < host.length; i++) h = (h * 31 + host.charCodeAt(i)) >>> 0;
			return h % 360;
		} catch {
			return 0;
		}
	});

	const tileStyle = $derived(
		`background-color: hsl(${hue} 30% 22%); color: rgba(255, 255, 255, 0.85)`
	);
</script>

<div
	style={tileStyle}
	class={`rounded-sm border border-white/25 grid place-items-center font-semibold select-none ${
		size === 'md' ? 'w-7 h-7 text-[11px]' : 'w-5 h-5 text-[9px]'
	}`}
>
	{initial}
</div>
