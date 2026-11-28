import { getSummary } from '$lib/server/data';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ locals }) => ({
	summary: await getSummary(locals.pb)
});
