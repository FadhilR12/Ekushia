// The client of the API Server's POST /api/check. It runs on the server only:
// the browser never reaches the API Server.

export type Tier = 'caution' | 'mixed' | 'positive';

export type Step = {
	do: string;
	why: string;
};

export type CheckResult = {
	tier: Tier;
	label: string;
	advice: string;
	steps: Step[];
	basis: string;
	showAltJobs: boolean;
};

/** ApiError carries a message ready to show to the reader. */
export class ApiError extends Error {
	constructor(
		public status: number,
		message: string
	) {
		super(message);
	}
}

const MSG_RATE_LIMITED = 'Kamu sudah mengecek terlalu sering. Coba lagi dalam satu jam.';
const MSG_INVALID = 'Teksnya belum bisa dicek. Periksa lagi isinya.';
const MSG_UNAVAILABLE = 'Pengecekan sedang bermasalah. Coba lagi sebentar lagi.';

// fetching a slow vacancy page takes up to 5 seconds on the API Server
const TIMEOUT_MS = 15_000;

/**
 * checkVacancy asks the API Server for a recommendation. The reader's IP is
 * forwarded so the rate limit counts readers, not this server.
 */
export async function checkVacancy(
	fetchFn: typeof fetch,
	baseUrl: string,
	input: string,
	clientIp: string
): Promise<CheckResult> {
	let res: Response;
	try {
		res = await fetchFn(`${baseUrl.replace(/\/$/, '')}/api/check`, {
			method: 'POST',
			headers: { 'Content-Type': 'application/json', 'X-Forwarded-For': clientIp },
			body: JSON.stringify({ input }),
			signal: AbortSignal.timeout(TIMEOUT_MS)
		});
	} catch {
		throw new ApiError(502, MSG_UNAVAILABLE);
	}

	if (res.ok) {
		return (await res.json()) as CheckResult;
	}
	if (res.status === 429) {
		throw new ApiError(429, MSG_RATE_LIMITED);
	}
	if (res.status === 400) {
		const body = (await res.json().catch(() => null)) as {
			data?: { input?: { message?: string } };
		} | null;
		throw new ApiError(400, body?.data?.input?.message ?? MSG_INVALID);
	}
	throw new ApiError(502, MSG_UNAVAILABLE);
}
