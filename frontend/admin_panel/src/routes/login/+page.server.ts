import { error, fail, redirect } from '@sveltejs/kit';
import { login } from '$lib/server/auth';
import type { Actions } from './$types';

export const actions: Actions = {
	default: async ({ request, locals, cookies, url }) => {
		const data = await request.formData();
		const email = String(data.get('email') ?? '').trim();
		const password = String(data.get('password') ?? '');

		const res = await login(locals.pb, cookies, url, { email, password });
		if (res.ok) redirect(303, '/');
		if ('unreachable' in res) {
			error(503, 'API Server tidak bisa dihubungi. Coba lagi sebentar lagi.');
		}
		// the password is never sent back
		return fail(400, { email, errors: res.errors, wrongCredentials: !!res.wrongCredentials });
	}
};
