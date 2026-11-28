// The red-flag patterns a member can tick in the report form. The values are
// core.Patterns on the API Server; the labels describe what happened to them.

export type PatternOption = { value: string; label: string };

export const PATTERNS: PatternOption[] = [
	{ value: 'pay_first', label: 'Diminta bayar sebelum mulai kerja' },
	{ value: 'sensitive_data', label: 'Diminta KTP, data kartu, atau kode OTP sebelum ada kontrak' },
	{ value: 'run_code', label: 'Diminta menjalankan kode atau aplikasi asing di komputer sendiri' },
	{ value: 'chat_only', label: 'Hanya mau dihubungi lewat Telegram atau WhatsApp' },
	{ value: 'free_email', label: 'Recruiter memakai email gratis seperti Gmail' },
	{ value: 'sold_account', label: 'Ditawari membeli akun yang sudah jadi' },
	{ value: 'fake_login', label: 'Diarahkan ke halaman login yang mencurigakan' },
	{
		value: 'fake_check',
		label: 'Dikirimi cek atau transfer untuk membeli alat dari vendor mereka'
	},
	{ value: 'task_scam', label: 'Diminta isi saldo dulu supaya bayaran bisa ditarik' },
	{ value: 'money_mule', label: 'Diminta menerima lalu meneruskan uang atau paket' },
	{ value: 'too_good', label: 'Bayarannya jauh di atas wajar untuk pekerjaannya' },
	{ value: 'urgency', label: 'Didesak memutuskan saat itu juga' },
	{ value: 'unsolicited', label: 'Dihubungi padahal tidak pernah melamar' },
	{ value: 'too_fast', label: 'Langsung diterima tanpa wawancara atau tes' },
	{ value: 'vague_job', label: 'Tugas dan perusahaannya tidak dijelaskan' }
];

export const OTHER_LABEL = 'Hal lain yang tidak ada di daftar';

const KNOWN = new Set(PATTERNS.map((p) => p.value));

export const isPattern = (v: string) => KNOWN.has(v);
