<script lang="ts">
	import { enhance } from '$app/forms';
	import { tick } from 'svelte';
	import type { PageProps } from './$types';

	let { form }: PageProps = $props();

	let busy = $state(false);
	const errors = $derived(form?.errors ?? {});
	const emailInvalid = $derived(!!errors.email || !!form?.wrongCredentials);
	const passwordInvalid = $derived(!!errors.password);

	// after a refused submit the first marked field takes the focus
	async function focusFirstError() {
		await tick();
		document.querySelector<HTMLInputElement>('#login [aria-invalid="true"]')?.focus();
	}
</script>

<svelte:head>
	<title>Masuk, admin Ekushia</title>
</svelte:head>

<div class="login enter">
	<h1>Masuk ke admin Ekushia</h1>
	<p class="lead">Untuk tim yang membaca laporan dan mengatur bobot tanda bahaya.</p>
	<form
		id="login"
		method="post"
		novalidate
		use:enhance={() => {
			busy = true;
			return async ({ update }) => {
				await update({ reset: false });
				busy = false;
				await focusFirstError();
			};
		}}
	>
		<div class="field">
			<label for="email">Email</label>
			<p class="field__error" id="email-error">{errors.email ?? ''}</p>
			<input
				class="input"
				id="email"
				name="email"
				type="email"
				autocomplete="username"
				required
				value={form?.email ?? ''}
				aria-invalid={emailInvalid ? 'true' : undefined}
				aria-describedby="email-error"
			/>
		</div>
		<div class="field">
			<label for="password">Kata sandi</label>
			<p class="field__error" id="password-error">{errors.password ?? ''}</p>
			<input
				class="input"
				id="password"
				name="password"
				type="password"
				autocomplete="current-password"
				required
				aria-invalid={passwordInvalid ? 'true' : undefined}
				aria-describedby="password-error"
			/>
		</div>
		<button class="btn" type="submit" aria-busy={busy ? 'true' : undefined}>
			{busy ? 'Memeriksa' : 'Masuk'}
		</button>
		<p class="help">
			Akun admin dibuat oleh tim. Lupa kata sandi? Minta superuser mengaturnya ulang di dashboard
			PocketBase.
		</p>
	</form>
</div>
