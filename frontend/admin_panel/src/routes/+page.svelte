<script lang="ts">
	import { resolve } from '$app/paths';
	import ReportTable from '$lib/components/report_table.svelte';
	import { TIERS, fmtDate, fmtDateTime, fmtInt, fmtPercent } from '$lib/labels';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const s = $derived(data.summary);
	const total = $derived(s.checks.caution + s.checks.mixed + s.checks.positive);
	const barLabel = $derived(
		TIERS.map((t) => `${t.label} ${fmtPercent(s.checks[t.value], total)}`).join(', ')
	);
</script>

<svelte:head>
	<title>Ringkasan, admin Ekushia</title>
</svelte:head>

<div class="page-head enter">
	<div>
		<h1>Ringkasan</h1>
		<p class="lead">Cek dan laporan 30 hari terakhir, sampai {fmtDate(new Date())}.</p>
	</div>
</div>

{#if s.pending > 0}
	<p class="status">
		{s.pending} kata baru dari laporan menunggu ditinjau.
		<a class="link" href={resolve('/tanda-bahaya')}>Tinjau di tanda bahaya</a>
	</p>
{/if}

<section aria-labelledby="cek-title">
	<h2 id="cek-title" class="sr-only">Cek per saran</h2>
	<p class="figure-line">
		<span class="fig">{fmtInt(total)}</span>
		<span class="fig-text">cek dijalankan anggota dalam 30 hari terakhir</span>
	</p>
	{#if total > 0}
		<div class="tierbar">
			<div class="tierbar__track" role="img" aria-label={barLabel}>
				{#each TIERS as t (t.value)}
					{#if s.checks[t.value] > 0}
						<span class={t.value} style="flex: {s.checks[t.value]}"></span>
					{/if}
				{/each}
			</div>
			<ul class="tierbar__legend">
				{#each TIERS as t (t.value)}
					<li class={t.value}>
						<b>{t.label}</b><span>
							{fmtInt(s.checks[t.value])} cek, {fmtPercent(s.checks[t.value], total)}
						</span>
					</li>
				{/each}
			</ul>
		</div>
	{:else}
		<p class="aside-note">Belum ada cek dalam 30 hari terakhir.</p>
	{/if}
</section>

<div class="split">
	<section aria-labelledby="terbaru-title">
		<h2 id="terbaru-title">Laporan terbaru</h2>
		{#if s.latest.length}
			<ReportTable rows={s.latest} caption="Lima laporan terbaru" />
			<p class="aside-note"><a class="link" href={resolve('/laporan')}>Lihat semua laporan</a></p>
		{:else}
			<p class="aside-note">
				Belum ada laporan. Laporan dari halaman lapor di situs publik akan muncul di sini.
			</p>
		{/if}
	</section>
	<section aria-labelledby="laporan-title">
		<h2 id="laporan-title">Laporan</h2>
		<dl class="facts">
			<div>
				<dt>Masuk</dt>
				<dd>{fmtInt(s.reports.total)}</dd>
			</div>
			<div>
				<dt>Dihitung</dt>
				<dd>{fmtInt(s.reports.counted)}</dd>
			</div>
			<div>
				<dt>Tidak dihitung</dt>
				<dd>{fmtInt(s.reports.uncounted)}</dd>
			</div>
			<div>
				<dt>Masuk 7 hari terakhir</dt>
				<dd>{fmtInt(s.reports.lastWeek)}</dd>
			</div>
		</dl>
		<p class="aside-note">
			{#if s.weightsAt}
				Bobot tanda bahaya terakhir dihitung {fmtDateTime(s.weightsAt)}.
			{:else}
				Bobot tanda bahaya belum pernah dihitung dari laporan.
			{/if}
			<a class="link" href={resolve('/tanda-bahaya')}>Buka tanda bahaya</a>
		</p>
	</section>
</div>
