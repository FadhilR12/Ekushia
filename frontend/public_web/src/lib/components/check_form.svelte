<script lang="ts">
	import { resolve } from '$app/paths';
	import { enhance } from '$app/forms';
	import type { SubmitFunction } from '@sveltejs/kit';
	import { onMount } from 'svelte';

	let {
		value = $bindable(''),
		error = '',
		onsubmit
	}: {
		value: string;
		error: string;
		onsubmit: SubmitFunction;
	} = $props();

	const examples = [
		{ label: 'outlier.ai/experts', text: 'https://outlier.ai/experts' },
		{
			label: 'Pesan “pay a registration fee…”',
			text: 'Congratulations, you have been shortlisted! To proceed, please pay a registration fee of $25 and contact our HR manager on Telegram.'
		},
		{
			label: 'Teks lowongan biasa',
			text: 'We are hiring a Remote Frontend Engineer (Svelte). Full-time, async-first team across APAC.'
		}
	];

	let form: HTMLFormElement;
	let textarea: HTMLTextAreaElement;
	let oneLineHeight = 0;
	let multiline = $state(false);
	let narrow = $state(false);

	// grows with the text up to six lines; the pill turns into a rounded box
	// once the text wraps
	function autoGrow() {
		if (!textarea) return;
		textarea.style.height = 'auto';
		const max = parseFloat(getComputedStyle(textarea).maxHeight);
		textarea.style.height = Math.min(textarea.scrollHeight, max) + 'px';
		multiline = oneLineHeight > 0 && textarea.scrollHeight > oneLineHeight + 4;
	}

	onMount(() => {
		const v = textarea.value;
		textarea.value = '';
		oneLineHeight = textarea.scrollHeight;
		textarea.value = v;
		autoGrow();

		const mq = matchMedia('(max-width: 560px)');
		narrow = mq.matches;
		const onChange = () => (narrow = mq.matches);
		mq.addEventListener('change', onChange);
		return () => mq.removeEventListener('change', onChange);
	});

	$effect(() => {
		void value;
		autoGrow();
	});

	function onkeydown(e: KeyboardEvent) {
		if (e.key === 'Enter' && !e.shiftKey && !e.isComposing) {
			e.preventDefault();
			form.requestSubmit();
		}
	}

	function useExample(text: string) {
		value = text;
		textarea.focus();
	}
</script>

<section class="enter text-center">
	<h1
		class="mx-auto max-w-[16ch] font-display text-[clamp(2.2rem,6.4vw,3.9rem)] leading-[1.02] font-semibold tracking-[-0.035em] text-balance"
	>
		Cek dulu sebelum melamar kerja remote
	</h1>
	<label for="input" class="mt-4 mb-8 block text-[0.9rem] text-muted">
		Tempel link atau pesan recruiter yang kamu terima. Kami beri saran langkah berikutnya.
	</label>

	{#if error}
		<p
			role="status"
			class="err-icon mx-auto -mt-4 mb-2.5 flex max-w-[640px] animate-err-in items-start gap-2 pl-4.5 text-left text-[0.8rem] leading-[1.45] text-error"
		>
			{error}
		</p>
	{/if}
	<form
		bind:this={form}
		method="POST"
		action="?/check"
		use:enhance={onsubmit}
		autocomplete="off"
		class={[
			'mx-auto flex max-w-[640px] items-center gap-2 border py-1.5 pr-1.5 pl-[1.1rem] text-left transition focus-within:bg-panel-2 focus-within:shadow-[0_4px_26px_rgba(0,0,0,0.5)] hover:bg-panel-2 hover:shadow-[0_4px_22px_rgba(0,0,0,0.45)] max-[560px]:pl-3.5',
			multiline ? 'rounded-[1.25rem]' : 'rounded-[1.6rem]',
			error
				? 'border-error/75 bg-error/[0.04]'
				: 'border-line-strong bg-panel focus-within:border-accent-strong'
		]}
	>
		<svg
			class="size-[18px] flex-none text-faint"
			viewBox="0 0 24 24"
			fill="none"
			stroke="currentColor"
			stroke-width="2"
			stroke-linecap="round"
			aria-hidden="true"
		>
			<circle cx="11" cy="11" r="7" /><path d="m20 20-3.5-3.5" />
		</svg>
		<textarea
			bind:this={textarea}
			bind:value
			{onkeydown}
			id="input"
			name="input"
			rows="1"
			spellcheck="false"
			maxlength="5000"
			placeholder={narrow
				? 'Tempel link atau teks…'
				: 'Tempel link, teks lowongan, atau pesan recruiter…'}
			class="h-[calc(1.5em+1.24rem)] max-h-[calc(6*1.5em+1.24rem)] min-h-11 min-w-0 flex-1 resize-none overflow-y-auto border-0 bg-transparent py-[0.62rem] text-[0.95rem] leading-normal text-ink outline-none placeholder:text-faint focus-visible:outline-none"
		></textarea>
		<button
			type="submit"
			class="min-h-11 flex-none cursor-pointer rounded-full bg-accent-strong px-[1.35rem] text-[0.88rem] font-semibold text-on-accent transition hover:-translate-y-px hover:bg-accent-hover hover:shadow-[0_6px_18px_rgba(182,216,168,0.18)] active:translate-y-0 active:scale-[0.96] active:shadow-none max-[560px]:px-4"
		>
			Cek
		</button>
	</form>
	<p class="mx-auto mt-3 text-[0.74rem] text-faint max-[560px]:hidden">
		<kbd class="rounded border border-line px-1 font-mono">Enter</kbd> untuk cek,
		<kbd class="rounded border border-line px-1 font-mono">Shift</kbd>+<kbd
			class="rounded border border-line px-1 font-mono"
		>
			Enter
		</kbd> baris baru
	</p>

	<div class="mx-auto mt-7 flex max-w-[640px] flex-wrap justify-center gap-2" aria-label="Contoh">
		{#each examples as ex (ex.label)}
			<button
				type="button"
				class="min-h-11 cursor-pointer rounded-full border border-line px-4 text-[0.75rem] text-muted transition hover:-translate-y-0.5 hover:border-line-strong hover:text-ink active:scale-[0.97]"
				onclick={() => useExample(ex.text)}
			>
				{ex.label}
			</button>
		{/each}
	</div>

	<a
		href={resolve('/lapor')}
		class="group mt-6 inline-block py-3 text-[0.8rem] text-muted no-underline"
	>
		Pernah mengalaminya sendiri? <span class="u-draw text-accent-strong">
			Ceritakan pengalamanmu
		</span>
	</a>
</section>
