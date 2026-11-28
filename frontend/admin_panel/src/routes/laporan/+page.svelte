<script lang="ts">
	import { resolve } from '$app/paths';
	import ReportTable from '$lib/components/report_table.svelte';
	import { OUTCOMES, fmtInt } from '$lib/labels';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const f = $derived(data.filter);
	const list = $derived(data.list);
	const filtered = $derived(!!(f.outcome || f.counted || f.q));
</script>

<svelte:head>
	<title>Laporan anggota, admin Ekushia</title>
</svelte:head>

<div class="page-head enter">
	<div>
		<h1>Laporan</h1>
		<p class="lead">
			Semua laporan dari anggota, yang terbaru di atas. Buka sebuah laporan untuk membaca isinya dan
			memilih apakah laporan itu dipakai untuk saran.
		</p>
	</div>
</div>

<form class="filters" role="search" aria-label="Filter laporan" data-sveltekit-keepfocus>
	<div class="field">
		<label for="f-akhirnya">Hasil akhir</label>
		<select class="input" id="f-akhirnya" name="akhirnya" value={f.outcome}>
			<option value="">Semua</option>
			{#each Object.entries(OUTCOMES) as [value, o] (value)}
				<option {value}>{o.label}</option>
			{/each}
		</select>
	</div>
	<div class="field">
		<label for="f-status">Status</label>
		<select class="input" id="f-status" name="status" value={f.counted}>
			<option value="">Semua</option>
			<option value="1">Dipakai</option>
			<option value="0">Tidak dipakai</option>
		</select>
	</div>
	<div class="field grow">
		<label for="f-cari">Platform</label>
		<input
			class="input"
			id="f-cari"
			name="cari"
			type="search"
			maxlength="80"
			placeholder="Nama platform atau perusahaan"
			value={f.q}
		/>
	</div>
	<button class="btn ghost" type="submit">Tampilkan</button>
</form>

{#if list.rows.length}
	<ReportTable rows={list.rows} caption="Laporan anggota, terbaru dulu" />
	<nav class="pager" aria-label="Halaman laporan">
		<span>Halaman {list.page} dari {list.totalPages} ({fmtInt(list.total)} laporan)</span>
		<!-- a GET form keeps the filters and works without JavaScript -->
		<form class="pager__links" method="get" aria-label="Pindah halaman">
			{#if f.outcome}<input type="hidden" name="akhirnya" value={f.outcome} />{/if}
			{#if f.counted}<input type="hidden" name="status" value={f.counted} />{/if}
			{#if f.q}<input type="hidden" name="cari" value={f.q} />{/if}
			{#if list.page > 1}
				<button class="btn ghost" type="submit" name="halaman" value={list.page - 1}>
					Sebelumnya
				</button>
			{/if}
			{#if list.page < list.totalPages}
				<button class="btn ghost" type="submit" name="halaman" value={list.page + 1}>
					Berikutnya
				</button>
			{/if}
		</form>
	</nav>
{:else if filtered}
	<p class="aside-note">
		Tidak ada laporan yang cocok dengan filter ini. <a class="link" href={resolve('/laporan')}>
			Hapus filter
		</a> untuk melihat semua laporan.
	</p>
{:else}
	<p class="aside-note">
		Belum ada laporan. Laporan yang dikirim anggota lewat halaman Lapor akan muncul di sini.
	</p>
{/if}
