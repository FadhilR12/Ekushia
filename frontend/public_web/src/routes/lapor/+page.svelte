<script lang="ts">
	import { resolve } from '$app/paths';
	import { enhance } from '$app/forms';
	import type { SubmitFunction } from '@sveltejs/kit';
	import { tick, untrack } from 'svelte';
	import PatternSelect from '$lib/components/pattern_select.svelte';
	import {
		FIELD_ORDER,
		MAX,
		emptyValues,
		errorCount,
		validate,
		type FieldErrors,
		type ReportValues
	} from '$lib/report/form';
	import { MSG_NOT_SENT } from '$lib/api/report';
	import type { PageProps } from './$types';

	let { form }: PageProps = $props();

	// Without JavaScript the form posts and the page renders the action's
	// answer; with it, the views switch in place.
	const initial = untrack(() => form);
	let sent = $state(!!(initial && 'sent' in initial && initial.sent));
	let values = $state<ReportValues>(
		initial && 'values' in initial && initial.values ? initial.values : emptyValues()
	);
	let errors = $state<FieldErrors>(
		initial && 'errors' in initial && initial.errors ? initial.errors : {}
	);
	const initialStatus =
		initial && 'errors' in initial
			? initial.message || statusOnSubmit(errorCount(initial.errors ?? {}))
			: '';
	let status = $state(initialStatus);
	let statusIsError = $state(!!initialStatus);
	// errors show on submit, then clear on their own as each field is fixed;
	// no new error appears while typing
	let tried = $state(!!initialStatus);
	let busy = $state(false);

	const fmt = (n: number) => n.toLocaleString('id-ID');

	function statusOnSubmit(n: number) {
		return n === 1
			? 'Ada 1 isian yang belum lengkap. Lihat tanda merah di atas.'
			: `Ada ${n} isian yang belum lengkap. Lihat tanda merah di atas.`;
	}

	// the fields the form checks itself; the API Server's other errors stay
	// until the next submit
	const RULE_FIELDS = new Set(Object.keys(validate(emptyValues())).concat('other_flag'));

	$effect(() => {
		const now = validate(values);
		untrack(() => {
			if (!tried) return;
			const kept: FieldErrors = {};
			for (const k of FIELD_ORDER) {
				const msg = RULE_FIELDS.has(k) ? errors[k] && now[k] : errors[k];
				if (msg) kept[k] = msg;
			}
			const before = errorCount(errors);
			const left = errorCount(kept);
			errors = kept;
			if (left === before) return;
			status = !left
				? ''
				: left === 1
					? 'Masih ada 1 isian yang perlu dilengkapi.'
					: `Masih ada ${left} isian yang perlu dilengkapi.`;
		});
	});

	async function focusFirstError(e: FieldErrors) {
		await tick();
		const first = FIELD_ORDER.find((k) => e[k]);
		if (!first) return;
		const el =
			first === 'outcome'
				? document.querySelector<HTMLInputElement>('input[name=outcome]')
				: first === 'patterns'
					? document.querySelector<HTMLElement>('#patterns summary')
					: document.getElementById(first);
		el?.focus({ preventScroll: true });
		el?.closest('[data-field]')?.scrollIntoView({ behavior: 'smooth', block: 'center' });
	}

	const submit: SubmitFunction = ({ formData, cancel }) => {
		if (formData.get('website')) {
			cancel();
			return;
		}
		tried = true;
		const found = validate(values);
		errors = found;
		const n = errorCount(found);
		if (n) {
			cancel();
			statusIsError = true;
			status = statusOnSubmit(n);
			focusFirstError(found);
			return;
		}

		busy = true;
		statusIsError = false;
		status = '';
		const slow = setTimeout(() => (status = 'Mengirim…'), 300);

		return async ({ result }) => {
			clearTimeout(slow);
			busy = false;
			if (result.type === 'success' && result.data?.sent) {
				sent = true;
				status = '';
				window.scrollTo({ top: 0 });
				await tick();
				document.getElementById('sent')?.focus({ preventScroll: true });
				return;
			}
			const data = result.type === 'failure' ? result.data : undefined;
			const fieldErrors = (data?.errors ?? {}) as FieldErrors;
			errors = fieldErrors;
			statusIsError = true;
			status = typeof data?.message === 'string' && data.message ? data.message : MSG_NOT_SENT;
			if (errorCount(fieldErrors)) focusFirstError(fieldErrors);
		};
	};

	async function again(e: MouseEvent) {
		e.preventDefault();
		values = emptyValues();
		errors = {};
		status = '';
		tried = false;
		sent = false;
		window.scrollTo({ top: 0 });
		await tick();
		document.getElementById('platform_name')?.focus();
	}

	async function focusOther() {
		await tick();
		document.getElementById('other_flag')?.focus();
	}

	const outcomes = [
		{ value: 'paid', label: 'Saya menerima bayaran' },
		{ value: 'not_paid', label: 'Saya tidak menerima bayaran' },
		{ value: 'in_process', label: 'Prosesnya masih berjalan' },
		{ value: 'stopped', label: 'Saya berhenti di tengah jalan' }
	] as const;

	const legend =
		'mb-[1.4rem] flex w-full items-baseline gap-3 p-0 font-display text-[1.15rem] font-semibold tracking-[-0.01em]';
	const num = 'font-mono text-[0.72rem] font-medium tracking-[0.1em] text-faint';
	const label = 'text-[14px] font-medium text-ink';
	const opt = 'font-normal text-faint';
	const input =
		'w-full min-h-12 rounded-xl border border-line-strong bg-panel px-[0.95rem] py-[0.7rem] text-base leading-normal text-ink transition placeholder:text-faint hover:border-ink/35 focus-visible:border-accent-strong focus-visible:bg-panel-2 focus-visible:outline-none aria-invalid:border-error/70 aria-invalid:bg-error/[0.04] aria-invalid:focus-visible:border-error';
	const textarea = `${input} min-h-[132px] resize-y`;
	const fieldError =
		'err-icon flex animate-err-in items-start gap-[0.45rem] text-[0.8rem] leading-[1.45] text-error';
	const count = '-mt-[0.2rem] justify-self-end text-[0.72rem] text-faint';
	const btn =
		'inline-flex min-h-12 cursor-pointer items-center justify-center rounded-full px-[1.6rem] text-[0.9rem] font-semibold no-underline transition active:translate-y-0 active:scale-[0.96] active:shadow-none';
	const btnSolid = `${btn} bg-accent-strong text-on-accent hover:-translate-y-px hover:bg-accent-hover hover:shadow-[0_6px_18px_rgba(182,216,168,0.18)]`;
	const btnGhost = `${btn} border border-line-strong bg-transparent text-ink hover:border-ink`;
