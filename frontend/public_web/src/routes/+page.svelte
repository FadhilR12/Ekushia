<script lang="ts">
	import type { SubmitFunction } from '@sveltejs/kit';
	import { tick, untrack } from 'svelte';
	import type { CheckResult } from '$lib/api/check';
	import CheckForm from '$lib/components/check_form.svelte';
	import CheckingPanel, { MIN_CHECKING_MS } from '$lib/components/checking_panel.svelte';
	import ResultPanel from '$lib/components/result_panel.svelte';
	import type { PageProps } from './$types';

	let { form }: PageProps = $props();

	type View = 'home' | 'checking' | 'result';

	// Without JavaScript the form posts and the page renders the action's
	// answer; with it, the views switch in place.
	const initial = untrack(() => form);
	let view = $state<View>(initial && 'result' in initial && initial.result ? 'result' : 'home');
	let result = $state<CheckResult | null>(
		initial && 'result' in initial ? (initial.result ?? null) : null
	);
	let input = $state(initial?.input ?? '');
	let error = $state(initial && 'error' in initial ? (initial.error ?? '') : '');
	let checkingInput = $state('');

	const MSG_EMPTY = 'Tempel dulu link atau teks lowongannya.';
	const MSG_FAILED = 'Pengecekan sedang bermasalah. Coba lagi sebentar lagi.';

	const sleep = (ms: number) => new Promise((r) => setTimeout(r, ms));

	// clear the error once the reader changes the text
	let lastInput = untrack(() => input);
	$effect(() => {
		if (input === lastInput) return;
		lastInput = input;
		if (input.trim()) error = '';
	});

	const submit: SubmitFunction = ({ formData, cancel }) => {
		const text = String(formData.get('input') ?? '').trim();
		if (!text) {
			error = MSG_EMPTY;
			cancel();
			document.getElementById('input')?.focus();
			return;
		}
		error = '';
		checkingInput = text;
		view = 'checking';
		window.scrollTo({ top: 0 });
		const started = Date.now();

		return async ({ result: res }) => {
			await sleep(Math.max(0, MIN_CHECKING_MS - (Date.now() - started)));
			if (res.type === 'success' && res.data?.result) {
				result = res.data.result as CheckResult;
				view = 'result';
				return;
			}
			error =
				res.type === 'failure' && typeof res.data?.error === 'string' ? res.data.error : MSG_FAILED;
			view = 'home';
		};
	};

	async function again() {
		input = '';
		result = null;
		view = 'home';
		await tick();
		document.getElementById('input')?.focus();
	}
</script>

<svelte:head>
	<title>Ekushia: cek lowongan kerja remote sebelum melamar</title>
	<meta
		name="description"
		content="Tempel link, teks lowongan, atau pesan recruiter. Ekushia memberi saran langkah berikutnya dari tanda bahaya dan pengalaman anggota komunitas IDNRemote."
	/>
	<meta property="og:title" content="Ekushia: cek lowongan kerja remote sebelum melamar" />
	<meta
		property="og:description"
		content="Tempel link atau pesan recruiter, dapatkan saran langkah berikutnya dari pengalaman anggota IDNRemote."
	/>
	<meta property="og:type" content="website" />
	<meta property="og:url" content="https://ekushia.fadhilr.com/" />
	<meta property="og:site_name" content="Ekushia" />
	<meta property="og:locale" content="id_ID" />
	<meta property="og:image" content="https://ekushia.fadhilr.com/og-image.png" />
	<meta property="og:image:width" content="1200" />
	<meta property="og:image:height" content="630" />
	<meta property="og:image:alt" content="Ekushia: cek lowongan kerja remote sebelum melamar" />
	<meta name="twitter:card" content="summary_large_image" />
	<meta name="twitter:image" content="https://ekushia.fadhilr.com/og-image.png" />
</svelte:head>

{#if view === 'checking'}
	<CheckingPanel input={checkingInput} />
{:else if view === 'result' && result}
	<ResultPanel {result} onAgain={again} />
{:else}
	<CheckForm bind:value={input} {error} onsubmit={submit} />
{/if}
