<script lang="ts">
	import { enhance } from '$app/forms';
	import { resolve } from '$app/paths';
	import { OUTCOMES, fmtDateTime, patternLabel } from '$lib/labels';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const r = $derived(data.report);

	let busy = $state(false);
	let copied = $state('');

	// the reporter's link is copied, never opened from the signed-in panel
	async function copyLink() {
		try {
			await navigator.clipboard.writeText(r.link);
			copied = 'Tautan disalin';
		} catch {
			copied = 'Gagal menyalin, salin manual dari teks di sebelahnya';
		}
		setTimeout(() => (copied = ''), 2500);
	}
	const paragraphs = $derived(r.story.split(/\n\s*\n/).filter((p) => p.trim()));
</script>

<svelte:head>
	<title>Laporan {r.platformName}, admin Ekushia</title>
</svelte:head>

<a class="back" href={resolve('/laporan')}>
	<svg
		viewBox="0 0 24 24"
		fill="none"
		stroke="currentColor"
		stroke-width="2"
		stroke-linecap="round"
		aria-hidden="true"
	>
		<path d="M15 6l-6 6 6 6" />
	</svg>Semua laporan
</a>
<div class="page-head enter">
	<div>
		<h1>{r.platformName}</h1>
		<p class="meta">
			Dikirim {fmtDateTime(r.created)}.
			{#if r.platform}
				Platform ini dikenali sebagai {r.platform}.
			{:else}
				Platform ini belum ada di daftar Ekushia.
			{/if}
		</p>
	</div>
</div>

<div class="detail">
	<div>
		<section class="story" aria-labelledby="cerita-title">
			<h2 id="cerita-title">Cerita pelapor</h2>
			{#each paragraphs as p, i (i)}
				<p>{p}</p>
			{/each}
		</section>

		<section class="section" aria-labelledby="diterima-title">
			<h2 id="diterima-title">Pesan atau lowongan yang diterima</h2>
			{#if r.receivedText}
				<pre class="received">{r.receivedText}</pre>
			{:else}
				<p class="help">Pelapor tidak menempelkan pesan atau isi lowongan.</p>
			{/if}
		</section>

		<section class="section" aria-labelledby="tautan-title">
			<h2 id="tautan-title">Tautan dari pelapor</h2>
			{#if r.link}
				<div class="copy-link">
					<code class="plain-link">{r.link}</code>
					<button class="row-btn" type="button" onclick={copyLink}>
						{copied || 'Salin tautan'}
					</button>
				</div>
				<p class="help">
					Tautan ini belum diperiksa, jadi sengaja tidak bisa diklik. Kalau perlu membukanya, salin
					lalu buka di jendela penyamaran (incognito).
				</p>
			{:else}
				<p class="help">Pelapor tidak menyertakan tautan.</p>
			{/if}
		</section>
	</div>

	<aside class="panel" aria-label="Keputusan dan rincian laporan">
		<!-- the one decision on this page comes first -->
		<form
			class="decide decide--top"
			method="post"
			action="?/count"
			use:enhance={() => {
				busy = true;
				return async ({ update }) => {
					await update();
					busy = false;
				};
			}}
		>
			<p class="decide__state">
				{#if r.isCounted}
					<span class="tag">Dipakai</span> Laporan ini ikut dipakai untuk menyusun saran.
				{:else}
					<span class="tag off">Tidak dipakai</span> Laporan ini tidak dipakai untuk menyusun saran.
				{/if}
			</p>
			<input type="hidden" name="counted" value={r.isCounted ? '0' : '1'} />
			<button class="btn ghost" type="submit" aria-busy={busy ? 'true' : undefined}>
				{r.isCounted ? 'Jangan pakai laporan ini' : 'Pakai lagi laporan ini'}
			</button>
			<p class="help">
				{#if r.isCounted}
					Pilih ini kalau laporannya spam, laporan ganda, atau membicarakan orang tertentu.
				{:else}
					Kamu bisa memakainya lagi kapan saja.
				{/if}
			</p>
		</form>
		<p class="status" role="status" aria-live="polite">{form?.message ?? ''}</p>
		<dl class="decide__details">
			<div>
				<dt>Hasil akhir</dt>
				<dd>
					{#if r.outcome}
						<span class="tag {OUTCOMES[r.outcome].cls}">{OUTCOMES[r.outcome].label}</span>
					{/if}
				</dd>
			</div>
			<div>
				<dt>Tanda bahaya yang dicentang pelapor</dt>
				<dd>
					{#if r.patterns.length}
						<ul>
							{#each r.patterns as p (p)}<li>{patternLabel(p)}</li>{/each}
						</ul>
					{:else}
						Tidak ada
					{/if}
				</dd>
			</div>
			{#if r.otherFlag}
				<div>
					<dt>Hal lain yang ditulis pelapor</dt>
					<dd>{r.otherFlag}</dd>
				</div>
			{/if}
			<div>
				<dt>Kontak pelapor</dt>
				<dd>{r.contact || 'Tidak diisi, atau sudah dihapus otomatis setelah 90 hari'}</dd>
			</div>
		</dl>
	</aside>
</div>
