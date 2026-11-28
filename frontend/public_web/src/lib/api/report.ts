// The client of the API Server's POST /api/reports. It runs on the server
// only: the browser never reaches the API Server.

import type { FieldErrors, ReportValues } from '$lib/report/form';

/** ReportError carries a message ready to show, and field errors if any. */
export class ReportError extends Error {
	constructor(
		public status: number,
		message: string,
		public fields: FieldErrors = {}
	) {
		super(message);
	}
}

export const MSG_NOT_SENT =
	'Ceritamu belum terkirim. Isianmu masih tersimpan di sini, coba kirim lagi.';
const MSG_RATE_LIMITED = 'Kamu sudah mengirim terlalu banyak cerita. Coba lagi dalam satu jam.';
const MSG_INVALID = 'Ada isian yang perlu diperbaiki. Lihat tanda merah di atas.';

const TIMEOUT_MS = 10_000;

/**
 * sendReport stores a member's report. The reader's IP and user agent are
 * forwarded so the API Server counts one reporter once and rate-limits
 * readers, not this server.
 */
export async function sendReport(
	fetchFn: typeof fetch,
	baseUrl: string,
	values: ReportValues,
	clientIp: string,
	userAgent: string
): Promise<void> {
	const body = {
		platform_name: values.platform_name,
		link: values.link,
		received_text: values.received_text,
		outcome: values.outcome,
		patterns: values.patterns,
		other_flag: values.other ? values.other_flag : '',
		story: values.story,
		contact: values.contact,
		consent: values.consent
	};

	let res: Response;
	try {
		res = await fetchFn(`${baseUrl.replace(/\/$/, '')}/api/reports`, {
			method: 'POST',
			headers: {
				'Content-Type': 'application/json',
				'X-Forwarded-For': clientIp,
				'User-Agent': userAgent
			},
			body: JSON.stringify(body),
			signal: AbortSignal.timeout(TIMEOUT_MS)
		});
	} catch {
		throw new ReportError(502, MSG_NOT_SENT);
	}

	if (res.ok) return;
	if (res.status === 429) {
		throw new ReportError(429, MSG_RATE_LIMITED);
	}
	if (res.status === 400) {
		const json = (await res.json().catch(() => null)) as {
			data?: Record<string, { message?: string }>;
		} | null;
		const fields: FieldErrors = {};
		for (const [k, v] of Object.entries(json?.data ?? {})) {
			if (v?.message) fields[k as keyof ReportValues] = v.message;
		}
		throw new ReportError(400, Object.keys(fields).length ? MSG_INVALID : MSG_NOT_SENT, fields);
	}
	throw new ReportError(502, MSG_NOT_SENT);
}
