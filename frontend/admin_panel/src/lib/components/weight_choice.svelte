<script lang="ts">
	import { fmtWeight } from '$lib/labels';

	// How a phrase is weighed in a check: the weight learned from the reports,
	// or a number the team picks. Used by the edit and the review dialogs.
	let {
		id,
		weight,
		learned,
		mode = $bindable(),
		override,
		error
	}: {
		// prefix of the field ids, unique per dialog
		id: string;
		weight: number;
		learned: boolean;
		mode: 'auto' | 'manual';
		override: string;
		error?: string;
	} = $props();
</script>

<fieldset class="field">
	<legend class="label">Bobot yang dipakai saat cek</legend>
	<div class="choices">
		<label class="choice">
			<input type="radio" name="mode" value="auto" bind:group={mode} />
			<span>
				<b>Otomatis dari laporan, sekarang {fmtWeight(weight)}</b>
				<small>
					{#if learned}
						Diperbarui setiap jam dari laporan anggota. Ini pilihan yang disarankan.
					{:else}
						Belum ada laporan yang memuat kata ini, jadi angkanya masih bobot awal. Angkanya akan
						berubah sendiri begitu ada laporan.
					{/if}
				</small>
			</span>
		</label>
		<label class="choice">
			<input type="radio" name="mode" value="manual" bind:group={mode} />
			<span>
				<b>Atur sendiri</b>
				<small>
					Pilih ini kalau kamu yakin angka otomatis kurang tepat. Angka yang kamu isi tetap dipakai
					sampai kamu kembali ke otomatis.
				</small>
			</span>
		</label>
	</div>
</fieldset>
{#if mode === 'manual'}
	<div class="field">
		<label for="{id}-bobot">Isi bobot, dari 0,1 sampai 3</label>
		<p class="field__error" id="{id}-bobot-error">{error ?? ''}</p>
		<input
			class="input"
			id="{id}-bobot"
			name="weight_override"
			inputmode="decimal"
			autocomplete="off"
			placeholder="contoh: 2,5"
			value={override}
			aria-invalid={error ? 'true' : undefined}
			aria-describedby="{id}-bobot-error {id}-bobot-guide"
		/>
		<ul class="weight-guide" id="{id}-bobot-guide">
			<li><b>1</b> = belum tentu berbahaya</li>
			<li><b>2</b> = berbahaya, jadi Tunda dulu kalau ada tanda lain</li>
			<li><b>3</b> = sangat berbahaya, sendirian sudah Tunda dulu</li>
		</ul>
	</div>
{/if}
