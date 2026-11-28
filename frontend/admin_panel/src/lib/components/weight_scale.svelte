<script lang="ts">
	import { fmtWeight } from '$lib/labels';
	import type { Keyword } from '$lib/server/data';

	// A 0 to 3 track: the weight learned from the reports, and the one the
	// team set when there is one (that one is used). The part under 0.9 and
	// the cap at 3 are drawn by the track's CSS.
	let { k }: { k: Keyword } = $props();

	const learned = $derived(k.badHits + k.otherHits > 0);
	const used = $derived(k.override || k.weight);
	const pos = (w: number) => Math.min(Math.max(w, 0), 3);
</script>

<div class="scale" class:has-set={!!k.override}>
	<div class="scale__track" role="img" aria-label="Bobot dipakai {fmtWeight(used)} dari 3">
		<span class="scale__mark" style="--w: {pos(k.weight)}"></span>
		{#if k.override}
			<span class="scale__mark set" style="--w: {pos(k.override)}"></span>
		{/if}
	</div>
	<span class="scale__value">
		{#if k.override}
			{fmtWeight(k.override)}<small>diatur sendiri, otomatis {fmtWeight(k.weight)}</small>
		{:else if learned}
			{fmtWeight(k.weight)}<small>otomatis dari laporan</small>
		{:else}
			{fmtWeight(k.weight)}<small>awal, belum ada laporan</small>
		{/if}
	</span>
</div>
