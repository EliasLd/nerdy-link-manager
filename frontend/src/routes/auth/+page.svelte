<script lang="ts">
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { saveToken, isAuthenticated } from '$lib/auth';
	import { wallpaper } from '$lib/wallpaper.svelte';
	import { onMount } from 'svelte';

	let email = $state('');
	let password = $state('');
	let error = $state('');
	let loading = $state(false);

	onMount(async () => {
		if (isAuthenticated()) await goto('/dashboard');
	});

	async function submit() {
		error = '';
		loading = true;
		try {
			const res = await api.login(email, password);
			saveToken(res.token);
			// Not awaited: the dashboard renders right away while the
			// background revalidation streams the wallpaper in
			wallpaper.load();
			await goto('/dashboard');
		} catch (e) {
			error = e instanceof Error ? e.message : 'Login error';
		} finally {
			loading = false;
		}
	}
</script>

<main class="min-h-screen grid place-items-center px-4">
	<div class="w-full max-w-md border border-white/25 bg-black/30 rounded-2xl p-6">
		<h1 class="text-2xl font-bold text-white mb-1">Nerdy Link Manager</h1>
		<p class="text-sm text-gray-400 mb-5">[login] connect-to-service</p>

		<div class="space-y-3">
			<input class="w-full input-nerd" placeholder="email" bind:value={email} />
			<input class="w-full input-nerd" placeholder="password" type="password" bind:value={password} />
		</div>

		{#if error}<p class="text-red-400 text-sm mt-3">{error}</p>{/if}

		<button class="btn-primary w-full mt-4" onclick={submit} disabled={loading}>
			{loading ? '...' : 'login'}
		</button>
	</div>
</main>
