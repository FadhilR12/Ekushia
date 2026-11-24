<script lang="ts">
	let { open = $bindable(false) }: { open: boolean } = $props();

	let dialog: HTMLDialogElement;

	$effect(() => {
		if (open && !dialog.open) dialog.showModal();
		if (!open && dialog.open) dialog.close();
	});
</script>

<dialog
	bind:this={dialog}
	onclose={() => (open = false)}
	class="m-auto w-[calc(100%-32px)] max-w-[480px] rounded-2xl border border-line-strong bg-panel p-6 text-ink backdrop:bg-black/60 backdrop:backdrop-blur-[3px]"
>
	<h2 class="mb-3 font-display text-[1.2rem] font-semibold">Tentang Ekushia</h2>
	<div class="space-y-3 text-[0.82rem] text-muted">
		<p>
			Ekushia membantu kamu memutuskan seberapa hati-hati kamu perlu sebelum melanjutkan sebuah
			lowongan atau pesan dari recruiter. Sarannya disusun dari tanda bahaya yang sering muncul dan
			pengalaman anggota komunitas IDNRemote.
		</p>
		<p>
			Hasilnya adalah <b class="font-semibold text-ink">saran untuk kamu</b>, bukan penilaian
			terhadap perusahaan mana pun. Teks yang kamu cek tidak kami simpan.
		</p>
		<p>
			<b class="font-semibold text-ink">Hak jawab:</b> perusahaan bisa mengirim email ke tim kami untuk
			mengoreksi atau menyanggah. Kami membalas dalam 7 hari.
		</p>
	</div>
	<form method="dialog">
		<button
			class="mt-5 min-h-11 cursor-pointer rounded-full border border-line-strong px-5 text-[0.8rem] transition hover:-translate-y-px hover:border-ink active:scale-[0.97]"
		>
			Tutup
		</button>
	</form>
</dialog>
