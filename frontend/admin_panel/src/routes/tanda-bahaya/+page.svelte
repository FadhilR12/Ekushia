<script lang="ts">
	import { enhance } from '$app/forms';
	import { resolve } from '$app/paths';
	import type { SubmitFunction } from '@sveltejs/kit';
	import SortHeader from '$lib/components/sort_header.svelte';
	import WeightChoice from '$lib/components/weight_choice.svelte';
	import WeightScale from '$lib/components/weight_scale.svelte';
	import {
		PATTERNS,
		SEVERITIES,
		fmtDateTime,
		fmtDay,
		fmtInt,
		fmtWeight,
		patternLabel
	} from '$lib/labels';
	import type { Keyword, Sort } from '$lib/server/data';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const f = $derived(data.filter);
	const filtered = $derived(!!(f.pattern || f.active || f.q));
	const sortValue = (s: Sort) => (s ? `${s.key}:${s.dir}` : '');

	let editDialog = $state<HTMLDialogElement>();
	let reviewDialog = $state<HTMLDialogElement>();
	let addDialog = $state<HTMLDialogElement>();
	let editing = $state<Keyword | null>(null);
	let reviewing = $state<Keyword | null>(null);
	let editMode = $state<'auto' | 'manual'>('auto');
	let reviewMode = $state<'auto' | 'manual'>('auto');
	let busy = $state('');

	// the errors of the dialog that was just submitted
	type Errors = Record<string, string | undefined>;
	const errorsOf = (action: string): Errors =>
		form?.action === action && 'errors' in form ? (form.errors as Errors) : {};
	const failedOf = (action: string) =>
		form?.action === action && 'id' in form && 'message' in form ? form.message : '';
	const editErrors = $derived(errorsOf('update'));
	const editFailed = $derived(failedOf('update'));
	const reviewErrors = $derived(errorsOf('review'));
	const reviewFailed = $derived(failedOf('review'));
	const addErrors = $derived(errorsOf('create'));
	const addFailed = $derived(
		form?.action === 'create' && 'values' in form && !('errors' in form) ? form.message : ''
	);
	const addValues = $derived(form?.action === 'create' && 'values' in form ? form.values : null);
	// success messages and the recompute's answer show above the sections
	const pageStatus = $derived(
		form && (form.action === 'recompute' || !('values' in form || 'id' in form)) ? form.message : ''
	);

	// what a dialog shows: what was just refused, else the phrase as stored
	const editValues = $derived(
		form?.action === 'update' && 'values' in form && form.values && 'isActive' in form.values
			? { override: form.values.override, isActive: form.values.isActive }
			: {
					override: editing?.override ? fmtWeight(editing.override) : '',
					isActive: editing?.isActive ?? true
				}
	);
	const reviewValues = $derived(
		form?.action === 'review' && 'values' in form && form.values && 'pattern' in form.values
			? { override: form.values.override, pattern: form.values.pattern }
			: { override: '', pattern: reviewing?.pattern ?? '' }
	);

	function openEdit(k: Keyword) {
		editing = k;
		editMode = k.override ? 'manual' : 'auto';
		form = null;
		editDialog?.showModal();
	}
	function openReview(k: Keyword) {
		reviewing = k;
		reviewMode = 'auto';
		form = null;
		reviewDialog?.showModal();
	}
	function openAdd() {
		form = null;
		addDialog?.showModal();
	}

	// a dialog closes on success and stays open with its errors otherwise; the
	// form finds its own dialog, which isn't bound yet when the action starts
	const submit =
		(name: string): SubmitFunction =>
		({ formElement }) => {
			busy = name;
			const dialog = formElement.closest('dialog');
			return async ({ result, update }) => {
				await update({ reset: result.type === 'success' });
				busy = '';
				if (result.type === 'success') dialog?.close();
				else
					dialog
						?.querySelector<HTMLElement>('[aria-invalid="true"], input:not([type=hidden])')
						?.focus();
			};
		};
</script>

<svelte:head>
	<title>Tanda bahaya, admin Ekushia</title>
</svelte:head>

