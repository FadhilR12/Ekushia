<script lang="ts">
	import './layout.css';
	import Navbar from '$lib/components/navbar.svelte';
	import Footer from '$lib/components/footer.svelte';
	import AboutDialog from '$lib/components/about_dialog.svelte';
	import GithubLink from '$lib/components/github_link.svelte';

	let { children } = $props();
	let aboutOpen = $state(false);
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
