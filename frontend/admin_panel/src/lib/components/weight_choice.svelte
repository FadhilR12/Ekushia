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
						Dihitung ulang setiap jam dari laporan anggota. Pilihan ini yang disarankan.
					{:else}
						Belum ada laporan yang memuat kata ini, jadi masih bobot awal. Angkanya berubah sendiri
						begitu laporan masuk.
					{/if}
				</small>
			</span>
		</label>
		<label class="choice">
			<input type="radio" name="mode" value="manual" bind:group={mode} />
			<span>
				<b>Atur sendiri</b>
				<small>
					Pakai kalau kamu yakin hitungan otomatis kurang tepat. Angkamu tidak berubah sendiri
					sampai kamu kembali ke otomatis.
				</small>
			</span>
		</label>
	</div>
</fieldset>
{#if mode === 'manual'}
	<div class="field">
		<label for="{id}-bobot">Bobot pilihanmu, dari 0,1 sampai 3</label>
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
			<li><b>1</b> belum tentu tanda bahaya</li>
			<li><b>2</b> tanda bahaya; bersama tanda lain bisa jadi Tunda dulu</li>
			<li><b>3</b> cukup sendirian untuk Tunda dulu</li>
		</ul>
	</div>
{/if}