<div class="page-head enter">
	<div>
		<h1>Tanda bahaya</h1>
		<p class="lead">
			Kata-kata yang dicari Ekushia di setiap lowongan yang dicek anggota. Bobot menunjukkan
			seberapa kuat sebuah kata membuat saran menjadi Tunda dulu. Bobot diperbarui otomatis setiap
			jam dari laporan.
		</p>
	</div>
	<div class="actions">
		<button class="btn ghost" type="button" onclick={openAdd}>Tambah kata</button>
		<form method="post" action="?/recompute" use:enhance={submit('recompute')}>
			<button class="btn" type="submit" aria-busy={busy === 'recompute' ? 'true' : undefined}>
				{busy === 'recompute' ? 'Memperbarui' : 'Perbarui bobot sekarang'}
			</button>
		</form>
	</div>
</div>
<p class="status" class:error={!!form && 'error' in form} role="status" aria-live="polite">
	{pageStatus ?? ''}
</p>

<form class="filters" role="search" aria-label="Filter tanda bahaya" data-sveltekit-keepfocus>
	<div class="field">
		<label for="f-pola">Jenis</label>
		<select class="input" id="f-pola" name="pola" value={f.pattern}>
			<option value="">Semua jenis</option>
			{#each PATTERNS as p (p.value)}<option value={p.value}>{p.label}</option>{/each}
		</select>
	</div>
	<div class="field">
		<label for="f-aktif">Status</label>
		<select class="input" id="f-aktif" name="aktif" value={f.active}>
			<option value="">Semua</option>
			<option value="1">Dipakai</option>
			<option value="0">Dimatikan</option>
		</select>
	</div>
	<div class="field grow">
		<label for="f-kata">Kata</label>
		<input
			class="input"
			id="f-kata"
			name="kata"
			type="search"
			maxlength="120"
			placeholder="Ketik kata yang dicari"
			value={f.q}
		/>
	</div>
	{#if f.sortApproved}<input type="hidden" name="urut" value={sortValue(f.sortApproved)} />{/if}
	{#if f.sortPending}<input type="hidden" name="urutbaru" value={sortValue(f.sortPending)} />{/if}
	<button class="btn ghost" type="submit">Tampilkan</button>
</form>

<!-- Each section sorts through its own GET form: the filters and the other
     section's order stay in the address. -->
<form id="sort-pending" method="get" hidden>
	{#if f.pattern}<input type="hidden" name="pola" value={f.pattern} />{/if}
	{#if f.active}<input type="hidden" name="aktif" value={f.active} />{/if}
	{#if f.q}<input type="hidden" name="kata" value={f.q} />{/if}
	{#if f.sortApproved}<input type="hidden" name="urut" value={sortValue(f.sortApproved)} />{/if}
</form>
<form id="sort-approved" method="get" hidden>
	{#if f.pattern}<input type="hidden" name="pola" value={f.pattern} />{/if}
	{#if f.active}<input type="hidden" name="aktif" value={f.active} />{/if}
	{#if f.q}<input type="hidden" name="kata" value={f.q} />{/if}
	{#if f.sortPending}<input type="hidden" name="urutbaru" value={sortValue(f.sortPending)} />{/if}
</form>

<section class="section" aria-labelledby="baru-title">
	<div class="section-head">
		<h2 id="baru-title">Usulan baru <span class="count">{fmtInt(data.pending.length)}</span></h2>
		<p class="lead">
			Kata yang sering muncul di laporan bermasalah dari anggota. Kata ini belum dipakai saat cek
			sampai kamu setujui.
		</p>
	</div>
	{#if data.pending.length}
		<table class="data-table">
			<caption class="sr-only">Usulan kata baru dari laporan, menunggu ditinjau</caption>
			<thead>
				<tr>
					<SortHeader
						label="Kata"
						key="kata"
						sort={f.sortPending}
						param="urutbaru"
						form="sort-pending"
					/>
					<th scope="col">Perkiraan jenis</th>
					<SortHeader
						label="Laporan bermasalah"
						key="laporan"
						sort={f.sortPending}
						param="urutbaru"
						form="sort-pending"
						num
					/>
					<th scope="col" class="num">Laporan lain</th>
					<SortHeader
						label="Diusulkan"
						key="masuk"
						sort={f.sortPending}
						param="urutbaru"
						form="sort-pending"
					/>
					<SortHeader
						label="Bobot otomatis"
						key="bobot"
						sort={f.sortPending}
						param="urutbaru"
						form="sort-pending"
						num
					/>
					<th scope="col"><span class="sr-only">Tinjau</span></th>
				</tr>
			</thead>
			<tbody>
				{#each data.pending as k (k.id)}
					<tr>
						<td class="lead-cell"><span class="phrase">{k.phrase}</span></td>
						<td data-label="Perkiraan jenis" class="muted">
							{k.pattern ? patternLabel(k.pattern) : 'Belum ada'}
						</td>
						<td data-label="Laporan bermasalah" class="num">{k.badHits}</td>
						<td data-label="Laporan lain" class="num">{k.otherHits}</td>
						<td data-label="Diusulkan" class="muted nowrap">{fmtDay(k.created)}</td>
						<td data-label="Bobot otomatis" class="num">{fmtWeight(k.weight)}</td>
						<td class="action-cell">
							<button
								class="btn"
								type="button"
								aria-label="Tinjau kata {k.phrase}"
								onclick={() => openReview(k)}
							>
								Tinjau
							</button>
						</td>
					</tr>
				{/each}
			</tbody>
		</table>
	{:else}
		<p class="aside-note">
			{filtered
				? 'Tidak ada usulan yang cocok dengan filter ini.'
				: 'Belum ada usulan baru. Usulan muncul otomatis setiap jam dari laporan anggota.'}
		</p>
	{/if}
</section>

<section class="section" aria-labelledby="ok-title">
	<div class="section-head">
		<h2 id="ok-title">
			Daftar tanda bahaya <span class="count">{fmtInt(data.approved.length)}</span>
		</h2>
		<p class="lead">Kata yang sudah disetujui. Semuanya dicari saat cek, kecuali yang dimatikan.</p>
	</div>
	<div class="legend">
		<span><i class="k-learned"></i>Garis hijau: bobot otomatis dari laporan</span>
		<span><i class="k-set"></i>Garis putih: bobot yang diatur admin, ini yang dipakai</span>
		<span><i class="k-zone"></i>Di bawah 0,9: kata ini sendirian belum mengubah saran</span>
		<span><i class="k-cap"></i>Bobot 3: kata ini sendirian sudah cukup untuk Tunda dulu</span>
	</div>
	<p class="aside-note table-note">
		Laporan bermasalah: anggota tidak dibayar, atau mencentang tanda bahaya. Yang dihitung hanya
		laporan yang dipakai, satu laporan per pelapor untuk setiap platform.
		{#if data.weightsAt}Bobot terakhir diperbarui {fmtDateTime(data.weightsAt)}.{/if}
	</p>
	{#if data.approved.length}
		<table class="data-table">
			<caption class="sr-only">
				Daftar tanda bahaya. Laporan bermasalah berarti anggota tidak dibayar atau mencentang tanda
				bahaya.
			</caption>
			<thead>
				<tr>
					<SortHeader
						label="Kata"
						key="kata"
						sort={f.sortApproved}
						param="urut"
						form="sort-approved"
					/>
					<th scope="col">Jenis</th>
					<SortHeader
						label="Laporan bermasalah"
						key="laporan"
						sort={f.sortApproved}
						param="urut"
						form="sort-approved"
						num
					/>
					<th scope="col" class="num">Laporan lain</th>
					<SortHeader
						label="Bobot"
						key="bobot"
						sort={f.sortApproved}
						param="urut"
						form="sort-approved"
					/>
					<th scope="col"><span class="sr-only">Ubah</span></th>
				</tr>
			</thead>
			<tbody>
				{#each data.approved as k (k.id)}
					<tr class:is-off={!k.isActive}>
						<td class="lead-cell">
							<span class="phrase">{k.phrase}</span>
							{#if !k.isActive}<span class="tag off">Dimatikan</span>{/if}
						</td>
						<td data-label="Jenis" class="muted">{patternLabel(k.pattern)}</td>
						<td data-label="Laporan bermasalah" class="num">{k.badHits}</td>
						<td data-label="Laporan lain" class="num">{k.otherHits}</td>
						<td data-label="Bobot"><WeightScale {k} /></td>
						<td class="action-cell">
							<button
								class="row-btn"
								type="button"
								aria-label="Ubah kata {k.phrase}"
								onclick={() => openEdit(k)}
							>
								Ubah
							</button>
						</td>
					</tr>
				{/each}
			</tbody>
		</table>
	{:else if filtered}
		<p class="aside-note">
			Tidak ada kata yang cocok dengan filter ini. <a class="link" href={resolve('/tanda-bahaya')}>
				Hapus filter
			</a> untuk melihat semua.
		</p>
	{:else}
		<p class="aside-note">Belum ada kata tanda bahaya. Mulai dengan menekan Tambah kata.</p>
	{/if}
</section>

<dialog id="review" bind:this={reviewDialog} aria-labelledby="review-title">
	{#if reviewing}
		<h2 id="review-title">Tinjau kata “{reviewing.phrase}”</h2>
		<p class="help">
			Kata ini muncul di {reviewing.badHits} laporan bermasalah dan {reviewing.otherHits} laporan lain.
			Setelah kamu setujui, kata ini langsung dicari di setiap lowongan yang dicek.
		</p>
		<form method="post" action="?/approve" use:enhance={submit('review')}>
			<input type="hidden" name="id" value={reviewing.id} />
			<input type="hidden" name="phrase" value={reviewing.phrase} />
			<div class="field">
				<label for="r-pola">Jenis tanda bahaya</label>
				<p class="field__error" id="r-pola-error">{reviewErrors.pattern ?? ''}</p>
				<select
					class="input"
					id="r-pola"
					name="pattern"
					value={reviewValues.pattern}
					aria-invalid={reviewErrors.pattern ? 'true' : undefined}
					aria-describedby="r-pola-error r-pola-help"
				>
					<option value="">Pilih jenis</option>
					{#each PATTERNS as p (p.value)}<option value={p.value}>{p.label}</option>{/each}
				</select>
				<p class="help" id="r-pola-help">
					{reviewing.pattern
						? 'Sudah diisi dengan tebakan dari laporan. Ganti kalau kurang pas.'
						: 'Pelapor tidak mencentang tanda bahaya apa pun, jadi pilih yang paling pas.'}
				</p>
			</div>
			<WeightChoice
				id="r"
				weight={reviewing.weight}
				learned={reviewing.badHits + reviewing.otherHits > 0}
				bind:mode={reviewMode}
				override={reviewValues.override}
				error={reviewErrors.weight_override}
			/>
			{#if reviewFailed}<p class="field__error">{reviewFailed}</p>{/if}
			<div class="row split-row">
				<button
					class="btn ghost danger"
					type="submit"
					formaction="?/reject"
					formnovalidate
					aria-describedby="r-reject-help"
				>
					Tolak
				</button>
				<span class="row-end">
					<button class="btn ghost" type="button" onclick={() => reviewDialog?.close()}>
						Batal
					</button>
					<button class="btn" type="submit" aria-busy={busy === 'review' ? 'true' : undefined}>
						Setujui
					</button>
				</span>
			</div>
			<p class="help" id="r-reject-help">Kata yang kamu tolak tidak akan diusulkan lagi.</p>
		</form>
	{/if}
</dialog>

<dialog id="edit" bind:this={editDialog} aria-labelledby="edit-title">
	{#if editing}
		<h2 id="edit-title">Ubah kata “{editing.phrase}”</h2>
		<p class="help">
			Bobot menunjukkan seberapa kuat kata ini membuat saran menjadi Tunda dulu. Makin tinggi
			bobotnya, makin hati-hati saran untuk anggota.
		</p>
		<form method="post" action="?/update" use:enhance={submit('update')}>
			<input type="hidden" name="id" value={editing.id} />
			<input type="hidden" name="phrase" value={editing.phrase} />
			<WeightChoice
				id="e"
				weight={editing.weight}
				learned={editing.badHits + editing.otherHits > 0}
				bind:mode={editMode}
				override={editValues.override}
				error={editErrors.weight_override}
			/>
			<fieldset class="field">
				<legend class="label">Pakai kata ini saat cek?</legend>
				<label class="check">
					<input type="checkbox" name="is_active" checked={editValues.isActive} />
					Ya, cari kata ini di setiap lowongan
				</label>
				<p class="help">
					Hapus centang untuk mematikan kata ini, misalnya kalau kata ini juga sering muncul di
					lowongan yang wajar. Kata tidak dihapus dan bisa dinyalakan lagi.
				</p>
			</fieldset>
			{#if editFailed}<p class="field__error">{editFailed}</p>{/if}
			<div class="row">
				<button class="btn ghost" type="button" onclick={() => editDialog?.close()}>Batal</button>
				<button class="btn" type="submit" aria-busy={busy === 'update' ? 'true' : undefined}>
					Simpan perubahan
				</button>
			</div>
		</form>
	{/if}
</dialog>

<dialog id="add" bind:this={addDialog} aria-labelledby="add-title">
	<h2 id="add-title">Tambah kata</h2>
	<p class="help">
		Bobot awalnya mengikuti tingkat bahaya yang kamu pilih. Begitu ada laporan yang memuat kata ini,
		bobotnya diperbarui otomatis.
	</p>
	<form method="post" action="?/create" use:enhance={submit('create')}>
		<div class="field">
			<label for="a-kata">Kata</label>
			<p class="field__error" id="a-kata-error">{addErrors?.phrase ?? ''}</p>
			<input
				class="input"
				id="a-kata"
				name="phrase"
				maxlength="120"
				autocomplete="off"
				placeholder="contoh: biaya pelatihan"
				value={addValues?.phrase ?? ''}
				aria-invalid={addErrors?.phrase ? 'true' : undefined}
				aria-describedby="a-kata-error a-kata-help"
			/>
			<p class="help" id="a-kata-help">
				Boleh bahasa Indonesia atau Inggris. Kata dicocokkan utuh, jadi deposit tidak ikut cocok
				dengan deposited.
			</p>
		</div>
		<div class="field">
			<label for="a-pola">Jenis tanda bahaya</label>
			<p class="field__error" id="a-pola-error">{addErrors?.pattern ?? ''}</p>
			<select
				class="input"
				id="a-pola"
				name="pattern"
				value={addValues?.pattern ?? ''}
				aria-invalid={addErrors?.pattern ? 'true' : undefined}
				aria-describedby="a-pola-error"
			>
				<option value="">Pilih jenis</option>
				{#each PATTERNS as p (p.value)}<option value={p.value}>{p.label}</option>{/each}
			</select>
		</div>
		<fieldset class="field" aria-describedby="a-weight-error">
			<legend class="label">Tingkat bahaya</legend>
			<p class="field__error" id="a-weight-error">{addErrors?.weight ?? ''}</p>
			<div class="choices">
				{#each SEVERITIES as s (s.weight)}
					<label class="choice">
						<input
							type="radio"
							name="weight"
							value={String(s.weight)}
							checked={addValues?.weight === String(s.weight)}
						/>
						<span><b>{s.label}</b><small>{s.help}</small></span>
					</label>
				{/each}
			</div>
		</fieldset>
		<div class="field">
			<label for="a-sumber">Catatan sumber <span class="help">(tidak wajib)</span></label>
			<p class="field__error" id="a-sumber-error">{addErrors?.source ?? ''}</p>
			<input
				class="input"
				id="a-sumber"
				name="source"
				maxlength="200"
				autocomplete="off"
				placeholder="contoh: laporan 27 Nov 2026"
				value={addValues?.source ?? ''}
				aria-invalid={addErrors?.source ? 'true' : undefined}
				aria-describedby="a-sumber-error"
			/>
		</div>
		{#if addFailed}<p class="field__error">{addFailed}</p>{/if}
		<div class="row">
			<button class="btn ghost" type="button" onclick={() => addDialog?.close()}>Batal</button>
			<button class="btn" type="submit" aria-busy={busy === 'create' ? 'true' : undefined}>
				Tambah kata
			</button>
		</div>
	</form>
</dialog>
