import { redirect } from '@sveltejs/kit';
import { clearAuth } from '$lib/server/auth';
import type { RequestHandler } from './$types';

export const POST: RequestHandler = ({ cookies, locals }) => {
	clearAuth(cookies, locals.pb);
	redirect(303, '/login');
};
