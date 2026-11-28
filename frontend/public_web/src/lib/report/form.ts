// The report form's values and the checks shared by the page (on submit)
// and its server action (without JavaScript). The API Server checks again.

import { isPattern } from './patterns';

export type Outcome = 'paid' | 'not_paid' | 'in_process' | 'stopped';

export type ReportValues = {
	platform_name: string;
	link: string;
	received_text: string;
	outcome: Outcome | '';
	patterns: string[];
	other: boolean;
	other_flag: string;
	story: string;
	contact: string;
	consent: boolean;
};

/** Field name to the message shown under it. */
export type FieldErrors = Partial<Record<keyof ReportValues, string>>;

/** The fields in page order, so focus goes to the first error. */
export const FIELD_ORDER: (keyof ReportValues)[] = [
	'platform_name',
	'link',
	'received_text',
	'outcome',
	'patterns',
	'other_flag',
	'story',
	'contact',
	'consent'
];

export const MAX = { received_text: 3000, story: 2000 } as const;
const MIN_STORY = 30;

export const emptyValues = (): ReportValues => ({
	platform_name: '',
	link: '',
	received_text: '',
	outcome: '',
	patterns: [],
	other: false,
	other_flag: '',
	story: '',
	contact: '',
	consent: false
});

const OUTCOMES = new Set(['paid', 'not_paid', 'in_process', 'stopped']);

export function valuesFromForm(data: FormData): ReportValues {
	const s = (k: string) => String(data.get(k) ?? '');
	const outcome = s('outcome');
	return {
		platform_name: s('platform_name'),
		link: s('link'),
		received_text: s('received_text'),
		outcome: OUTCOMES.has(outcome) ? (outcome as Outcome) : '',
		patterns: data
			.getAll('patterns')
			.map(String)
			.filter((p) => isPattern(p)),
		other: data.get('other') !== null,
		other_flag: s('other_flag'),
		story: s('story'),
		contact: s('contact'),
		consent: data.get('consent') !== null
	};
}

/** validate checks what the form asks on submit (the mock's rules). */
export function validate(v: ReportValues): FieldErrors {
	const errors: FieldErrors = {};
	if (v.platform_name.trim().length < 2) {
		errors.platform_name = 'Tulis nama platform atau perusahaannya, minimal 2 huruf.';
	}
	if (!v.outcome) {
		errors.outcome = 'Pilih salah satu: bagaimana akhirnya?';
	}
	if (v.other && !v.other_flag.trim()) {
		errors.other_flag = 'Tulis hal lain yang kamu alami, atau hapus centang pada pilihan itu.';
	}
	const story = v.story.trim().length;
	if (story < MIN_STORY) {
		errors.story = `Ceritakan sedikit lebih panjang, minimal 30 karakter (sekarang ${story}).`;
	}
	if (!v.consent) {
		errors.consent = 'Centang pernyataan ini dulu supaya ceritamu bisa kami terima.';
	}
	return errors;
}

export const errorCount = (e: FieldErrors) => Object.values(e).filter(Boolean).length;
