<script lang="ts">
	import './layout.css';
	import { onMount } from 'svelte';
	import { env } from '$env/dynamic/public';
	import { startAnalytics } from '$lib/analytics';
	import Navbar from '$lib/components/navbar.svelte';
	import Footer from '$lib/components/footer.svelte';
	import AboutDialog from '$lib/components/about_dialog.svelte';
	import GithubLink from '$lib/components/github_link.svelte';

	let { children } = $props();
	let aboutOpen = $state(false);

	onMount(() => startAnalytics(env.PUBLIC_GA_ID));
</script>

<Navbar onAbout={() => (aboutOpen = true)} />

<main class="flex flex-1 items-center justify-center pt-12 pb-18">
	<div class="mx-auto w-full max-w-[1080px] px-4">
		{@render children()}
	</div>
</main>

<Footer onAbout={() => (aboutOpen = true)} />

<AboutDialog bind:open={aboutOpen} />

<GithubLink />
