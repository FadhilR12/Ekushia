<script lang="ts" module>
	// The steps the API Server takes (PRD, Input handling). The animation runs
	// while the check is pending; the page waits until it has shown them all.
	export const PHASES = [
		'Membaca teks yang kamu tempel…',
		'Membuka link yang kamu kirim…',
		'Mencari tanda bahaya…',
		'Mencocokkan dengan pengalaman anggota…'
	];
	export const PHASE_MS = 600;
	/** MIN_CHECKING_MS keeps the checking screen up until every step was shown. */
	export const MIN_CHECKING_MS = 80 + PHASES.length * PHASE_MS + 300;
</script>

<script lang="ts">
	import { onMount } from 'svelte';

	let { input }: { input: string } = $props();

	const CIRC = 339.3; // 2πr, r = 54

	let phase = $state(0);
	let filled = $state(0);

	const shown = $derived.by(() => {
		const oneLine = input.replace(/\s+/g, ' ').trim();
		return oneLine.length > 44 ? oneLine.slice(0, 44) + '…' : oneLine;
	});

	onMount(() => {
		const timers = PHASES.map((_, i) =>
			setTimeout(
				() => {
					phase = i;
					filled = i + 1;
				},
				80 + i * PHASE_MS
			)
		);
		return () => timers.forEach(clearTimeout);
	});
</script>

<section aria-live="polite" class="animate-fade-in">
	<div
		class="mx-auto max-w-[560px] rounded-2xl border border-line bg-panel bg-[linear-gradient(180deg,rgba(255,255,255,0.02),transparent_60%)] px-6 pt-10 pb-9 text-center"
	>
		<div class="animate-breathe text-[0.68rem] tracking-[0.14em] text-muted uppercase">
			Sedang memeriksa
		</div>
		<div
			class="mt-5 inline-flex max-w-full items-center gap-2 rounded-lg border border-line bg-black/25 px-3 py-1.5 text-[0.75rem]"
		>
			<svg
				class="size-[13px] flex-none text-faint"
				viewBox="0 0 24 24"
				fill="none"
				stroke="currentColor"
				stroke-width="2"
				stroke-linecap="round"
				aria-hidden="true"
			>
				<path d="M10 14a4 4 0 0 0 5.7 0l3-3a4 4 0 0 0-5.7-5.7l-1 1" /><path
					d="M14 10a4 4 0 0 0-5.7 0l-3 3a4 4 0 0 0 5.7 5.7l1-1"
				/>
			</svg>
			<span class="truncate">{shown}</span>
		</div>

		<div class="relative mx-auto mt-9 mb-7 size-33">
			<div
				class="absolute inset-[18px] animate-glow rounded-full bg-[radial-gradient(circle,rgba(143,188,143,0.14),transparent_70%)]"
			></div>
			<svg class="size-full -rotate-90" viewBox="0 0 120 120" aria-hidden="true">
				<circle cx="60" cy="60" r="54" fill="none" stroke-width="3" class="stroke-ink/[0.07]" />
				<circle
					cx="60"
					cy="60"
					r="54"
					fill="none"
					stroke-width="3"
					stroke-linecap="round"
					stroke-dasharray={CIRC}
					stroke-dashoffset={CIRC * (1 - filled / PHASES.length)}
					class="stroke-accent-strong drop-shadow-[0_0_6px_rgba(182,216,168,0.55)] transition-[stroke-dashoffset] duration-700 ease-[cubic-bezier(.4,0,.2,1)]"
				/>
			</svg>
			<svg
				class="absolute inset-0 size-full animate-spin-ring"
				viewBox="0 0 120 120"
				aria-hidden="true"
			>
				<circle
					cx="60"
					cy="60"
					r="54"
					fill="none"
					stroke-width="3"
					stroke-linecap="round"
					stroke-dasharray="40 299.3"
					class="stroke-accent-strong/35"
				/>
			</svg>
			<div class="absolute inset-0 grid place-items-center text-accent-strong" aria-hidden="true">
				<svg
					class="size-[26px]"
					viewBox="0 0 24 24"
					fill="none"
					stroke="currentColor"
					stroke-width="1.8"
					stroke-linecap="round"
				>
					<circle cx="11" cy="11" r="7" /><path d="m20 20-3.5-3.5" />
				</svg>
			</div>
		</div>

		{#key phase}
			<p class="min-h-[1.4em] animate-fade-in text-[0.85rem]">{PHASES[phase]}</p>
		{/key}
		<p class="mt-1.5 text-[0.66rem] tracking-[0.14em] text-faint uppercase">
			Langkah <b class="font-semibold text-ink">{phase + 1}</b> dari {PHASES.length}
		</p>
	</div>
</section>
