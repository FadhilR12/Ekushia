import { fail } from '@sveltejs/kit';
import { getReport, setCounted } from '$lib/server/data';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ locals, params }) => ({
	report: await getReport(locals.pb, params.id)
});

export const actions: Actions = {
	// count sets is_counted to the posted value, so a double submit can't
	// flip it back
	count: async ({ locals, params, request }) => {
		const counted = (await request.formData()).get('counted');
		if (counted !== '1' && counted !== '0') return fail(400, { message: 'Pilihan tidak dikenal.' });
		await setCounted(locals.pb, params.id, counted === '1');
		return {
			message:
				counted === '1'
					? 'Laporan dihitung lagi. Bobot tanda bahaya sudah dihitung ulang.'
					: 'Laporan tidak dihitung. Bobot tanda bahaya sudah dihitung ulang.'
		};
	}
};
