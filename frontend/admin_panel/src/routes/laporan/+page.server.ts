import { listReports } from '$lib/server/data';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ locals, url }) => {
	const filter = {
		outcome: url.searchParams.get('akhirnya') ?? '',
		counted: url.searchParams.get('status') ?? '',
		q: (url.searchParams.get('cari') ?? '').trim().slice(0, 80),
		page: Math.max(1, Number.parseInt(url.searchParams.get('halaman') ?? '1', 10) || 1)
	};
	return { filter, list: await listReports(locals.pb, filter) };
};
