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
			copied = 'Salin manual dari teks di sebelahnya';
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
			Masuk {fmtDateTime(r.created)}.
			{#if r.platform}
				Dikenali sebagai {r.platform} di daftar platform.
			{:else}
				Platform ini belum ada di daftar platform.
			{/if}
		</p>
	</div>
</div>

<div class="detail">
	<div>
		<section class="story" aria-labelledby="cerita-title">
			<h2 id="cerita-title">Cerita</h2>
			{#each paragraphs as p, i (i)}
				<p>{p}</p>
			{/each}
		</section>

		<section class="section" aria-labelledby="diterima-title">
			<h2 id="diterima-title">Yang diterima</h2>
			{#if r.receivedText}
				<pre class="received">{r.receivedText}</pre>
			{:else}
				<p class="help">Pelapor tidak menempelkan pesan atau teks lowongan.</p>
			{/if}
		</section>

		<section class="section" aria-labelledby="tautan-title">
			<h2 id="tautan-title">Tautan</h2>
			{#if r.link}
				<div class="copy-link">
					<code class="plain-link">{r.link}</code>
					<button class="row-btn" type="button" onclick={copyLink}>
						{copied || 'Salin tautan'}
					</button>
				</div>
				<p class="help">
					Tautan dari pelapor, belum diperiksa. Kalau perlu membukanya, tempel di jendela
					penyamaran, jangan di browser yang sedang masuk ke admin.
				</p>
			{:else}
				<p class="help">Pelapor tidak menyertakan tautan.</p>
			{/if}
		</section>
	</div>

	<aside class="panel" aria-label="Rincian dan status">
		<dl>
			<div>
				<dt>Akhirnya</dt>
				<dd>
					{#if r.outcome}
						<span class="tag {OUTCOMES[r.outcome].cls}">{OUTCOMES[r.outcome].label}</span>
					{/if}
				</dd>
			</div>
			<div>
				<dt>Tanda bahaya yang dicentang</dt>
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
					<dt>Hal lain</dt>
					<dd>{r.otherFlag}</dd>
				</div>
			{/if}
			<div>
				<dt>Kontak</dt>
				<dd>{r.contact || 'Tidak ada, atau sudah dihapus setelah 90 hari'}</dd>
			</div>
			<div>
				<dt>Status</dt>
				<dd>
					{#if r.isCounted}
						<span class="tag">Dihitung</span>
					{:else}
						<span class="tag off">Tidak dihitung</span>
					{/if}
				</dd>
			</div>
		</dl>
		<form
			class="decide"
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
			<input type="hidden" name="counted" value={r.isCounted ? '0' : '1'} />
			<p class="help">
				{#if r.isCounted}
					Laporan ini ikut menentukan bobot tanda bahaya. Jangan hitung kalau isinya spam, duplikat,
					atau membahas orang pribadi.
				{:else}
					Laporan ini tidak dipakai untuk bobot dan saran. Bisa dihitung lagi kapan saja.
				{/if}
			</p>
			<button class="btn ghost" type="submit" aria-busy={busy ? 'true' : undefined}>
				{r.isCounted ? 'Jangan dihitung' : 'Hitung lagi'}
			</button>
		</form>
		<p class="status" role="status" aria-live="polite">{form?.message ?? ''}</p>
	</aside>
</div>
