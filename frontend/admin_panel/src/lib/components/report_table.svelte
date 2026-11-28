<script lang="ts">
	import { resolve } from '$app/paths';
	import { OUTCOMES, fmtDateTime } from '$lib/labels';
	import type { ReportRow } from '$lib/server/data';

	let { rows, caption }: { rows: ReportRow[]; caption: string } = $props();
</script>

<table class="data-table">
	<caption class="sr-only">{caption}</caption>
	<thead>
		<tr>
			<th scope="col">Platform</th>
			<th scope="col">Dikirim</th>
			<th scope="col">Hasil akhir</th>
			<th scope="col">Tanda bahaya</th>
			<th scope="col">Status</th>
		</tr>
	</thead>
	<tbody>
		{#each rows as r (r.id)}
			<tr class="linked" class:is-off={!r.isCounted}>
				<td class="lead-cell">
					<a class="row-link" href={resolve('/laporan/[id]', { id: r.id })}>{r.platformName}</a>
				</td>
				<td data-label="Dikirim" class="muted nowrap">{fmtDateTime(r.created)}</td>
				<td data-label="Hasil akhir">
					{#if r.outcome}
						<span class="tag {OUTCOMES[r.outcome].cls}">{OUTCOMES[r.outcome].label}</span>
					{/if}
				</td>
				<td data-label="Tanda bahaya" class="muted">
					{r.flags === 0 ? 'Tidak ada' : `${r.flags} dicentang`}
				</td>
				<td data-label="Status">
					{#if r.isCounted}
						<span class="tag">Dipakai</span>
					{:else}
						<span class="tag off">Tidak dipakai</span>
					{/if}
				</td>
			</tr>
		{/each}
	</tbody>
</table>
