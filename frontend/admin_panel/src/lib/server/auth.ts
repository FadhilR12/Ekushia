import PocketBase, { ClientResponseError } from 'pocketbase';
import type { Cookies } from '@sveltejs/kit';

// The admins auth collection on the API Server.
export const ADMINS = 'admins';

const AUTH_COOKIE = 'pb_auth';
const MAX_AGE = 7 * 86400;

export type LoginValues = { email: string; password: string };
export type LoginErrors = Partial<Record<keyof LoginValues, string>>;

export type LoginResult =
	| { ok: true }
	| { ok: false; errors: LoginErrors; wrongCredentials?: boolean }
	| { ok: false; unreachable: true };

const EMAIL = /^[^@\s]+@[^@\s]+\.[^@\s]+$/;

export function validateLogin(v: LoginValues): LoginErrors {
	const errors: LoginErrors = {};
	if (!v.email) errors.email = 'Isi email akun adminmu.';
	else if (!EMAIL.test(v.email))
		errors.email = 'Periksa lagi emailnya, contoh: nama@ekushia.example.';
	if (!v.password) errors.password = 'Isi kata sandinya.';
	return errors;
}

// login signs in as an admins record and keeps the token in an httpOnly
// cookie. A wrong email or password names no single field, so the message
// goes under the password label and both fields are marked.
export async function login(
	pb: PocketBase,
	cookies: Cookies,
	url: URL,
	v: LoginValues
): Promise<LoginResult> {
	const errors = validateLogin(v);
	if (Object.keys(errors).length > 0) return { ok: false, errors };

	try {
		await pb.collection(ADMINS).authWithPassword(v.email, v.password);
	} catch (err) {
		if (err instanceof ClientResponseError && err.status === 400) {
			return {
				ok: false,
				wrongCredentials: true,
				errors: { password: 'Email atau kata sandi salah. Periksa lagi lalu coba masuk.' }
			};
		}
		if (err instanceof ClientResponseError && err.status === 429) {
			return {
				ok: false,
				errors: { password: 'Terlalu banyak percobaan masuk. Tunggu sebentar lalu coba lagi.' }
			};
		}
		return { ok: false, unreachable: true };
	}
	saveAuth(cookies, url, pb);
	return { ok: true };
}

export function saveAuth(cookies: Cookies, url: URL, pb: PocketBase): void {
	if (!pb.authStore.isValid) {
		clearAuth(cookies, pb);
		return;
	}
	cookies.set(AUTH_COOKIE, pb.authStore.token, {
		path: '/',
		httpOnly: true,
		sameSite: 'lax',
		// the panel may run over plain HTTP on a private network, where a
		// secure cookie would never be stored
		secure: url.protocol === 'https:',
		maxAge: MAX_AGE
	});
}

export function loadAuth(cookies: Cookies, pb: PocketBase): void {
	const token = cookies.get(AUTH_COOKIE);
	if (token) pb.authStore.save(token, null);
}

export function clearAuth(cookies: Cookies, pb: PocketBase): void {
	pb.authStore.clear();
	cookies.delete(AUTH_COOKIE, { path: '/' });
}
