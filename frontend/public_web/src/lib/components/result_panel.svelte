<script lang="ts">
	import { resolve } from '$app/paths';
	import type { CheckResult } from '$lib/api/check';

	let { result, onAgain }: { result: CheckResult; onAgain: () => void } = $props();

	// color always comes with its label
	const tierClass = {
		caution: 'text-error border-error/30',
		mixed: 'text-amber border-amber/30',
		positive: 'text-accent-strong border-accent-strong/30'
	};
</script>

<section class="animate-fade-in">
	<article
		class="mx-auto max-w-[560px] rounded-2xl border border-line bg-panel bg-[linear-gradient(180deg,rgba(255,255,255,0.02),transparent_60%)] px-[1.6rem] pt-7 pb-2 max-[560px]:px-[1.15rem] max-[560px]:pt-6"
	>
		<span
			class="inline-flex items-center rounded-full border px-3.5 py-1 text-[0.78rem] font-medium {tierClass[
				result.tier
			]}"
		>
			{result.label}
		</span>
		<p
			class="mt-4 font-display text-[1.3rem] leading-[1.35] font-medium tracking-[-0.01em] max-[560px]:text-[1.12rem]"
		>
			{result.advice}
		</p>

		<hr class="mt-[1.4rem] mb-[1.1rem] border-line" />
		<p class="mb-3 text-[0.68rem] tracking-[0.14em] text-faint uppercase">
			Yang perlu kamu lakukan
		</p>
		<ul class="grid gap-[0.95rem]">
			{#each result.steps as step (step.do)}
				<li
					class="relative pl-[1.1rem] text-[0.84rem] text-muted before:absolute before:top-[0.7em] before:left-0 before:h-px before:w-[5px] before:bg-faint"
				>
					<b class="block font-medium text-ink">{step.do}</b>
					<span class="mt-0.5 block text-[0.76rem] text-faint">{step.why}</span>
				</li>
			{/each}
		</ul>

		{#if result.showAltJobs}
			<p
				class="mt-[1.4rem] flex flex-wrap items-center justify-between gap-x-4 gap-y-3 rounded-xl border border-line bg-accent-strong/[0.04] px-4 py-1 text-[0.82rem] text-muted"
			>
				<span>Mau cari lowongan remote lain?</span>
				<a
					href="https://idnremote.com"
					target="_blank"
					rel="noopener"
					class="group inline-flex min-h-11 items-center font-medium text-accent-strong no-underline"
				>
					<span class="u-draw">Lihat di idnremote.com</span>
				</a>
			</p>
		{/if}

		<p class="mt-[1.4rem] text-[0.72rem] text-faint">{result.basis}</p>

		<div class="mt-[1.4rem] flex flex-wrap justify-between gap-4 border-t border-line pt-1.5">
			<a
				href={resolve('/')}
				class="group inline-flex min-h-11 items-center text-[0.8rem] text-muted no-underline"
				onclick={(e) => {
					e.preventDefault();
					onAgain();
				}}
			>
				<span class="u-draw">Cek lowongan lain</span>
			</a>
			<a
				href={resolve('/lapor')}
				class="group inline-flex min-h-11 items-center text-[0.8rem] text-accent-strong no-underline"
			>
				<span class="u-draw">Ceritakan pengalamanmu</span>
			</a>
		</div>
	</article>
</section>
