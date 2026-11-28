<script lang="ts">
	import { enhance } from '$app/forms';
	import { resolve } from '$app/paths';
	import type { SubmitFunction } from '@sveltejs/kit';
	import WeightScale from '$lib/components/weight_scale.svelte';
	import { PATTERNS, SEVERITIES, fmtDateTime, fmtWeight, patternLabel } from '$lib/labels';
	import type { Keyword } from '$lib/server/data';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const f = $derived(data.filter);
	const filtered = $derived(!!(f.pattern || f.active || f.q));

	let editDialog = $state<HTMLDialogElement>();
	let addDialog = $state<HTMLDialogElement>();
	let editing = $state<Keyword | null>(null);
	let busy = $state('');

	// the errors of the dialog that was just submitted
	type Errors = Record<string, string | undefined>;
	const editErrors: Errors = $derived(
		form?.action === 'update' && 'errors' in form ? (form.errors as Errors) : {}
	);
	const editFailed = $derived(form?.action === 'update' && 'id' in form ? form.message : '');
	const addErrors: Errors = $derived(
		form?.action === 'create' && 'errors' in form ? (form.errors as Errors) : {}
	);
	const addFailed = $derived(
		form?.action === 'create' && 'values' in form && !('errors' in form) ? form.message : ''
	);
	const addValues = $derived(form?.action === 'create' && 'values' in form ? form.values : null);
	// success messages and the recompute's answer show above the table
	const pageStatus = $derived(
		form && (form.action === 'recompute' || !('values' in form || 'id' in form)) ? form.message : ''
	);

	function openEdit(k: Keyword) {
		editing = k;
		form = null;
		editDialog?.showModal();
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
			Kata yang dicari di setiap lowongan yang dicek. Bobotnya dihitung dari laporan setiap jam;
			kamu bisa mengatur bobot sendiri atau mematikan sebuah kata.
		</p>
	</div>
	<div class="actions">
		<button class="btn ghost" type="button" onclick={openAdd}>Tambah kata</button>
		<form method="post" action="?/recompute" use:enhance={submit('recompute')}>
			<button class="btn" type="submit" aria-busy={busy === 'recompute' ? 'true' : undefined}>
				{busy === 'recompute' ? 'Menghitung' : 'Hitung ulang bobot'}
			</button>
		</form>
	</div>
</div>
<p class="status" class:error={!!form && 'error' in form} role="status" aria-live="polite">
	{pageStatus ?? ''}
</p>

<form class="filters" role="search" aria-label="Saring tanda bahaya" data-sveltekit-keepfocus>
	<div class="field">
		<label for="f-pola">Pola</label>
		<select class="input" id="f-pola" name="pola" value={f.pattern}>
			<option value="">Semua pola</option>
			{#each PATTERNS as p (p.value)}<option value={p.value}>{p.label}</option>{/each}
		</select>
	</div>
	<div class="field">
		<label for="f-aktif">Status</label>
		<select class="input" id="f-aktif" name="aktif" value={f.active}>
			<option value="">Semua</option>
			<option value="1">Aktif</option>
			<option value="0">Tidak aktif</option>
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
			placeholder="Cari kata"
			value={f.q}
		/>
	</div>
	<button class="btn ghost" type="submit">Saring kata</button>
</form>

<div class="legend">
	<span><i class="k-learned"></i>Bobot dari laporan</span>
	<span><i class="k-set"></i>Bobot yang diatur tim, ini yang dipakai</span>
	<span><i class="k-zone"></i>Di bawah 0,9 sebuah kata sendirian masih bisa Boleh lanjut</span>
	<span><i class="k-cap"></i>Bobot 3 cukup sendirian untuk Tunda dulu</span>
</div>

{#if data.keywords.length}
	<table class="data-table">
		<caption class="sr-only">
			Kata tanda bahaya. Bertanda berarti laporan tidak dibayar atau dengan tanda bahaya yang
			dicentang.
		</caption>
		<thead>
			<tr>
				<th scope="col">Kata</th>
				<th scope="col">Pola</th>
				<th scope="col" class="num">Bertanda</th>
				<th scope="col" class="num">Lainnya</th>
				<th scope="col">Bobot</th>
				<th scope="col"><span class="sr-only">Ubah</span></th>
			</tr>
		</thead>
		<tbody>
			{#each data.keywords as k (k.id)}
				<tr class:is-off={!k.isActive}>
					<td class="lead-cell">
						<span class="phrase">{k.phrase}</span>
						{#if !k.isActive}<span class="tag off">Tidak aktif</span>{/if}
					</td>
					<td data-label="Pola" class="muted">{patternLabel(k.pattern)}</td>
					<td data-label="Bertanda" class="num">{k.badHits}</td>
					<td data-label="Lainnya" class="num">{k.otherHits}</td>
					<td data-label="Bobot"><WeightScale {k} /></td>
					<td class="action-cell">
						<button class="row-btn" type="button" onclick={() => openEdit(k)}>Ubah bobot</button>
					</td>
				</tr>
			{/each}
		</tbody>
	</table>
{:else if filtered}
	<p class="aside-note">
		Tidak ada kata dengan filter ini. <a class="link" href={resolve('/tanda-bahaya')}>
			Hapus filter
		</a> untuk melihat semua.
	</p>
{:else}
	<p class="aside-note">Belum ada kata. Tambah kata pertama, atau jalankan seed di API Server.</p>
{/if}
<p class="aside-note">
	Bertanda: laporan tidak dibayar, atau dengan tanda bahaya yang dicentang. Hanya laporan yang
	dihitung, satu laporan per pelapor per platform.
	{#if data.weightsAt}Terakhir dihitung {fmtDateTime(data.weightsAt)}.{/if}
</p>

<dialog id="edit" bind:this={editDialog} aria-labelledby="edit-title">
	{#if editing}
		{@const v =
			form?.action === 'update' && 'values' in form && form.values
				? form.values
				: {
						override: editing.override ? fmtWeight(editing.override) : '',
						isActive: editing.isActive
					}}
		<h2 id="edit-title">Ubah bobot</h2>
		<p class="help">
			Kata <b class="phrase">{editing.phrase}</b>, bobot dari laporan {fmtWeight(editing.weight)}.
		</p>
		<form method="post" action="?/update" use:enhance={submit('update')}>
			<input type="hidden" name="id" value={editing.id} />
			<div class="field">
				<label for="e-bobot">Bobot yang dipakai</label>
				<p class="field__error" id="e-bobot-error">{editErrors?.weight_override ?? ''}</p>
				<input
					class="input"
					id="e-bobot"
					name="weight_override"
					inputmode="decimal"
					autocomplete="off"
					placeholder="Dari laporan"
					value={v.override}
					aria-invalid={editErrors?.weight_override ? 'true' : undefined}
					aria-describedby="e-bobot-error e-bobot-help"
				/>
				<p class="help" id="e-bobot-help">
					Antara 0,1 dan 3. Kosongkan untuk kembali memakai bobot dari laporan.
				</p>
			</div>
			<label class="check">
				<input type="checkbox" name="is_active" checked={v.isActive} /> Aktif, dicari saat memeriksa lowongan
			</label>
			{#if editFailed}<p class="field__error">{editFailed}</p>{/if}
			<div class="row">
				<button class="btn ghost" type="button" onclick={() => editDialog?.close()}>Batal</button>
				<button class="btn" type="submit" aria-busy={busy === 'update' ? 'true' : undefined}>
					Simpan bobot
				</button>
			</div>
		</form>
	{/if}
</dialog>

<dialog id="add" bind:this={addDialog} aria-labelledby="add-title">
	<h2 id="add-title">Tambah kata</h2>
	<p class="help">
		Bobot awalnya mengikuti tingkat bahaya yang kamu pilih, lalu diganti hitungan dari laporan
		begitu ada laporan yang memuat kata ini.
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
				Bahasa Indonesia atau Inggris. Dicocokkan per kata, jadi deposit tidak cocok dengan
				deposited.
			</p>
		</div>
		<div class="field">
			<label for="a-pola">Pola</label>
			<p class="field__error" id="a-pola-error">{addErrors?.pattern ?? ''}</p>
			<select
				class="input"
				id="a-pola"
				name="pattern"
				value={addValues?.pattern ?? ''}
				aria-invalid={addErrors?.pattern ? 'true' : undefined}
				aria-describedby="a-pola-error"
			>
				<option value="">Pilih pola</option>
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
			<label for="a-sumber">Sumber <span class="help">(boleh kosong)</span></label>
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
