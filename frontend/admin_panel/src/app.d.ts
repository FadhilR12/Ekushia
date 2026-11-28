// See https://svelte.dev/docs/kit/types#app.d.ts
import type PocketBase from 'pocketbase';

declare global {
	namespace App {
		interface Locals {
			// a PocketBase client for this request, signed in as the admin when
			// the auth cookie is valid
			pb: PocketBase;
			admin?: { id: string; email: string };
		}
	}
}

export {};
