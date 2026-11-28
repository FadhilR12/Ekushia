// Reads and writes of the admin panel on the API Server, through the
// PocketBase record API. The API rules let an admins record read reports,
// check_stats and platforms and add and edit keywords; the API Server's hooks
// say which fields may change. Server-only: the report contacts never reach
// the browser bundle.
import { error } from '@sveltejs/kit';
import PocketBase, { ClientResponseError, type RecordModel } from 'pocketbase';
import { isOutcome, patternOrder, type Outcome, type Tier } from '$lib/labels';

const REPORTS = 'reports';
const KEYWORDS = 'keywords';
const CHECK_STATS = 'check_stats';

export const PER_PAGE = 20;

// fail turns an API Server error into the page error the team sees. The
// record fields are never put in the message.
export function fail(err: unknown, notFound = 'Data tidak ditemukan.'): never {
	if (err instanceof ClientResponseError) {
		if (err.status === 404) error(404, notFound);
		if (err.status === 401 || err.status === 403) error(403, 'Akun ini tidak punya akses admin.');
	}
	error(503, 'API Server tidak bisa dihubungi. Coba muat ulang sebentar lagi.');
}

// ---------------------------------------------------------------- reports

export type ReportRow = {
	id: string;
	platformName: string;
	outcome: Outcome | '';
	flags: number;
	isCounted: boolean;
	created: string;
};

export type ReportDetail = ReportRow & {
	link: string;
	receivedText: string;
	story: string;
	patterns: string[];
	otherFlag: string;
	contact: string;
	// the recognized platform, empty when none
	platform: string;
};

// the list never asks for the texts or the contact
const ROW_FIELDS = 'id,platform_name,outcome,patterns,other_flag,is_counted,created';

function toRow(r: RecordModel): ReportRow {
	const patterns: string[] = Array.isArray(r.patterns) ? r.patterns : [];
	return {
		id: r.id,
		platformName: r.platform_name,
		outcome: isOutcome(r.outcome) ? r.outcome : '',
		flags: patterns.length + (r.other_flag ? 1 : 0),
		isCounted: !!r.is_counted,
		created: r.created
	};
}

export type ReportFilter = { outcome: string; counted: string; q: string; page: number };

export async function listReports(pb: PocketBase, f: ReportFilter) {
	const parts: string[] = [];
	const params: Record<string, unknown> = {};
	if (isOutcome(f.outcome)) {
		parts.push('outcome = {:outcome}');
		params.outcome = f.outcome;
	}
	if (f.counted === '1' || f.counted === '0') {
		parts.push('is_counted = {:counted}');
		params.counted = f.counted === '1';
	}
	if (f.q) {
		parts.push('platform_name ~ {:q}');
		params.q = f.q;
	}
	try {
		const res = await pb.collection(REPORTS).getList(f.page, PER_PAGE, {
			filter: parts.length ? pb.filter(parts.join(' && '), params) : '',
			sort: '-created',
			fields: ROW_FIELDS
		});
		return {
			rows: res.items.map(toRow),
			page: res.page,
			totalPages: Math.max(res.totalPages, 1),
			total: res.totalItems
		};
	} catch (err) {
		fail(err);
	}
}

export async function getReport(pb: PocketBase, id: string): Promise<ReportDetail> {
	try {
		const r = await pb.collection(REPORTS).getOne(id, { expand: 'platform' });
		return {
			...toRow(r),
			link: r.link ?? '',
			receivedText: r.received_text ?? '',
			story: r.story ?? '',
			patterns: Array.isArray(r.patterns) ? r.patterns : [],
			otherFlag: r.other_flag ?? '',
			contact: r.contact ?? '',
			platform: r.expand?.platform?.name ?? ''
		};
	} catch (err) {
		fail(err, 'Laporan tidak ditemukan. Mungkin alamatnya salah.');
	}
}

