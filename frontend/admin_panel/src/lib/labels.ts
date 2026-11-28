// Labels and formats shared by the pages. The pattern and outcome values are
// core.Patterns and core.Outcome on the API Server.

export type Outcome = 'paid' | 'not_paid' | 'in_process' | 'stopped';
export type Tier = 'caution' | 'mixed' | 'positive';

// short labels for tables; the long ones the members read are in
// frontend/public_web/src/lib/report/patterns.ts
export const PATTERNS: { value: string; label: string }[] = [
	{ value: 'pay_first', label: 'Bayar dulu' },
	{ value: 'sensitive_data', label: 'Data sensitif' },
	{ value: 'run_code', label: 'Jalankan kode' },
	{ value: 'chat_only', label: 'Hanya chat' },
	{ value: 'free_email', label: 'Email gratis' },
	{ value: 'sold_account', label: 'Akun dijual' },
	{ value: 'fake_login', label: 'Login luar domain' },
	{ value: 'fake_check', label: 'Cek untuk beli alat' },
	{ value: 'task_scam', label: 'Isi saldo dulu' },
	{ value: 'money_mule', label: 'Teruskan uang' },
	{ value: 'too_good', label: 'Bayaran tak wajar' },
	{ value: 'urgency', label: 'Didesak' },
	{ value: 'unsolicited', label: 'Dihubungi tanpa melamar' },
	{ value: 'too_fast', label: 'Tanpa proses' },
	{ value: 'vague_job', label: 'Tugas tak jelas' }
];

const PATTERN_LABEL = new Map(PATTERNS.map((p) => [p.value, p.label]));
export const patternLabel = (v: string) => PATTERN_LABEL.get(v) ?? v;
export const isPattern = (v: string) => PATTERN_LABEL.has(v);
export const patternOrder = (v: string) => {
	const i = PATTERNS.findIndex((p) => p.value === v);
	return i < 0 ? PATTERNS.length : i;
};

// what the member answered to "Bagaimana akhirnya?"; cls is the tag tone
export const OUTCOMES: Record<Outcome, { label: string; cls: string }> = {
	not_paid: { label: 'Tidak dibayar', cls: 'not-paid' },
	paid: { label: 'Dibayar', cls: 'paid' },
	stopped: { label: 'Berhenti', cls: 'stopped' },
	in_process: { label: 'Masih proses', cls: '' }
};
export const isOutcome = (v: string): v is Outcome => v in OUTCOMES;

export const TIERS: { value: Tier; label: string }[] = [
	{ value: 'caution', label: 'Tunda dulu' },
	{ value: 'mixed', label: 'Periksa dulu' },
	{ value: 'positive', label: 'Boleh lanjut' }
];

// severity of a new phrase: its starting weight, as in the seed
export const SEVERITIES = [
	{
		weight: 3,
		label: 'Kritis, bobot awal 3,0',
		help: 'Sendirian sudah membuat saran Tunda dulu, misalnya biaya pendaftaran'
	},
	{
		weight: 2,
		label: 'Tinggi, bobot awal 2,0',
		help: 'Jadi Tunda dulu kalau ada tanda lain, misalnya telegram'
	},
	{
		weight: 1,
		label: 'Sedang, bobot awal 1,0',
		help: 'Belum tentu berbahaya, misalnya tugas ringan'
	}
];

const DATE_TIME = new Intl.DateTimeFormat('id-ID', {
	timeZone: 'Asia/Jakarta',
	day: 'numeric',
	month: 'short',
	year: 'numeric',
	hour: '2-digit',
	minute: '2-digit'
});
const DATE = new Intl.DateTimeFormat('id-ID', {
	timeZone: 'Asia/Jakarta',
	day: 'numeric',
	month: 'short',
	year: 'numeric'
});

// PocketBase dates are UTC, "2026-11-27 14:14:00.000Z"; the team reads WIB
const parse = (pbDate: string) => new Date(pbDate.replace(' ', 'T'));
export const fmtDateTime = (pbDate: string) =>
	pbDate ? `${DATE_TIME.format(parse(pbDate))} WIB` : '';
export const fmtDate = (d: Date) => DATE.format(d);
export const fmtDay = (pbDate: string) => (pbDate ? DATE.format(parse(pbDate)) : '');

export const fmtInt = (n: number) => n.toLocaleString('id-ID');
// one decimal with a comma, "2,5"
export const fmtWeight = (w: number) => w.toFixed(1).replace('.', ',');
export const fmtPercent = (part: number, total: number) =>
	total === 0 ? '0%' : `${Math.round((part / total) * 100)}%`;
