<script lang="ts">
	import { resolve } from '$app/paths';
</script>

<!-- The report form (docs/mock/lapor.html) comes in the next iteration. -->
<svelte:head>
	<title>Ekushia: ceritakan pengalamanmu</title>
	<meta name="robots" content="noindex" />
</svelte:head>

<section class="enter mx-auto max-w-[560px] text-center">
	<h1
		class="font-display text-[clamp(1.8rem,4.6vw,2.6rem)] leading-[1.1] font-semibold tracking-[-0.03em] text-balance"
	>
		Formulir cerita pengalaman segera hadir
	</h1>
	<p class="mx-auto mt-4 max-w-[46ch] text-[0.9rem] text-muted">
		Sebentar lagi kamu bisa menceritakan pengalamanmu dengan sebuah lowongan di sini. Ceritamu tidak
		akan ditampilkan ke publik.
	</p>
	<a
		href={resolve('/')}
		class="mt-8 inline-flex min-h-12 items-center rounded-full bg-accent-strong px-6 text-[0.9rem] font-semibold text-on-accent no-underline transition hover:-translate-y-px hover:bg-accent-hover active:scale-[0.96]"
	>
		Cek lowongan
	</a>
</section>
