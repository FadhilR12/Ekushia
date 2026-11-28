<script lang="ts">
	import type { Sort, SortKey } from '$lib/server/data';

	// A column header that sorts its table. The button submits the section's
	// GET form, so sorting works without JavaScript and keeps the filters.
	let {
		label,
		key,
		sort,
		param,
		form,
		num = false
	}: {
		label: string;
		key: SortKey;
		sort: Sort;
		// the query parameter of the section, "urut" or "urutbaru"
		param: string;
		// the id of the section's sort form
		form: string;
		num?: boolean;
	} = $props();

	const active = $derived(sort?.key === key);
	// a phrase sorts A to Z first, the numbers and dates highest first
	const first = $derived(key === 'kata' ? 'asc' : 'desc');
	const next = $derived(active ? (sort?.dir === 'asc' ? 'desc' : 'asc') : first);
	const ariaSort = $derived(
		active ? (sort?.dir === 'asc' ? 'ascending' : 'descending') : undefined
	);
	const hint = $derived(
		key === 'kata'
			? next === 'asc'
				? 'urutkan A ke Z'
				: 'urutkan Z ke A'
			: key === 'masuk'
				? next === 'desc'
					? 'urutkan terbaru dulu'
					: 'urutkan terlama dulu'
				: next === 'desc'
					? 'urutkan terbesar dulu'
					: 'urutkan terkecil dulu'
	);
</script>

<th scope="col" class:num aria-sort={ariaSort}>
	<button
		class="sort-btn"
		class:active
		type="submit"
		{form}
		name={param}
		value="{key}:{next}"
		aria-label="{label}, {hint}"
	>
		{label}
		<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true">
			{#if active && sort?.dir === 'asc'}
				<path d="M8 14l4-4 4 4" />
			{:else if active}
				<path d="M8 10l4 4 4-4" />
			{:else}
				<path d="M8 10l4-4 4 4M8 14l4 4 4-4" />
			{/if}
		</svg>
	</button>
</th>