</script>

<svelte:head>
	<title>Ekushia: ceritakan pengalamanmu</title>
	<meta name="robots" content="noindex" />
</svelte:head>

{#if sent}
	<section
		id="sent"
		tabindex="-1"
		aria-live="polite"
		class="enter mx-auto max-w-[560px] pt-[6vh] text-center outline-none"
	>
		<div
			class="mx-auto mb-[1.6rem] grid size-16 place-items-center rounded-full border border-accent-strong/40 bg-[radial-gradient(circle,rgba(143,188,143,0.16),transparent_70%)] text-accent-strong"
			aria-hidden="true"
		>
			<svg
				class="size-[26px]"
				viewBox="0 0 24 24"
				fill="none"
				stroke="currentColor"
				stroke-width="2"
				stroke-linecap="round"
				stroke-linejoin="round"
			>
				<path class="draw" d="M5 12.5l4.5 4.5L19 7.5" />
			</svg>
		</div>
		<h1
			class="font-display text-[clamp(1.8rem,4.6vw,2.6rem)] leading-[1.1] font-semibold tracking-[-0.03em] text-balance"
		>
			Terima kasih, ceritamu sudah kami terima
		</h1>
		<p class="mx-auto mt-4 max-w-[46ch] text-[0.9rem] text-muted">
			Ceritamu membantu anggota lain lebih waspada. Kami tidak menampilkannya ke publik.
		</p>
		<div class="mt-8 flex flex-wrap justify-center gap-3">
			<a href={resolve('/')} class="{btnSolid} max-[640px]:w-full">Cek lowongan lain</a>
			<a href={resolve('/lapor')} class="{btnGhost} max-[640px]:w-full" onclick={again}>
				Ceritakan pengalaman lain
			</a>
		</div>
	</section>
{:else}
	<section class="enter mx-auto w-full max-w-[640px]">
		<a
			href={resolve('/')}
			class="mb-[0.6rem] inline-flex min-h-11 items-center text-[0.8rem] text-muted no-underline hover:text-ink"
		>
			<span class="u-draw">Kembali ke cek lowongan</span>
		</a>
		<h1
			class="font-display text-[clamp(2rem,5.2vw,3rem)] leading-[1.05] font-semibold tracking-[-0.03em] text-balance"
		>
			Ceritakan pengalamanmu dengan sebuah lowongan
		</h1>
		<p class="mt-4 max-w-[56ch] text-[0.9rem] text-muted">
			Pernah melamar, dites, atau dihubungi recruiter? Ceritamu membantu Ekushia memberi saran yang
			lebih tepat ke anggota lain.
		</p>
		<p
			class="mt-[1.6rem] flex items-start gap-[0.7rem] rounded-xl border border-line px-4 py-[0.9rem] text-[0.8rem] text-muted"
		>
			<svg
				class="mt-[0.1rem] size-[18px] flex-none text-accent-strong"
				viewBox="0 0 24 24"
				fill="none"
				stroke="currentColor"
				stroke-width="1.8"
				stroke-linecap="round"
				stroke-linejoin="round"
				aria-hidden="true"
			>
				<rect x="4" y="10" width="16" height="11" rx="2" /><path d="M8 10V7a4 4 0 0 1 8 0v3" />
			</svg>
			<span>
				<b class="font-medium text-ink">Ceritamu tidak ditampilkan ke publik.</b> Hanya tim IDNRemote
				yang membacanya. Tidak perlu daftar atau login.
			</span>
		</p>

		<form
			method="POST"
			action="?/report"
			use:enhance={submit}
			novalidate
			class="mt-[2.4rem] grid gap-[2.4rem]"
		>
			<fieldset id="form-start" tabindex="-1" class="grid min-w-0 gap-[1.4rem] outline-none">
				<legend class={legend}><span class={num}>01</span>Lowongannya</legend>
				<div class="grid gap-[0.45rem]" data-field>
					<label for="platform_name" class={label}>Nama platform atau perusahaan</label>
					{#if errors.platform_name}
						<p class={fieldError} id="platform_name-error">{errors.platform_name}</p>
					{/if}
					<input
						class={input}
						id="platform_name"
						name="platform_name"
						type="text"
						autocomplete="organization"
						maxlength="80"
						placeholder="Contoh: Outlier atau Toptal"
						bind:value={values.platform_name}
						aria-invalid={errors.platform_name ? 'true' : undefined}
						aria-describedby={errors.platform_name ? 'platform_name-error' : undefined}
					/>
				</div>
				<div class="grid gap-[0.45rem]" data-field>
					<label for="link" class={label}>
						Link atau domain <span class={opt}>(tidak wajib)</span>
					</label>
					{#if errors.link}<p class={fieldError} id="link-error">{errors.link}</p>{/if}
					<input
						class={input}
						id="link"
						name="link"
						type="text"
						inputmode="url"
						autocomplete="url"
						maxlength="300"
						placeholder="outlier.ai atau link lowongannya"
						bind:value={values.link}
						aria-invalid={errors.link ? 'true' : undefined}
						aria-describedby={errors.link ? 'link-error' : undefined}
					/>
				</div>
				<div class="grid gap-[0.45rem]" data-field>
					<label for="received_text" class={label}>
						Pesan atau teks lowongan yang kamu terima <span class={opt}>(tidak wajib)</span>
					</label>
					{#if errors.received_text}
						<p class={fieldError} id="received_text-error">{errors.received_text}</p>
					{/if}
					<textarea
						class={textarea}
						id="received_text"
						name="received_text"
						maxlength={MAX.received_text}
						placeholder="Contoh: Congratulations, you have been shortlisted! To proceed, please pay a registration fee of $25…"
						bind:value={values.received_text}
						aria-invalid={errors.received_text ? 'true' : undefined}
						aria-describedby="{errors.received_text
							? 'received_text-error '
							: ''}received_text-count"></textarea>
					<span class={count} id="received_text-count">
						{fmt(values.received_text.length)} / {fmt(MAX.received_text)}
					</span>
				</div>
			</fieldset>

			<fieldset class="grid min-w-0 gap-[1.4rem]">
				<legend class={legend}><span class={num}>02</span>Apa yang terjadi</legend>
				<div class="grid gap-[0.45rem]" data-field>
					<span class={label} id="outcome-label">Bagaimana akhirnya?</span>
					{#if errors.outcome}
						<p class={fieldError} id="outcome-error">{errors.outcome}</p>
					{/if}
					<div
						role="radiogroup"
						aria-labelledby="outcome-label"
						aria-describedby={errors.outcome ? 'outcome-error' : undefined}
						aria-invalid={errors.outcome ? 'true' : undefined}
						class="grid grid-cols-2 gap-2 max-[640px]:grid-cols-1"
					>
						{#each outcomes as o (o.value)}
							<label
								class="flex min-h-12 cursor-pointer items-center gap-3 rounded-xl border border-line bg-panel px-[0.95rem] py-[0.65rem] text-[0.86rem] text-muted transition hover:-translate-y-px hover:border-line-strong hover:text-ink has-checked:border-accent-strong/50 has-checked:bg-panel-2 has-checked:text-ink"
							>
								<input
									class="tick"
									type="radio"
									name="outcome"
									value={o.value}
									bind:group={values.outcome}
								/>
								{o.label}
							</label>
						{/each}
					</div>
				</div>
				<div class="grid gap-[0.45rem]" data-field id="patterns">
					<span class={label} id="patterns-label">
						Apa saja yang kamu alami? <span class={opt}>(pilih yang sesuai)</span>
					</span>
					{#if errors.patterns}<p class={fieldError}>{errors.patterns}</p>{/if}
					<PatternSelect
						bind:selected={values.patterns}
						bind:other={values.other}
						labelledby="patterns-label"
						onother={focusOther}
					/>
				</div>
				{#if values.other}
					<div class="grid animate-err-in gap-[0.45rem]" data-field id="other-field">
						<label for="other_flag" class={label}>Apa hal lain yang kamu alami?</label>
						{#if errors.other_flag}
							<p class={fieldError} id="other_flag-error">{errors.other_flag}</p>
						{/if}
						<input
							class={input}
							id="other_flag"
							name="other_flag"
							type="text"
							maxlength="200"
							placeholder="Contoh: diminta mengajak teman mendaftar sebelum dibayar"
							bind:value={values.other_flag}
							aria-invalid={errors.other_flag ? 'true' : undefined}
							aria-describedby={errors.other_flag ? 'other_flag-error' : undefined}
						/>
					</div>
				{/if}
				<div class="grid gap-[0.45rem]" data-field>
					<label for="story" class={label}>Ceritakan singkat apa yang terjadi</label>
					{#if errors.story}<p class={fieldError} id="story-error">{errors.story}</p>{/if}
					<textarea
						class={textarea}
						id="story"
						name="story"
						maxlength={MAX.story}
						placeholder="Contoh: Saya melamar lewat LinkedIn. Recruiter lalu meminta saya pindah ke Telegram dan membayar biaya pelatihan sebelum mulai…"
						bind:value={values.story}
						aria-invalid={errors.story ? 'true' : undefined}
						aria-describedby="{errors.story ? 'story-error ' : ''}story-count"></textarea>
					<span class={count} id="story-count">
						{fmt(values.story.length)} / {fmt(MAX.story)}
					</span>
				</div>
			</fieldset>

			<fieldset class="grid min-w-0 gap-[1.4rem]">
				<legend class={legend}><span class={num}>03</span>Kontak</legend>
				<div class="grid gap-[0.45rem]" data-field>
					<label for="contact" class={label}>
						WhatsApp atau email <span class={opt}>(tidak wajib)</span>
					</label>
					<p class="text-[0.76rem] text-faint" id="contact-help">
						Hanya untuk tim, kalau kami perlu bertanya. Dihapus otomatis setelah 90 hari.
					</p>
					{#if errors.contact}<p class={fieldError} id="contact-error">{errors.contact}</p>{/if}
					<input
						class={input}
						id="contact"
						name="contact"
						type="text"
						autocomplete="email"
						maxlength="120"
						placeholder="Nomor WhatsApp atau alamat email"
						bind:value={values.contact}
						aria-invalid={errors.contact ? 'true' : undefined}
						aria-describedby="contact-help{errors.contact ? ' contact-error' : ''}"
					/>
				</div>
				<div class="absolute -left-[9999px] size-px overflow-hidden" aria-hidden="true">
					<label for="website">Website</label>
					<input id="website" name="website" type="text" tabindex="-1" autocomplete="off" />
				</div>
			</fieldset>

			<div class="grid gap-[1.2rem] border-t border-line pt-[1.8rem]">
				<div class="grid gap-[0.45rem]" data-field>
					{#if errors.consent}
						<p class={fieldError} id="consent-error">{errors.consent}</p>
					{/if}
					<label
						class="flex min-h-11 cursor-pointer items-start gap-3 text-[0.84rem] leading-[1.55] text-muted transition hover:text-ink has-checked:text-ink"
					>
						<input
							class="tick mt-[0.15rem]"
							type="checkbox"
							id="consent"
							name="consent"
							bind:checked={values.consent}
							aria-invalid={errors.consent ? 'true' : undefined}
							aria-describedby={errors.consent ? 'consent-error' : undefined}
						/>
						Ini pengalaman saya sendiri dan sesuai kejadian. Saya paham cerita ini tidak ditampilkan ke
						publik dan dipakai untuk menyusun saran.
					</label>
				</div>
				<p
					role="status"
					class={status
						? statusIsError
							? 'err-icon flex items-start gap-2 rounded-xl border border-error/30 bg-error/[0.06] px-[0.9rem] py-3 text-[0.8rem] text-error'
							: 'text-[0.8rem] text-muted'
						: 'sr-only'}
				>
					{status}
				</p>
				<div class="grid justify-items-start gap-3">
					<button
						type="submit"
						class="{btnSolid} aria-busy:pointer-events-none aria-busy:opacity-60 max-[640px]:w-full"
						aria-busy={busy ? 'true' : undefined}
					>
						Kirim cerita
					</button>
				</div>
			</div>
		</form>
	</section>
{/if}

<style>
	.draw {
		stroke-dasharray: 30;
		stroke-dashoffset: 30;
		animation: draw 0.6s 0.2s ease forwards;
	}
	@keyframes draw {
		to {
			stroke-dashoffset: 0;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.draw {
			stroke-dashoffset: 0;
		}
	}
</style>
