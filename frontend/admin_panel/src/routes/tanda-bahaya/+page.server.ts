import { fail } from '@sveltejs/kit';
import { ClientResponseError } from 'pocketbase';
import { isPattern, SEVERITIES } from '$lib/labels';
import {
	createKeyword,
	listKeywords,
	parseSort,
	recomputeWeights,
	reviewKeyword,
	updateKeyword,
	fail as pageFail
} from '$lib/server/data';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ locals, url }) => {
	const filter = {
		pattern: url.searchParams.get('pola') ?? '',
		active: url.searchParams.get('aktif') ?? '',
		q: (url.searchParams.get('kata') ?? '').trim().slice(0, 120),
		sortApproved: parseSort(url.searchParams.get('urut')),
		sortPending: parseSort(url.searchParams.get('urutbaru'))
	};
	return { filter, ...(await listKeywords(locals.pb, filter)) };
};

const MSG_UNREACHABLE = 'API Server tidak bisa dihubungi. Coba lagi sebentar lagi.';

// parseWeight reads "2,5" or "2.5", one decimal from 0 to 3
function parseWeight(raw: string): number | null {
	const s = raw.trim().replace(',', '.');
	if (s === '') return 0;
	if (!/^\d(\.\d)?$/.test(s)) return null;
	const n = Number(s);
	return n >= 0 && n <= 3 ? n : null;
}

// readOverride reads the weight the team picked: 0 for automatic, or the
// error to show under the field
function readOverride(data: FormData): { override: number } | { error: string } {
	if (data.get('mode') !== 'manual') return { override: 0 };
	const raw = String(data.get('weight_override') ?? '');
	if (raw.trim() === '') return { error: 'Isi angkanya, misalnya 2,5.' };
	const n = parseWeight(raw);
	if (n === null || n === 0) return { error: 'Isi angka dari 0,1 sampai 3, misalnya 2,5.' };
	return { override: n };
}

export const actions: Actions = {
	// update sets how a phrase is weighed: automatically from the reports, or
	// a number the team picks; and whether checks look for it at all
	update: async ({ locals, request }) => {
		const data = await request.formData();
		const id = String(data.get('id') ?? '');
		const phrase = String(data.get('phrase') ?? '');
		const mode = data.get('mode') === 'manual' ? 'manual' : 'auto';
		const raw = String(data.get('weight_override') ?? '');
		const isActive = data.get('is_active') === 'on';
		const values = { mode, override: raw, isActive };

		const w = readOverride(data);
		if ('error' in w) {
			return fail(400, {
				action: 'update' as const,
				id,
				values,
				errors: { weight_override: w.error }
			});
		}
		const override = w.override;
		try {
			await updateKeyword(locals.pb, id, { override, isActive });
		} catch (err) {
			if (err instanceof ClientResponseError && err.status === 404)
				pageFail(err, 'Kata tidak ditemukan.');
			return fail(503, { action: 'update' as const, id, values, message: MSG_UNREACHABLE });
		}
		return {
			action: 'update' as const,
			message: phrase ? `Perubahan kata “${phrase}” disimpan.` : 'Perubahan disimpan.'
		};
	},

	create: async ({ locals, request }) => {
		const data = await request.formData();
		const values = {
			phrase: String(data.get('phrase') ?? '')
				.trim()
				.toLowerCase(),
			pattern: String(data.get('pattern') ?? ''),
			weight: String(data.get('weight') ?? ''),
			source: String(data.get('source') ?? '').trim()
		};
		const errors: Partial<Record<keyof typeof values, string>> = {};
		if (values.phrase.length < 2) errors.phrase = 'Isi katanya, paling sedikit 2 huruf.';
		else if (values.phrase.length > 120) errors.phrase = 'Paling banyak 120 huruf.';
		if (!isPattern(values.pattern)) errors.pattern = 'Pilih jenis tanda bahayanya.';
		const weight = Number(values.weight);
		if (!SEVERITIES.some((s) => s.weight === weight))
			errors.weight = 'Pilih seberapa berbahaya kata ini.';
		if (values.source.length > 200) errors.source = 'Paling banyak 200 huruf.';
		if (Object.keys(errors).length) return fail(400, { action: 'create' as const, values, errors });

		try {
			await createKeyword(locals.pb, { ...values, weight });
		} catch (err) {
			if (err instanceof ClientResponseError && err.status === 400) {
				const taken = err.response?.data?.phrase?.code === 'validation_not_unique';
				return fail(400, {
					action: 'create' as const,
					values,
					errors: {
						phrase: taken
							? 'Kata ini sudah ada di daftar.'
							: 'Kata ini tidak bisa disimpan. Periksa lagi isinya.'
					}
				});
			}
			return fail(503, { action: 'create' as const, values, message: MSG_UNREACHABLE });
		}
		return { action: 'create' as const, message: `Kata “${values.phrase}” ditambahkan.` };
	},

	// approve puts a suggested phrase to use, with the pattern and the weight
	// the team chose
	approve: async ({ locals, request }) => {
		const data = await request.formData();
		const id = String(data.get('id') ?? '');
		const phrase = String(data.get('phrase') ?? '');
		const pattern = String(data.get('pattern') ?? '');
		const values = {
			mode: data.get('mode') === 'manual' ? 'manual' : 'auto',
			override: String(data.get('weight_override') ?? ''),
			pattern
		};
		const errors: Record<string, string> = {};
		if (!isPattern(pattern)) errors.pattern = 'Pilih jenis tanda bahayanya dulu.';
		const w = readOverride(data);
		if ('error' in w) errors.weight_override = w.error;
		if (Object.keys(errors).length || 'error' in w) {
			return fail(400, { action: 'review' as const, id, values, errors });
		}
		try {
			await reviewKeyword(locals.pb, id, { approve: true, pattern, override: w.override });
		} catch (err) {
			if (err instanceof ClientResponseError && err.status === 404)
				pageFail(err, 'Kata tidak ditemukan.');
			return fail(503, { action: 'review' as const, id, values, message: MSG_UNREACHABLE });
		}
		return {
			action: 'review' as const,
			message: `Kata “${phrase}” disetujui dan sekarang dipakai saat cek.`
		};
	},

	// reject turns a suggested phrase down; it is never suggested again
	reject: async ({ locals, request }) => {
		const data = await request.formData();
		const id = String(data.get('id') ?? '');
		const phrase = String(data.get('phrase') ?? '');
		try {
			await reviewKeyword(locals.pb, id, { approve: false });
		} catch (err) {
			if (err instanceof ClientResponseError && err.status === 404)
				pageFail(err, 'Kata tidak ditemukan.');
			return fail(503, { action: 'review' as const, id, message: MSG_UNREACHABLE });
		}
		return {
			action: 'review' as const,
			message: `Kata “${phrase}” ditolak dan tidak akan diusulkan lagi.`
		};
	},

	recompute: async ({ locals }) => {
		try {
			const res = await recomputeWeights(locals.pb);
			return {
				action: 'recompute' as const,
				message:
					`Bobot sudah diperbarui. ${res.learned} dari ${res.keywords} kata punya bobot dari laporan.` +
					(res.suggested ? ` Ada ${res.suggested} usulan kata baru untuk ditinjau.` : '')
			};
		} catch (err) {
			if (err instanceof ClientResponseError && err.status === 429) {
				return fail(429, {
					action: 'recompute' as const,
					error: true,
					message:
						'Bobot baru saja diperbarui beberapa kali. Tunggu sekitar satu menit, lalu coba lagi.'
				});
			}
			return fail(503, { action: 'recompute' as const, error: true, message: MSG_UNREACHABLE });
		}
	}
};
