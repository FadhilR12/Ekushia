package core

import (
	"fmt"
	"strings"
)

// The result copy, in Bahasa Indonesia, taken from the approved mockup
// (docs/mock/index.html). Rules: recommend to the reader, never judge a
// company; no "scam", "penipu", "legit", "aman" or "terpercaya"; no
// paid/not-paid counts in the result; never send the reader to ask in the
// WhatsApp group.

var tierLabels = map[Tier]string{
	TierCaution:  "Tunda dulu",
	TierMixed:    "Periksa dulu",
	TierPositive: "Boleh lanjut",
}

// patternStep is the step for a red-flag pattern; why takes the phrase found
// and where it was found ("Pesan ini" or "Halaman lowongan ini").
type patternStep struct {
	do  string
	why func(where, phrase string) string
}

var patternSteps = map[Pattern]patternStep{
	PatternPayFirst: {
		do: "Jangan transfer uang apa pun.",
		why: func(where, phrase string) string {
			return fmt.Sprintf("%s meminta uang (“%s”). Perusahaan resmi tidak meminta uang dari pelamar.", where, phrase)
		},
	},
	PatternSensitiveData: {
		do: "Jangan kirim data pribadi atau data kartu.",
		why: func(where, phrase string) string {
			return fmt.Sprintf("%s meminta data sensitif (“%s”). Data seperti ini baru perlu diberikan setelah ada kontrak.", where, phrase)
		},
	},
	PatternRunCode: {
		do: "Jangan jalankan kode atau aplikasi dari mereka di komputermu.",
		why: func(where, phrase string) string {
			return fmt.Sprintf("%s memintamu menjalankan sesuatu (“%s”). Kerjakan tes di mesin terpisah atau minta tes lewat platform resmi.", where, phrase)
		},
	},
	PatternChatOnly: {
		do: "Pindahkan obrolan ke email resmi perusahaan.",
		why: func(where, phrase string) string {
			return fmt.Sprintf("%s mengarahkanmu ke chat (“%s”). Minta email dari domain resmi, lalu cocokkan dengan situs mereka.", where, phrase)
		},
	},
	PatternFreeEmail: {
		do: "Minta kontak dari domain resmi perusahaan.",
		why: func(where, phrase string) string {
			return fmt.Sprintf("Recruiter memakai email gratis (“%s”), bukan domain perusahaan.", phrase)
		},
	},
	PatternSoldAccount: {
		do: "Jangan membeli atau memakai akun orang lain.",
		why: func(where, phrase string) string {
			return fmt.Sprintf("%s menawarkan akun (“%s”). Akun yang dijual bisa diblokir dan bayaranmu ikut hilang.", where, phrase)
		},
	},
	PatternFakeLogin: {
		do: "Jangan masuk lewat link dari pesan ini.",
		why: func(where, phrase string) string {
			return fmt.Sprintf("%s mengarahkanmu ke halaman login (“%s”). Buka situs resminya sendiri dari browser.", where, phrase)
		},
	},
	PatternFakeCheck: {
		do: "Jangan setor cek atau beli peralatan dari vendor mereka.",
		why: func(where, phrase string) string {
			return fmt.Sprintf("%s menyebut cek atau pembelian peralatan (“%s”). Perusahaan resmi mengirim peralatannya sendiri, tidak memakai uangmu dulu.", where, phrase)
		},
	},
	PatternTaskScam: {
		do: "Jangan isi saldo atau deposit untuk mengerjakan tugas.",
		why: func(where, phrase string) string {
			return fmt.Sprintf("%s menyebut tugas berbayar atau saldo (“%s”). Pekerjaan yang benar tidak memintamu menyetor uang supaya bisa menarik bayaran.", where, phrase)
		},
	},
	PatternMoneyMule: {
		do: "Jangan terima lalu teruskan uang atau paket untuk orang lain.",
		why: func(where, phrase string) string {
			return fmt.Sprintf("%s memintamu jadi perantara (“%s”). Meneruskan uang atau paket orang lain bisa membuatmu ikut terseret masalah hukum.", where, phrase)
		},
	},
	PatternTooGood: {
		do: "Bandingkan gaji dan syaratnya dengan lowongan sejenis.",
		why: func(where, phrase string) string {
			return fmt.Sprintf("%s menjanjikan hasil yang tidak biasa (“%s”). Bayaran tinggi tanpa syarat apa pun jarang sekali ada.", where, phrase)
		},
	},
	PatternUrgency: {
		do: "Jangan terburu-buru memutuskan.",
		why: func(where, phrase string) string {
			return fmt.Sprintf("%s mendesakmu (“%s”). Perusahaan resmi memberi waktu untuk berpikir dan bertanya.", where, phrase)
		},
	},
	PatternUnsolicited: {
		do: "Tanyakan dari mana mereka mendapat kontakmu.",
		why: func(where, phrase string) string {
			return fmt.Sprintf("%s datang tanpa kamu melamar (“%s”). Cocokkan lowongannya dengan situs resmi perusahaan.", where, phrase)
		},
	},
	PatternTooFast: {
		do: "Minta proses rekrutmen yang jelas.",
		why: func(where, phrase string) string {
			return fmt.Sprintf("%s menawarkan kerja tanpa proses (“%s”). Rekrutmen resmi biasanya ada seleksi dan wawancara video.", where, phrase)
		},
	},
	PatternVagueJob: {
		do: "Minta rincian tugas dan nama perusahaannya.",
		why: func(where, phrase string) string {
			return fmt.Sprintf("%s tidak menjelaskan pekerjaannya (“%s”). Lowongan resmi menyebut tugas, alat kerja, dan nama perusahaannya.", where, phrase)
		},
	},
}

