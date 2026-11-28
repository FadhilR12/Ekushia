<script lang="ts">
	import { resolve } from '$app/paths';
	import { page } from '$app/state';

	let { onAbout }: { onAbout: () => void } = $props();

	const onLapor = $derived(page.url.pathname === '/lapor');

	const navItem =
		'group inline-flex min-h-11 cursor-pointer items-center rounded-full border border-transparent px-3.5 text-[0.82rem] text-muted transition hover:border-line hover:text-ink active:scale-[0.97]';
</script>

<header class="sticky top-0 z-10 border-b border-line bg-bg/80 backdrop-blur-md">
	<!-- aligned with the container's left line, not the screen edge -->
	<a
		href={onLapor ? '#form-start' : '#input'}
		class="absolute top-[-60px] left-[max(16px,calc((100vw-1080px)/2+16px))] z-20 rounded-full bg-accent-strong px-4 py-2.5 text-[0.8rem] text-on-accent no-underline focus:top-2"
	>
		{onLapor ? 'Langsung ke formulir' : 'Langsung ke kotak cek'}
	</a>
	<div class="mx-auto flex h-15 w-full max-w-[1080px] items-center justify-between px-4">
		<a
			href={resolve('/')}
			class="inline-flex min-h-11 items-center font-display text-[1.1rem] font-semibold tracking-[-0.01em] no-underline"
		>
			Ekushia
		</a>
		<nav class="-mr-3.5 flex gap-1.5">
			<a
				href={resolve('/lapor')}
				class="{navItem} {onLapor ? 'border-line text-ink' : ''}"
				aria-current={onLapor ? 'page' : undefined}
			>
				<span class="u-draw">Ceritakan pengalaman</span>
			</a>
			<button type="button" class={navItem} onclick={onAbout}>Tentang</button>
		</nav>
	</div>
</header>
