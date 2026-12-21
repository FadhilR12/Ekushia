<script lang="ts">
	let { onAbout }: { onAbout: () => void } = $props();
</script>

<footer class="border-t border-line">
	<div
		class="mx-auto flex w-full max-w-[1080px] flex-wrap items-center justify-between gap-x-4 gap-y-2 py-1.5 pr-16 pl-4 min-[1200px]:pr-4 text-[0.72rem] text-faint"
	>
		<span>© 2026 Ekushia, Komunitas IDNRemote</span>
		<button
			type="button"
			class="group min-h-11 cursor-pointer text-[0.72rem] text-muted hover:text-ink"
			onclick={onAbout}
		>
			<span class="u-draw">Tentang &amp; hak jawab</span>
		</button>
	</div>
</footer>
