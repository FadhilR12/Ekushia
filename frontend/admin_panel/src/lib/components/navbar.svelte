<script lang="ts">
	import { page } from '$app/state';
	import { resolve } from '$app/paths';

	// signedIn hides the pages and the sign-out on /login
	let { signedIn }: { signedIn: boolean } = $props();

	const links = [
		{ href: resolve('/'), label: 'Ringkasan', match: (p: string) => p === '/' },
		{ href: resolve('/laporan'), label: 'Laporan', match: (p: string) => p.startsWith('/laporan') },
		{
			href: resolve('/tanda-bahaya'),
			label: 'Tanda bahaya',
			match: (p: string) => p.startsWith('/tanda-bahaya')
		}
	];

	// visit analytics live in Google Analytics, open only to the accounts given access
	const ANALYTICS_URL = 'https://analytics.google.com/analytics/web/';
</script>

<a class="skip-link" href="#main">Langsung ke isi halaman</a>
<header class="site-header">
	<div class="shell">
		<a class="logo" href={resolve(signedIn ? '/' : '/login')}>Ekushia <small>admin</small></a>
		{#if signedIn}
			<nav class="nav" aria-label="Halaman admin">
				{#each links as l (l.href)}
					<a href={l.href} aria-current={l.match(page.url.pathname) ? 'page' : undefined}>
						{l.label}
					</a>
				{/each}
				<a href={ANALYTICS_URL} target="_blank" rel="noopener noreferrer">Analitik ↗</a>
			</nav>
			<form class="logout" method="post" action={resolve('/logout')}>
				<button type="submit">Keluar</button>
			</form>
		{/if}
	</div>
</header>