var (
	stepVerify = Step{
		Do:  "Cari lowongan yang sama di situs resmi atau LinkedIn perusahaan.",
		Why: "Kalau tidak ditemukan, anggap lowongan ini belum terverifikasi.",
	}
	// the steps of a text with no red flag: lighter, it may well be fine
	stepFindOfficial = Step{
		Do:  "Pastikan lowongan ini juga ada di situs resmi atau LinkedIn perusahaan.",
		Why: "Ekushia belum punya laporan anggota tentang perusahaan ini.",
	}
	stepNoSensitiveData = Step{
		Do:  "Berikan data pribadi setelah ada kontrak.",
		Why: "Termasuk KTP, nomor rekening, dan kode OTP.",
	}
	stepWrittenOffer = Step{
		Do:  "Minta penawaran kerja tertulis.",
		Why: "Pastikan tugas, gaji, dan cara pembayaran jelas sebelum mulai bekerja.",
	}
	stepNoUpfrontPay = Step{
		Do:  "Jangan bayar apa pun di awal.",
		Why: "Platform kerja resmi tidak meminta biaya pendaftaran, deposit, atau pembelian akun.",
	}
	stepReadPayRules = Step{
		Do:  "Baca aturan tarif dan jadwal pembayarannya.",
		Why: "Supaya kamu tahu berapa dan kapan kamu akan menerima bayaran.",
	}
)

const maxSteps = 3

// buildResult writes the result copy for the tier.
func buildResult(tier Tier, found []match, platform *Platform, stats *ReportStats) CheckResult {
	r := CheckResult{
		Tier:        tier,
		Label:       tierLabels[tier],
		ShowAltJobs: tier == TierCaution,
	}

	flagSteps := stepsForMatches(found)
	switch tier {
	case TierCaution:
		r.Advice = "Pesan ini memuat beberapa tanda bahaya yang sering dilaporkan anggota. Jangan lanjut sebelum kamu memastikannya lewat kontak resmi perusahaan."
		r.Steps = fill(take(flagSteps, maxSteps-1), stepVerify)
	case TierPositive:
		r.Advice = fmt.Sprintf("Sebagian besar dari %d anggota yang pernah mencoba %s menceritakan pengalaman yang baik. Kamu bisa lanjut, tetap dengan hati-hati.", stats.Total(), platform.Name)
		r.Steps = fill(flagSteps, Step{
			Do:  fmt.Sprintf("Daftar hanya lewat situs resmi %s.", officialSite(*platform)),
			Why: "Hindari link pendaftaran yang dikirim lewat chat atau email pribadi.",
		}, stepNoUpfrontPay, stepReadPayRules)
	default:
		if len(found) > 0 {
			r.Advice = "Kami menemukan tanda bahaya, tapi belum cukup untuk menyarankan berhenti. Pastikan dulu sebelum kamu memberikan data pribadi, waktu, atau uang."
			r.Steps = fill(flagSteps, stepVerify, stepWrittenOffer)
		} else {
			r.Advice = "Kami tidak menemukan tanda bahaya di teks ini. Kamu bisa lanjut sambil memastikan beberapa hal di bawah."
			r.Steps = fill(nil, stepFindOfficial, stepNoSensitiveData, stepWrittenOffer)
		}
	}
	r.Basis = basis(found, platform, stats)
	return r
}

// stepsForMatches returns one step per pattern found, the pattern of the
// highest-weight phrase first, quoting the phrase as it was found.
func stepsForMatches(found []match) []Step {
	var steps []Step
	seen := map[Pattern]bool{}
	for _, m := range found {
		p := m.Keyword.Pattern
		ps, ok := patternSteps[p]
		if !ok || seen[p] {
			continue
		}
		seen[p] = true
		where := "Pesan ini"
		if !m.InInput {
			where = "Halaman lowongan ini"
		}
		steps = append(steps, Step{Do: ps.do, Why: ps.why(where, m.Keyword.Phrase)})
	}
	return steps
}

func take(steps []Step, n int) []Step {
	if len(steps) > n {
		return steps[:n]
	}
	return steps
}

// fill appends the extra steps until there are maxSteps.
func fill(steps []Step, extra ...Step) []Step {
	out := append([]Step{}, take(steps, maxSteps)...)
	for _, s := range extra {
		if len(out) >= maxSteps {
			break
		}
		out = append(out, s)
	}
	return out
}

func officialSite(p Platform) string {
	if len(p.Domains) > 0 {
		return p.Domains[0]
	}
	return p.Name
}

// basis says what the recommendation is based on, as facts the reader could
// check, and that it is not a judgement of any company.
func basis(found []match, platform *Platform, stats *ReportStats) string {
	var parts []string
	if len(found) > 0 {
		parts = append(parts, fmt.Sprintf("%d tanda bahaya di teksmu, dari daftar yang disusun dari pengalaman anggota IDNRemote", len(found)))
	} else {
		parts = append(parts, "tidak ada tanda bahaya di teksmu")
	}
	switch {
	case platform == nil:
		parts = append(parts, "belum ada laporan anggota tentang perusahaan ini")
	case stats == nil || stats.Total() == 0:
		parts = append(parts, fmt.Sprintf("belum ada laporan anggota tentang %s", platform.Name))
	case stats.Total() < minReports:
		parts = append(parts, fmt.Sprintf("baru %d laporan anggota tentang %s, belum cukup untuk dihitung", stats.Total(), platform.Name))
	default:
		parts = append(parts, fmt.Sprintf("%d laporan anggota IDNRemote tentang %s", stats.Total(), platform.Name))
	}
	return "Dasar saran ini: " + strings.Join(parts, ", dan ")
}