// setCounted counts or uncounts a report; the API Server learns the weights
// again right after.
export async function setCounted(pb: PocketBase, id: string, counted: boolean) {
	try {
		await pb.collection(REPORTS).update(id, { is_counted: counted }, { fields: 'id' });
	} catch (err) {
		fail(err, 'Laporan tidak ditemukan. Mungkin alamatnya salah.');
	}
}

// ---------------------------------------------------------------- summary

export type Summary = {
	since: Date;
	checks: Record<Tier, number>;
	reports: { total: number; counted: number; uncounted: number; lastWeek: number };
	latest: ReportRow[];
	weightsAt: string;
	// suggested phrases waiting for the team
	pending: number;
};

const DAY = 86400_000;
const pbDate = (d: Date) => d.toISOString().replace('T', ' ');

async function count(pb: PocketBase, filter: string) {
	const res = await pb
		.collection(REPORTS)
		.getList(1, 1, { filter, fields: 'id', skipTotal: false });
	return res.totalItems;
}

export async function getSummary(pb: PocketBase, now = new Date()): Promise<Summary> {
	// the last 30 days, today included (UTC days, as check_stats counts)
	const since = new Date(now.getTime() - 29 * DAY);
	const sinceDay = since.toISOString().slice(0, 10);
	try {
		const [stats, total, counted, lastWeek, latest, weights, pending] = await Promise.all([
			pb.collection(CHECK_STATS).getFullList({
				filter: pb.filter('day >= {:day}', { day: sinceDay }),
				fields: 'tier,count'
			}),
			count(pb, ''),
			count(pb, 'is_counted = true'),
			count(
				pb,
				pb.filter('created >= {:since}', { since: pbDate(new Date(now.getTime() - 7 * DAY)) })
			),
			pb
				.collection(REPORTS)
				.getList(1, 5, { sort: '-created', fields: ROW_FIELDS, skipTotal: true }),
			pb.collection(KEYWORDS).getList(1, 1, {
				filter: 'weights_updated_at != ""',
				sort: '-weights_updated_at',
				fields: 'weights_updated_at',
				skipTotal: true
			}),
			pb.collection(KEYWORDS).getList(1, 1, { filter: 'review = "pending"', fields: 'id' })
		]);
		const checks: Record<Tier, number> = { caution: 0, mixed: 0, positive: 0 };
		for (const s of stats) {
			if (s.tier in checks) checks[s.tier as Tier] += s.count;
		}
		return {
			since,
			checks,
			reports: { total, counted, uncounted: total - counted, lastWeek },
			latest: latest.items.map(toRow),
			weightsAt: weights.items[0]?.weights_updated_at ?? '',
			pending: pending.totalItems
		};
	} catch (err) {
		fail(err);
	}
}

// ---------------------------------------------------------------- keywords

export type Review = 'pending' | 'approved' | 'rejected';

export type Keyword = {
	id: string;
	phrase: string;
	// empty for a suggestion whose reports ticked no pattern
	pattern: string;
	source: string;
	review: Review;
	badHits: number;
	otherHits: number;
	weight: number;
	// 0 means unset: the weight from the reports is used
	override: number;
	isActive: boolean;
	weightsAt: string;
	created: string;
};

function toKeyword(r: RecordModel): Keyword {
	return {
		id: r.id,
		phrase: r.phrase,
		pattern: r.pattern ?? '',
		source: r.source ?? '',
		review: r.review || 'approved',
		badHits: r.bad_hits ?? 0,
		otherHits: r.other_hits ?? 0,
		weight: r.weight ?? 0,
		override: r.weight_override ?? 0,
		isActive: !!r.is_active,
		weightsAt: r.weights_updated_at ?? '',
		created: r.created ?? ''
	};
}

// A sort is a column and a direction, "bobot:desc". Without one the approved
// phrases follow the pattern list and the new ones the most reported first.
export const SORT_KEYS = ['kata', 'laporan', 'bobot', 'masuk'] as const;
export type SortKey = (typeof SORT_KEYS)[number];
export type Sort = { key: SortKey; dir: 'asc' | 'desc' } | null;

