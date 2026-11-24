import { fail } from '@sveltejs/kit';
import { env } from '$env/dynamic/private';
import { ApiError, checkVacancy } from '$lib/api/check';
import type { Actions } from './$types';

const MSG_EMPTY = 'Tempel dulu link atau teks lowongannya.';

export const actions: Actions = {
	// The checked input is never stored or logged (PRD, Security).
	check: async ({ request, fetch, getClientAddress }) => {
		const data = await request.formData();
		const input = String(data.get('input') ?? '').trim();
		if (!input) {
			return fail(400, { input, error: MSG_EMPTY });
		}

		try {
			const result = await checkVacancy(
				fetch,
				env.API_SERVER_URL ?? 'http://localhost:7988',
				input,
				getClientAddress()
			);
			return { input, result };
		} catch (err) {
			if (err instanceof ApiError) {
				return fail(err.status, { input, error: err.message });
			}
			console.error('Failed to check the vacancy');
			return fail(502, { input, error: 'Pengecekan sedang bermasalah. Coba lagi sebentar lagi.' });
		}
	}
};
