<script lang="ts">
	import { OTHER_LABEL, PATTERNS } from '$lib/report/patterns';

	// A multi-select dropdown of the red-flag patterns. It is a <details>, so
	// without JavaScript it still opens and its checkboxes post with the form.
	let {
		selected = $bindable<string[]>([]),
		other = $bindable(false),
		labelledby,
		onother
	}: {
		selected: string[];
		other: boolean;
		labelledby: string;
		/** Called when "Hal lain" gets ticked, to move to its text field. */
		onother?: () => void;
	} = $props();

	let open = $state(false);
	let details: HTMLDetailsElement;
	let summary: HTMLElement;

	const count = $derived(selected.length + (other ? 1 : 0));
	// the chips under the dropdown, "Hal lain" last
	const chips = $derived([
		...PATTERNS.filter((p) => selected.includes(p.value)).map((p) => ({
			label: p.label,
			remove: () => (selected = selected.filter((v) => v !== p.value))
		})),
		...(other ? [{ label: OTHER_LABEL, remove: () => (other = false) }] : [])
	]);

	// close on Escape, or a click or focus outside
	$effect(() => {
		if (!open) return;
		const outside = (e: Event) => {
			if (!details.contains(e.target as Node)) open = false;
		};
		const onkeydown = (e: KeyboardEvent) => {
			if (e.key !== 'Escape') return;
			e.preventDefault();
			open = false;
			summary.focus();
		};
		document.addEventListener('pointerdown', outside);
		document.addEventListener('focusin', outside);
		document.addEventListener('keydown', onkeydown);
		return () => {
			document.removeEventListener('pointerdown', outside);
			document.removeEventListener('focusin', outside);
			document.removeEventListener('keydown', onkeydown);
		};
	});

	function onOtherChange() {
		if (other) {
			open = false;
			onother?.();
		}
	}

	const row =
		'flex min-h-11 cursor-pointer items-center gap-3 rounded-lg px-3 py-2 text-[0.86rem] leading-[1.4] text-muted transition hover:bg-panel-2 hover:text-ink has-checked:text-ink';
	const chip =
		'inline-flex min-h-9 max-w-full items-center gap-1.5 rounded-full border border-accent-strong/40 bg-panel-2 py-1 pr-1 pl-3 text-left text-[0.78rem] text-ink';
</script>

<div role="group" aria-labelledby={labelledby} class="grid gap-2.5">
	<details bind:this={details} bind:open class="group/dd relative">
		<summary
			bind:this={summary}
			class="flex min-h-12 cursor-pointer list-none items-center justify-between gap-3 rounded-xl border border-line-strong bg-panel px-[0.95rem] py-[0.7rem] text-base transition select-none group-open/dd:border-accent-strong group-open/dd:bg-panel-2 hover:border-ink/35 [&::-webkit-details-marker]:hidden"
		>
			<span class={count ? 'text-ink' : 'text-faint'}>
				{count ? `${count} dipilih` : 'Pilih yang kamu alami'}
			</span>
			<svg
				class="size-4 flex-none text-muted transition group-open/dd:rotate-180"
				viewBox="0 0 24 24"
				fill="none"
				stroke="currentColor"
				stroke-width="2"
				stroke-linecap="round"
				stroke-linejoin="round"
				aria-hidden="true"
			>
				<path d="m6 9 6 6 6-6" />
			</svg>
		</summary>

		<div
			class="z-20 mt-2 max-h-[min(380px,60vh)] overflow-y-auto overscroll-contain rounded-xl border border-line-strong bg-panel p-1.5 shadow-[0_12px_32px_rgba(0,0,0,0.55)] [@media(scripting:enabled)]:absolute [@media(scripting:enabled)]:inset-x-0 [@media(scripting:enabled)]:top-full"
		>
			{#each PATTERNS as p (p.value)}
				<label class={row}>
					<input
						class="tick"
						type="checkbox"
						name="patterns"
						value={p.value}
						bind:group={selected}
					/>
					{p.label}
				</label>
			{/each}
			<div class="mx-3 my-1.5 border-t border-line"></div>
			<label class={row}>
				<input
					class="tick"
					type="checkbox"
					name="other"
					bind:checked={other}
					onchange={onOtherChange}
					aria-controls="other-field"
				/>
				{OTHER_LABEL}
			</label>
		</div>
	</details>

	{#if chips.length}
		<ul class="flex flex-wrap gap-2" aria-label="Yang kamu pilih">
			{#each chips as c (c.label)}
				<li class="max-w-full">
					<span class={chip}>
						<span class="min-w-0">{c.label}</span>
						<button
							type="button"
							class="grid size-7 flex-none cursor-pointer place-items-center rounded-full text-muted transition hover:bg-line hover:text-ink"
							aria-label="Hapus pilihan: {c.label}"
							onclick={c.remove}
						>
							<svg
								class="size-3.5"
								viewBox="0 0 24 24"
								fill="none"
								stroke="currentColor"
								stroke-width="2.2"
								stroke-linecap="round"
								aria-hidden="true"
							>
								<path d="M6 6l12 12M18 6 6 18" />
							</svg>
						</button>
					</span>
				</li>
			{/each}
		</ul>
	{/if}
</div>