export function parseSort(raw: string | null): Sort {
	const [key, dir] = (raw ?? '').split(':');
	if (!SORT_KEYS.includes(key as SortKey) || (dir !== 'asc' && dir !== 'desc')) return null;
	return { key: key as SortKey, dir };
}

const used = (k: Keyword) => k.override || k.weight;

function sortKeywords(list: Keyword[], sort: Sort, fallback: (a: Keyword, b: Keyword) => number) {
	if (!sort) return list.sort(fallback);
	const by: Record<SortKey, (a: Keyword, b: Keyword) => number> = {
		kata: (a, b) => a.phrase.localeCompare(b.phrase),
		laporan: (a, b) => a.badHits - b.badHits || b.otherHits - a.otherHits,
		bobot: (a, b) => used(a) - used(b),
		masuk: (a, b) => a.created.localeCompare(b.created)
	};
	const sign = sort.dir === 'asc' ? 1 : -1;
	return list.sort((a, b) => sign * by[sort.key](a, b) || a.phrase.localeCompare(b.phrase));
}

export type KeywordFilter = {
	pattern: string;
	active: string;
	q: string;
	sortApproved: Sort;
	sortPending: Sort;
};

// listKeywords returns the phrases waiting for the team and the approved
// ones; rejected phrases stay stored, so they are never suggested again,
// but are not listed.
export async function listKeywords(pb: PocketBase, f: KeywordFilter) {
	const parts: string[] = ['review != "rejected"'];
	const params: Record<string, unknown> = {};
	if (f.pattern) {
		parts.push('pattern = {:pattern}');
		params.pattern = f.pattern;
	}
	if (f.q) {
		parts.push('phrase ~ {:q}');
		params.q = f.q.toLowerCase();
	}
	try {
		const records = await pb.collection(KEYWORDS).getFullList({
			filter: pb.filter(parts.join(' && '), params)
		});
		const all = records.map(toKeyword);
		const pending = sortKeywords(
			all.filter((k) => k.review === 'pending'),
			f.sortPending,
			(a, b) =>
				b.badHits - a.badHits || a.otherHits - b.otherHits || a.phrase.localeCompare(b.phrase)
		);
		const approved = sortKeywords(
			all.filter(
				(k) =>
					k.review === 'approved' &&
					(f.active === '1' ? k.isActive : f.active === '0' ? !k.isActive : true)
			),
			f.sortApproved,
			(a, b) =>
				patternOrder(a.pattern) - patternOrder(b.pattern) || a.phrase.localeCompare(b.phrase)
		);
		const weightsAt = all.reduce((max, k) => (k.weightsAt > max ? k.weightsAt : max), '');
		return { pending, approved, weightsAt };
	} catch (err) {
		fail(err);
	}
}

export async function updateKeyword(
	pb: PocketBase,
	id: string,
	v: { override: number; isActive: boolean }
) {
	await pb
		.collection(KEYWORDS)
		.update(id, { weight_override: v.override, is_active: v.isActive }, { fields: 'id' });
}

export async function createKeyword(
	pb: PocketBase,
	v: { phrase: string; pattern: string; weight: number; source: string }
) {
	await pb
		.collection(KEYWORDS)
		.create(
			{ phrase: v.phrase, pattern: v.pattern, weight: v.weight, source: v.source, is_active: true },
			{ fields: 'id' }
		);
}

// reviewKeyword approves a suggested phrase with its pattern and weight, or
// rejects it so it is never suggested again
export async function reviewKeyword(
	pb: PocketBase,
	id: string,
	v: { approve: true; pattern: string; override: number } | { approve: false }
) {
	const body = v.approve
		? { review: 'approved', pattern: v.pattern, weight_override: v.override, is_active: true }
		: { review: 'rejected' };
	await pb.collection(KEYWORDS).update(id, body, { fields: 'id' });
}

export type Recompute = { keywords: number; learned: number; suggested: number; at: string };

export async function recomputeWeights(pb: PocketBase): Promise<Recompute> {
	return pb.send<Recompute>('/api/admin/weights/recompute', { method: 'POST' });
}
