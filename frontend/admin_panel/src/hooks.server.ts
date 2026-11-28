import { env } from '$env/dynamic/private';
import { error, redirect, type Handle } from '@sveltejs/kit';
import PocketBase, { ClientResponseError } from 'pocketbase';
import { ADMINS, clearAuth, loadAuth, saveAuth } from '$lib/server/auth';

// Every page needs a signed-in admin except /login. The token in the cookie
// is refreshed on each request, so a deleted admin is signed out at once.
export const handle: Handle = async ({ event, resolve }) => {
	const pb = new PocketBase(env.POCKETBASE_URL ?? 'http://127.0.0.1:7988');
	// one client per request: never let the SDK cancel a request because a
	// parallel one looks like a duplicate
	pb.autoCancellation(false);
	event.locals.pb = pb;

	loadAuth(event.cookies, pb);
	if (pb.authStore.token) {
		try {
			const { record } = await pb.collection(ADMINS).authRefresh();
			event.locals.admin = { id: record.id, email: record.email };
			saveAuth(event.cookies, event.url, pb);
		} catch (err) {
			// only a rejected token signs out; an unreachable API Server must
			// not throw everyone out of the panel
			if (!(err instanceof ClientResponseError) || err.status === 0 || err.status >= 500) {
				error(503, 'API Server tidak bisa dihubungi. Coba muat ulang sebentar lagi.');
			}
			clearAuth(event.cookies, pb);
		}
	}

	const isLogin = event.url.pathname === '/login';
	if (!event.locals.admin && !isLogin) redirect(303, '/login');
	if (event.locals.admin && isLogin) redirect(303, '/');

	const response = await resolve(event);
	// the panel shows private reports: never cache or frame it
	response.headers.set('Cache-Control', 'private, no-store');
	response.headers.set('X-Frame-Options', 'DENY');
	response.headers.set('Referrer-Policy', 'no-referrer');
	return response;
};
