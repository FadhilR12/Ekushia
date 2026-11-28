<script lang="ts">
	import './layout.css';
	import Navbar from '$lib/components/navbar.svelte';

	let { data, children } = $props();
</script>

<Navbar signedIn={data.signedIn} />

<main id="main">
	<div class="shell">
		{@render children()}
	</div>
</main>

<footer class="site-footer">
	<div class="shell">
		Hanya untuk tim Ekushia. Isi laporan dan kontak tidak dibagikan ke luar tim.
	</div>
</footer>
