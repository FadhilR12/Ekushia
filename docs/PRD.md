# Ekushia Product Requirements

| Status | Date | Source of truth |
| --- | --- | --- |
| Draft v2 for team review (restart) | November 24, 2026 | This document |

Ekushia is a vacancy checker for Indonesian remote-work talent. A job seeker pastes whatever they received: a link, a vacancy text, or a recruiter's message or email. Ekushia then recommends how careful they should be before continuing. The recommendation is built from red-flag phrases learned from the IDNRemote community and from members' first-hand reports. It is advice to the reader, never a verdict about a company.

## Table of Contents

- [At a Glance](#at-a-glance)
- [Problem and Evidence](#problem-and-evidence)
- [Users and Goals](#users-and-goals)
- [Principles](#principles)
- [User Flow](#user-flow)
- [Recommendation](#recommendation)
- [Keywords and Weights](#keywords-and-weights)
- [Reports](#reports)
- [Data Model](#data-model)
- [API](#api)
- [Security, Privacy and Abuse](#security-privacy-and-abuse)
- [Design](#design)
- [Non-goals for the MVP](#non-goals-for-the-mvp)
- [Success Metrics](#success-metrics)
- [Risks and Mitigations](#risks-and-mitigations)
- [Roadmap](#roadmap)
- [Open Questions](#open-questions)
- [Appendix: Method Behind the Numbers](#appendix-method-behind-the-numbers)

## At a Glance

| Area | MVP decision |
| --- | --- |
| What the user does | Pastes a link, a vacancy text, or a recruiter message, then presses "Cek". |
| What the user gets | One of three recommendation tiers, a plain advice sentence and up to three action steps, each with a checkable reason. |
| Score sources | Red-flag phrases whose weights are learned from members' reports, and the outcome mix of reports about a recognized platform. |
| Reports | Members submit experiences without an account. **Reports are never shown to the public**; the team uses them behind the scenes. |
| Admin | A private admin app, `admin_panel`: the team reviews reports, sets keyword weights and sees the check counts. Platforms stay in the PocketBase dashboard. |
| Verdicts | None. No "scam", "penipu", "legit" or "aman". |
| Stack | Go + PocketBase API Server with a hexagonal layout (as in IDNRemote), and two SvelteKit apps styled with Tailwind v4: `public_web` and the private `admin_panel`. |
| Look | The approved mockups in `docs/mock/`: dark, Geist Mono, a green accent, pill controls. |
| Language | UI in Bahasa Indonesia. Code, PRD and schema comments in English. |

## Problem and Evidence

Source: the export of the IDNRemote WhatsApp group "Belajar Kerja Remote Bareng Riandy", from November 15, 2024 to November 18, 2026: 11,991 messages from 566 people. See the [Appendix](#appendix-method-behind-the-numbers) for how each number was produced.

1. **Members keep asking whether a platform or vacancy is legitimate.** 72 messages from 35 people (32 members and the 3 administrator accounts) discuss whether a vacancy, platform or recruiter is legitimate; 63 of them come from members. The topic is not growing year over year (4 messages in late 2024, 41 in 2025 of which 19 come from one Outlier thread, 27 in 2026 up to November 18), but it keeps returning: it came up in 19 of the 25 months. All 72 messages, anonymized, are in [`data/legitimacy-messages.md`](data/legitimacy-messages.md).
2. **The same platforms come up again and again.** Outlier is mentioned in 36 messages by 16 people, Toptal in 15 by 8, Airtm in 7 by 5, and micro1, G2i, Mercor, Mindrift, AfterQuery and withparallax also appear. The question is almost always the same: *"legit? do they really pay? per hour or per month?"* (for example July 13, 2025 and December 9 and 12, 2025).
3. **Answers are scattered and contradict each other.** On May 18, 2025 a thread about Outlier ran from *"Scam itu"* to *"risikonya tetap ada, tapi totally scam gak juga"*, and on July 13, 2025 another member wrote *"legit dapet uang"*. An administrator had to calm the thread down. A newcomer cannot tell which experience is current or first-hand.
4. **Members have been hurt by real scam patterns:**
   - a coding test that runs malware (January 21, 2025; October 16, 2025);
   - a subscription scam that collects card data (May 18, 2025);
   - requests to pay up front for tickets, visas or certificates (June 18, 2026);
   - platform accounts sold for IDR 100k (March 12, 2026);
   - a fake login form (June 1, 2026);
   - recruiters using Gmail instead of a company domain (January 22, 2026).
5. **Trust today depends on a few people.** Administrators vouched for a person or company by hand at least four times (January 16 and 23, 2025; August 4, 2025; August 6, 2026). Members checked Glassdoor, fomo.id, Germany's Handelsregister, Reddit and LinkedIn articles one by one.
6. **The community already started the work by hand.** A member compiled a Red Flag / Green Flag checklist for remote jobs on February 23, 2026 and reminded the group of it on February 28, 2026. Ekushia turns that effort into a structured, searchable, persistent resource.

## Users and Goals

| User | Goal | What Ekushia gives them |
| --- | --- | --- |
| Job seeker | Decide quickly whether a vacancy or recruiter message deserves their time, data and money | A paste box, a three-tier recommendation and the reasons behind it |
| Member with experience | Warn others without arguing in chat | A short report form with no sign-in |
| Team (IDNRemote) | Stop answering the same question by hand | Reports and keyword weights in the admin app |

## Principles

1. **Recommendations, not verdicts.** The tier tells the reader how careful to be. It never labels a company, and every result says what it is based on.
2. **The community decides when it can.** A platform with enough recent reports gets its tier from them, whatever the text says. Without that, a text with no red flag is "Boleh lanjut", always with steps to verify, because the phrase list is what Ekushia knows.
3. **Learn from the community.** Phrase weights come from how often a phrase appears in members' bad experiences.
4. **Reports stay private.** Story text, contacts and pasted texts are never shown to the public or returned by a public API.
5. **Small first.** The MVP has a checker, a result and a report form, nothing else.

## User Flow

All screens are in Bahasa Indonesia and work from 360px wide.

1. **Beranda (`/`).** One centered paste box, like a search engine.
   - Placeholder: "Tempel link, teks lowongan, atau pesan recruiter…"
   - Button: "Cek".
   - Below it, a quiet link: "Punya pengalaman? Laporkan".
2. **Memeriksa.** After "Cek", a panel titled "Sedang memeriksa" shows the pasted text, an animated progress ring and four steps ("Membaca teks yang kamu tempel…", "Membuka link yang kamu kirim…", "Mencari tanda bahaya…", "Mencocokkan dengan pengalaman anggota…", "Langkah n dari 4"). It stays until every step was shown. Under reduced motion it rests.
3. **Hasil.** One short panel:
   - the tier label and an advice sentence;
   - "Yang perlu kamu lakukan": up to three steps, each an action in bold with its reason under it (see [Recommendation](#recommendation));
   - on "Tunda dulu" only, a box "Mau cari lowongan remote lain?" linking to idnremote.com in a new tab;
   - the basis line, ending "Ini saran untuk kamu, bukan penilaian terhadap perusahaan.";
   - text links "Cek lowongan lain" and "Ceritakan pengalamanmu" (no arrows).
   - An empty box shows "Tempel dulu link atau teks lowongannya." above the box, which turns red.
4. **Lapor (`/lapor`).** The report form (see [Reports](#reports)). On success: "Terima kasih, ceritamu sudah kami terima" with "Ceritamu membantu anggota lain lebih waspada. Kami tidak menampilkannya ke publik.", then "Cek lowongan lain" and "Ceritakan pengalaman lain".

The footer on every screen links to a short dialog, "Tentang & hak jawab". It explains what Ekushia is and is not, and gives the right of reply: a company may email the team to correct or dispute, and the team answers within 7 days.

## Recommendation

### Input handling

- **Normalize the input:** lowercase it and collapse whitespace.
- **Extract the URLs, domains and email addresses** in the input.
- **If the input is a link,** the server fetches the page and adds its visible text to the text being scanned. The fetch has a short timeout and a size cap, and refuses private addresses. If the fetch fails, the check continues with the link text only.
- **Recognize a platform** when the input mentions:
  - a domain or email domain listed in `platforms.domains`, or
  - a name or alias in `platforms.names`, as a whole word.

### Score

The score measures **how much caution is warranted**: higher means more caution.

```
score = Σ weight(k) for every active keyword k found in the text (each counted once)
      + community term, when a platform is recognized and has ≥ 3 counted reports from the last 12 months:
            + 2 × share_not_paid − 2 × share_paid
```

### Tiers

| Tier | Rule | Label | Advice |
| --- | --- | --- | --- |
| caution | score ≥ 3 | Tunda dulu | Pesan ini memuat beberapa tanda bahaya yang sering dilaporkan anggota. Jangan lanjut sebelum kamu memastikannya lewat kontak resmi perusahaan. |
| positive (community) | a recognized platform with ≥ 10 counted reports from the last 12 months: score < 1, ≥ 70% of them paid and ≤ 15% not paid | Boleh lanjut | Sebagian besar dari {m} anggota yang pernah mencoba {platform} menceritakan pengalaman yang baik. Kamu bisa lanjut, tetap dengan hati-hati. |
| positive (text) | no such platform: keyword score < 0.9 (30% of the caution threshold, so no red flag, as every phrase weighs ≥ 1.0) and the reports, if any (3–9), don't lean to not paid | Boleh lanjut | Kami tidak menemukan tanda bahaya di teks ini. Kamu bisa lanjut, tetap dengan hati-hati. |
| mixed | everything else | Periksa dulu | With a red flag: "Kami menemukan tanda bahaya, tapi belum cukup untuk menyarankan berhenti. Pastikan dulu sebelum kamu memberikan data pribadi, waktu, atau uang." With none, the platform's reports differ: "Pengalaman anggota tentang {platform} belum menunjukkan hasil yang jelas. Pastikan dulu sebelum kamu memberikan data pribadi, waktu, atau uang." |

**Worked examples** (weights from [Keywords and Weights](#keywords-and-weights)):

- *"Selamat, kamu lolos! Bayar biaya pendaftaran Rp150.000 lalu hubungi via Telegram."*
  - Keywords found: "biaya pendaftaran" (2.4, from 3 bad and 0 other reports) and "via telegram" (1.8, from 2 bad and 1 other).
  - Score 4.2 → **caution**.
- *"outlier.ai/experts"* with 12 counted Outlier reports, 8 paid and 3 not paid:
  - No keywords found.
  - Community term: 2 × 0.25 − 2 × 0.67 = −0.83.
  - Score −0.83, but only 67% paid and 25% not paid: the members disagree → **mixed**. A platform the community argues about is never shown as positive.
- *The same link with 12 reports, 10 paid, 1 not paid and 1 in process:*
  - Score 2 × 0.08 − 2 × 0.83 = −1.5; 83% paid, 8% not paid, 12 reports → **positive**.
- *An unknown company's vacancy text with no keyword:*
  - Keyword score 0 < 0.9, and no platform with enough reports → **positive** (text), with steps to verify.
- *The same text with one light red flag ("tugas ringan", 1.0):*
  - Keyword score 1.0 ≥ 0.9 → **mixed**.

### Steps shown (at most 3)

Each step is an action and a reason the reader could check. The copy lives in `backend/internal/api_server/core/copy.go`.

1. **One step per red-flag pattern found,** the pattern of the highest-weight phrase first. The reason quotes the phrase as found, often in English, and explains in Indonesian. Example: "Jangan transfer uang apa pun." / "Pesan ini meminta uang (“registration fee”). Perusahaan resmi tidak meminta uang dari pelamar." A phrase found only on the fetched page says "Halaman lowongan ini" instead of "Pesan ini".
2. **Then the tier's own steps:** caution closes with "Cari lowongan yang sama di situs resmi atau LinkedIn perusahaan."; positive from the community gives "Daftar hanya lewat situs resmi {domain}.", "Jangan bayar apa pun di awal.", "Baca aturan tarif dan jadwal pembayarannya."; positive from the text gives "Pastikan lowongan ini juga ada di situs resmi atau LinkedIn perusahaan.", "Jangan bayar apa pun di awal.", "Berikan data pribadi setelah ada kontrak."; mixed with no red flag gives "Pastikan lowongan ini juga ada di situs resmi atau LinkedIn perusahaan.", "Berikan data pribadi setelah ada kontrak.", "Minta penawaran kerja tertulis."
3. **The basis line** states the number of red flags found and the reports about a recognized platform ("baru {m} laporan anggota tentang {platform}, belum cukup untuk dihitung" under 3).

### Wording rules

- Never write "penipu", "scam", "legit", "aman" or "terpercaya" about a company or domain, and no "sinyal" wording.
- No paid/not-paid counts on the result screen; recommend actions instead.
- Never tell the reader to ask in the WhatsApp group: Ekushia exists so they don't have to.
- Every reason is a fact the reader could check.
- Status is never shown by color alone.

## Keywords and Weights

### Seed list

The team curates the starting phrases from two sources: the community data (`docs/data/legitimacy-messages.*`), mainly the members' red-flag checklist (messages 53 and 67) and the scam reports; and the indicator list in [`data/remote-job-scam-indicators.json`](data/remote-job-scam-indicators.json), curated as recorded in [`data/keyword-curation.md`](data/keyword-curation.md). Each phrase belongs to a pattern so similar phrases can be grouped. Remote vacancies are mostly in English, so every pattern has English phrases too (for example `registration fee`, `pay upfront`, `whatsapp only`, `credit card`, `clone the repo`); the Indonesian and English phrases of one pattern keep their own weights. The full seed list is `backend/internal/api_server/driver/command/seed.json`.

Phrases are matched on word boundaries, so `deposit` does not match "deposited"; a phrase starting with a symbol (`@gmail.com`) is matched as a substring on that side. Each phrase found counts once, also when it overlaps another phrase of its pattern ("telegram" and "interview via telegram" add up).

**Starting weight from severity:** critical 3.0 (alone enough for "Tunda dulu"), high 2.0, medium 1.0; an ambiguous phrase such as `deposit` or `npm install` starts one level lower. The weight job later replaces it with the weight learned from reports.

| Pattern | Weight | Examples (the full list is in `seed.json`) | Source |
| --- | --- | --- | --- |
| `pay_first` Pay before working | 3.0 | `biaya pendaftaran`, `transfer dulu`, `registration fee`, `refundable deposit` | #53, #67; upfront_payment |
| `run_code` Run unknown code | 3.0 | `clone the repo`, `install aplikasi meeting`, `download our interview app` | #13, #41, #53; malware_fake_tech_interview |
| `fake_check` Check for equipment | 3.0 | `we will send you a check`, `purchase equipment from our approved vendor`, `kami kirim cek` | fake_check_equipment |
| `task_scam` Paid tasks, top up to withdraw | 3.0 | `komisi per tugas`, `isi saldo`, `lucky order`, `negative balance` | task_scam |
| `money_mule` Pass on money or parcels | 3.0 | `receive and forward payments`, `sewa rekening`, `buy gift cards` | money_mule_reshipping |
| `sensitive_data` Sensitive data before a contract | 2.0 | `kode otp`, `foto ktp`, `credit card`, `selfie holding your id` | #23, #43; sensitive_data_early |
| `chat_only` Chat-only contact or interview | 2.0 | `telegram`, `whatsapp only`, `interview via telegram`, `tidak perlu video call` | checklist; chat_only_interview |
| `free_email` Free email domain | 2.0 | `@gmail.com`, `@yahoo.com`, `@proton.me` | #48–49; suspicious_email_domain |
| `too_good` Too good to be true | 2.0 | `unlimited income`, `tanpa modal`, `bisa sambil rebahan` | too_good_to_be_true |
| `urgency` Pressure to decide | 2.0 | `putuskan hari ini`, `offer expires today`, `slot terbatas` | checklist; urgency_pressure |
| `unsolicited` Contacted without applying | 2.0 | `we found your resume online`, `kami dapat nomor anda dari` | unsolicited_contact |
| `too_fast` No hiring process | 2.0 | `no interview needed`, `tanpa interview`, `you're hired` | too_fast_process |
| `sold_account` Accounts sold | 2.0 | `akun siap pakai`, `jual akun`, `joki` | March 12, 2026 account sale |
| `fake_login` Fake login | 2.0 | `login di sini`, `verify your account` | #65 |
| `vague_job` Vague job | 1.0 | `simple online tasks`, `tugas ringan` | vague_job_description |

### Weight from frequency

Weights are recomputed by a job **every hour**, **on demand** with "Perbarui bobot sekarang" in the admin app, and right after the team counts or uncounts a report or adds a phrase.

- Only **counted reports** are used: reports where `is_counted = true`, with at most one report per reporter (`reporter_hash`) per platform name.
- A **bad report** is one whose `outcome = not_paid`, or that ticks at least one red-flag pattern.
- For each keyword *k*:
  - a report's text is what the member received, their story and their "Hal lain" flag, matched like a check (word boundaries);
  - `bad_hits` = the number of counted bad reports whose text contains *k*;
  - `other_hits` = the number of the other counted reports that contain it.

```
weight(k) = 3 × (bad_hits + 1) / (bad_hits + other_hits + 2)      rounded to 1 decimal, range 0–3
```

How this behaves:
- **A phrase with no reports is worth 1.5 by the formula.** A phrase no counted report contains keeps its weight: the starting weight from severity (see Seed list), or its last learned weight when its reports were uncounted. A phrase the team adds starts at the weight of the severity they pick (critical 3.0, high 2.0, medium 1.0), like the seed. The Laplace smoothing keeps a weight from swinging on one report.
- **A phrase seen in 13 bad and 2 other reports gets 2.5.** A phrase common in paid reports sinks towards 0.
- **Manual override:** the team can set `weight_override` in the admin app, and it wins over the computed weight. Zero means unset; to silence a phrase the team turns `is_active` off. The hits and the computed weight belong to the job; the admin app can't change them.

### Phrases from the reports

The weight job also **suggests new phrases** from the counted reports. A suggestion is never used in a check until the team approves it in the admin app: a phrase from a member's free text could carry private data into a result's quoted reason, and a few fake reports could otherwise turn a company's name into a red flag.

- **Source:** only what the member received (`received_text`, the vacancy text or recruiter message), deduplicated like the weights.
- **Shape:** two words, or three words with no common word inside ("training fee", "send proof"). Single words are added by hand.
- **Evidence:** met in bad reports by **at least 2 different reporters**, and leaning bad: its learned weight is at least 2.0.
- **Never suggested:** words with digits, emails or links; a capitalized word inside a sentence (a person's or company's name); common Indonesian and English words at either end or inside; words of the known platforms and of the platform names in the reports; a phrase that already is a keyword or overlaps a pending or approved one; a phrase the team rejected.
- **Pattern guess:** the pattern the bad reports containing it ticked most, empty when none.
- **Cap:** 20 new suggestions per run, the most reported first.

In the admin app suggestions wait under **"Usulan baru"**. The team approves one with its pattern and weight (automatic or its own), or rejects it; a rejected phrase stays stored so it is never suggested again. Phrases the team adds by hand are approved at once.

## Reports

No sign-in. Route `/lapor`.

| Field | Required | Rule |
| --- | --- | --- |
| Platform or company name | Yes | 2–80 chars |
| Link or domain | No | Max 300 chars |
| What you received | No | The vacancy text or recruiter message, max 3,000 chars. This is the main source for phrase weights. |
| Outcome | Yes | `paid`, `not_paid`, `in_process`, `stopped` ("Saya menerima bayaran", "Saya tidak menerima bayaran", "Prosesnya masih berjalan", "Saya berhenti di tengah jalan") |
| Red-flag patterns met | No | All 15 patterns above, in a multi-select dropdown ("Pilih yang kamu alami"); the picks show as removable chips under it. Without JavaScript it still opens as a list of checkboxes. |
| Something else | No | The last option, "Hal lain yang tidak ada di daftar". Ticking it shows a text field (`other_flag`, max 200 chars), required while ticked. The team reads it to find new patterns. |
| Story | Yes | 30–2,000 chars, plain text |
| Contact | No | WhatsApp or email, private, for the team only |
| Consent | Yes | "Ini pengalaman saya sendiri dan sesuai kejadian. Saya paham cerita ini tidak ditampilkan ke publik dan dipakai untuk menyusun saran." |

Reports are **never public**. The team reads them in the admin app and can set `is_counted = false` for spam, duplicates or reports about a private person; nothing else in a report can be edited there.

## Data Model

The full schema is in [`db_schema.dbml`](db_schema.dbml). Summary:

| Collection | Purpose | Public access |
| --- | --- | --- |
| `platforms` | Seed list: name, aliases, domains, email domains | None (server-side only); admins read |
| `keywords` | Phrase, pattern, review state (pending, approved, rejected), hit counts, computed weight, optional override, active flag | None (server-side only); admins read, add, review and edit |
| `reports` | Member reports, incl. pasted text and contact | Create only, through `POST /api/reports`; admins read and count |
| `check_stats` | Daily counters per tier (no input text) | None; admins read |
| `admins` | Team accounts of the admin app (auth collection) | None; each admin reads only itself |

## API

Only the API Server touches PocketBase. `public_web` calls it from its server side.

| Route | Purpose |
| --- | --- |
| `POST /api/check` `{input}` | Returns `{tier, label, advice, steps[{do, why}], basis, showAltJobs}`. The input is **not stored** or logged. |
| `POST /api/reports` | Validates and stores a report. The response carries no private data. |
| `POST /api/admin/weights/recompute` | Admins only. Recomputes the weights now; returns `{keywords, learned, at}`. |

`admin_panel` signs in as a record of the `admins` auth collection and uses the PocketBase record API from its server side. API rules let admins read `reports`, `check_stats` and `platforms`, and create and update `keywords`; record hooks limit which fields they may change (`is_counted` on reports; `weight_override`, `is_active`, `pattern` and `review` on keywords, where a phrase is approved only with a pattern and never goes back to pending; `phrase`, `pattern`, `source` and a starting weight of 1, 2 or 3 on a new keyword, which is approved at once). Checks only look for approved, active keywords. The first admin comes from `ADMIN_EMAIL` / `ADMIN_PASS`; later admins are added by a superuser in the dashboard.

**Rate limits:** 30 checks and 5 reports per IP per hour, with a friendly Indonesian error; 10 recomputes per minute.

## Security, Privacy and Abuse

- **Checked inputs are never stored or logged.** Only the daily tier counters are kept.
- **`reporter_hash`** is a salted hash of IP and user agent, used only to count one reporter once. The raw IP is not stored.
- **Contacts** are deleted 90 days after the report is created, by a daily job (03:00 UTC).
- **The link fetcher:**
  - refuses private and loopback addresses;
  - has a 5-second timeout and a 1 MB cap;
  - never executes scripts.
- **Admin app:** private, not linked from the public web, behind its own sign-in (an httpOnly cookie). Report contacts are shown only there.
- **Spam defenses:** a honeypot field and rate limits on the report form. Add a CAPTCHA only if spam appears.

## Design

The look follows the approved mockups in `docs/mock/`: dark only. `public_web` builds it with Tailwind v4; the tokens are in `frontend/public_web/src/routes/layout.css` (`@theme`).

- **Colors:**
  - background `#090b0a`, panel `#101311`, text `#f4f0e8`;
  - muted `rgba(244,240,232,.64)`, line `rgba(244,240,232,.12)`;
  - accent `#8fbc8f` / `#b6d8a8`, error `#f3b6a8`.
- **Type:** Geist Mono for all text, Space Grotesk for the large title.
- **Shapes:** pill inputs and buttons; panels with a 1rem radius.
- **Loading:** the animated "Sedang memeriksa" panel (see User Flow). **Errors:** a message with an alert icon above its field, the field outlined in the error tone.
- **Motion:** buttons step on hover and press on click, underlines draw, the home screen enters once; all of it rests under reduced motion.

Tier colors are muted and always come with their label: caution uses the error tone, mixed uses amber, positive uses the green accent.

**Admin app** (`docs/mock/admin/`): the same tokens and header, built as a reading-and-deciding tool rather than a dashboard. A top header with three pages (Ringkasan, Laporan, Tanda bahaya), no sidebar; report text at about 72 characters a line; plain rows instead of cards. The one visual device is the weight scale on Tanda bahaya: a 0–3 track per phrase with the computed weight, the override when set, and the weight that is alone enough for "Tunda dulu". Tanda bahaya has two sections, "Usulan baru" (suggestions to review) and "Daftar tanda bahaya" (approved phrases), each with sortable columns (phrase, bad reports, weight, and the date for suggestions). On a report, the decision whether it is used ("Dipakai" / "Tidak dipakai", i.e. `is_counted`) comes first. The copy avoids internal terms: "jenis" for a pattern, "dipakai" for counted, "hasil akhir" for the outcome. Times are shown in WIB.

## Non-goals for the MVP

- Managing platforms in the admin app (the PocketBase dashboard is used for now).
- A public directory, platform pages, or public reports and stories.
- Technical signals: HTTPS, domain age, WHOIS, lookalike-domain detection, registry lookups.
- Member accounts, comments, votes.
- An English UI.

## Success Metrics

These are measured 90 days after launch:

- At least 1,000 checks.
- At least 100 reports, at least 30 of them with pasted text.
- At least 50% of the legitimacy questions in the WhatsApp group answered with an Ekushia check.
- No unresolved right-of-reply request older than 7 days.

## Risks and Mitigations

| Risk | Mitigation |
| --- | --- |
| **Defamation under UU ITE** (Law 11/2008 as last amended by Law 1/2024, Article 27A) | No verdicts, only advice to the reader. Neutral factual reasons. A basis line on every result. Reports never public. Right of reply. Legal review of the copy before launch. |
| Fake reports push keyword weights | One reporter counted once per platform, rate limits, Laplace smoothing, `is_counted` in the admin app, `weight_override` |
| A legitimate vacancy gets "caution" | Tier is advice, reasons are shown, and a common phrase used by legitimate vacancies sinks in weight as paid reports arrive. Right of reply. |
| Too few reports at launch | The seed weights work without reports. Invite the members from the chat to report their own experiences. |
| Personal data in pasted texts | Inputs not stored; reports private; contacts deleted after 90 days |

## Roadmap

| Phase | Content | Exit criteria |
| --- | --- | --- |
| 0 | This PRD v2, schema | Approved by the user |
| 1 | Static HTML mockups in `docs/mock/` (Beranda, Memeriksa, Hasil in 3 tiers, Lapor + success) | Mockups approved (done) |
| 2 | Backend: collections, seed, check route with the link fetcher, unit tests, report route, contact cleanup, weight job (done) | `make test` passes; the worked examples above reproduce |
| 3 | `public_web`: the check flow and the report form (done); `admin_panel`: reports, keywords, check counts | Paste → result and report → weight change work locally |
| 4 | Deploy, legal review, launch in the WhatsApp groups | Public URL live |
| 5 (later) | Admin app: manage platforms, admin accounts | Decided after 90-day metrics |

## Open Questions

1. Subdomain: `ekushia.idnremote.com` or a separate domain?
2. Is a legal review available before launch, and from whom?
3. Who in the team holds an admin account, reads the reports, and how often?
4. ~~Should the link fetcher be in the MVP?~~ Yes: the API Server fetches the first link (public addresses only, 5 s, 1 MB) and scans its visible text.

## Appendix: Method Behind the Numbers

- **Source:** `_chat.txt`, a WhatsApp export, parsed line by line with the pattern `[dd/mm/yy, hh.mm.ss] Name: message`, continuation lines appended to the previous message. System lines (starting with U+200E, such as joins and leaves) are excluded.
- **Legitimacy messages (72 / 35):** first, messages under 1,500 characters matching these patterns (114 messages from 51 people), with word boundaries:
  - `legit`, `scam`, `penipu`, `nipu`, `modus`, `red flag`, `green flag`;
  - `aman/beneran/asli/valid/resmi` followed by `ga/gak/nggak/kah/gk` or `?`;
  - `dibayar beneran`, `dapet uang beneran`, `trusted`, `terpercaya`, `waspada`, `mencurigakan`, `sus`, `gmail`, `bayar dulu`, `biaya pendaftaran/admin/training`, `kartu kredit`, `otp`, `glassdoor`, `fomo.id`, `handelsregister`, `trustpilot`.

  Then every match was read, with surrounding messages checked when a match was ambiguous. 42 were dropped as off-topic: account OTP problems (7), scams unrelated to work such as mortgage, SMS and general fraud (12), promotions or ordinary vacancies (7), and other topics (16). The remaining 72 messages and the reason for each dropped one are in [`data/legitimacy-messages.md`](data/legitimacy-messages.md) and [`data/legitimacy-messages.csv`](data/legitimacy-messages.csv). Administrator accounts: "Riandy R", "Ghazlabs Geeks Agency", "Alfan Zain".
- **Platform mentions:** a case-insensitive substring count over all non-system messages, for example `outlier` gives 36 messages from 16 people.
- **Dated quotes:** cited by date and kept anonymous in this document. The original chat lines can be found by date in the export.
