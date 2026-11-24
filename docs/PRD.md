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
| What the user gets | One of three recommendation tiers plus two or three short reasons. |
| Score sources | Red-flag phrases whose weights are learned from members' reports, and the outcome mix of reports about a recognized platform. |
| Reports | Members submit experiences without an account. **Reports are never shown to the public**; the team uses them behind the scenes. |
| Admin | No admin app in the MVP. The team uses the built-in PocketBase dashboard. |
| Verdicts | None. No "scam", "penipu", "legit" or "aman". |
| Stack | Go + PocketBase API Server with a hexagonal layout (as in github-user-analyzer and IDNRemote), and one SvelteKit app, `public_web`. |
| Look | ContribReady: dark, Geist Mono, a green accent, pill controls. |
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
| Team (IDNRemote) | Stop answering the same question by hand | Reports and keyword weights in the PocketBase dashboard |

## Principles

1. **Recommendations, not verdicts.** The tier tells the reader how careful to be. It never labels a company, and every result says what it is based on.
2. **No signal is not a green light.** Finding no red-flag phrase does not make a vacancy look good. A positive tier needs community evidence.
3. **Learn from the community.** Phrase weights come from how often a phrase appears in members' bad experiences.
4. **Reports stay private.** Story text, contacts and pasted texts are never shown to the public or returned by a public API.
5. **Small first.** The MVP has a checker, a result and a report form, nothing else.

## User Flow

All screens are in Bahasa Indonesia and work from 360px wide.

1. **Beranda (`/`).** One centered paste box, like a search engine.
   - Placeholder: "Tempel link, teks lowongan, atau pesan recruiter…"
   - Button: "Cek".
   - Below it, a quiet link: "Punya pengalaman? Laporkan".
2. **Memeriksa.** After "Cek", one plain state box reads "Memeriksa…". There are no phases and no animation.
3. **Hasil.** One short panel:
   - the tier label and its advice;
   - two or three reasons (see [Recommendation](#recommendation));
   - the basis line: "Berdasarkan {n} frasa dan {m} laporan anggota. Ini rekomendasi, bukan penilaian terhadap perusahaan mana pun.";
   - links "Cek lagi" and "Laporkan pengalaman".
4. **Lapor (`/lapor`).** The report form (see [Reports](#reports)). On success: "Terima kasih. Laporanmu membantu anggota lain lebih waspada."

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
      + community term, when a platform is recognized and has ≥ 3 counted reports:
            + 2 × share_not_paid − 2 × share_paid
```

### Tiers

| Tier | Rule | Label | Advice |
| --- | --- | --- | --- |
| caution | score ≥ 3 | Banyak sinyal waspada | Sebaiknya tunda dan verifikasi lewat kanal resmi sebelum melanjutkan. |
| positive | score < 1 **and** a recognized platform with ≥ 3 counted reports, ≥ 60% of them paid | Sinyal cenderung positif | Lanjutkan dengan kehati-hatian biasa. Tetap jangan membayar apa pun di depan. |
| mixed | everything else | Sinyal belum meyakinkan | Periksa lebih teliti sebelum memberikan data pribadi, waktu, atau uang. |

**Worked examples** (weights from [Keywords and Weights](#keywords-and-weights)):

- *"Selamat, kamu lolos! Bayar biaya pendaftaran Rp150.000 lalu hubungi via Telegram."*
  - Keywords found: "biaya pendaftaran" (2.4, from 3 bad and 0 other reports) and "via telegram" (1.8, from 2 bad and 1 other).
  - Score 4.2 → **caution**.
- *"outlier.ai/experts"* with 12 counted Outlier reports, 8 paid and 3 not paid:
  - No keywords found.
  - Community term: 2 × 0.25 − 2 × 0.67 = −0.83.
  - Score −0.83, and the platform has ≥ 3 reports with 67% paid → **positive**.
- *An unknown company's vacancy text with no keyword:*
  - Score 0, but there is no community evidence → **mixed**.

### Reasons shown (at most 3, in this order)

1. **The highest-weight keywords found,** as neutral facts. Example: "Teks memuat frasa 'biaya pendaftaran', yang muncul di 3 laporan anggota yang tidak dibayar."
2. **The community summary for a recognized platform.** Example: "12 laporan anggota tentang Outlier: 8 dibayar, 3 tidak dibayar, 1 masih proses." When there are fewer than 3 reports: "Baru {m} laporan anggota tentang {platform}, belum cukup untuk dihitung."
3. **When nothing was found:** "Tidak ditemukan frasa red flag dari daftar kami. Ini bukan jaminan; tetap cek kanal resmi perusahaan."

### Wording rules

- Never write "penipu", "scam", "legit", "aman" or "terpercaya" about a company or domain.
- Every reason is a fact the reader could check.
- Status is never shown by color alone.

## Keywords and Weights

### Seed list

The team curates the starting phrases from the community data (`docs/data/legitimacy-messages.*`), mainly the members' red-flag checklist (messages 53 and 67) and the scam reports. Each phrase belongs to a pattern so similar phrases can be grouped.

| Pattern | Seed phrases (lowercase, matched as substrings) | Source in the data |
| --- | --- | --- |
| Pay before working | `biaya pendaftaran`, `biaya admin`, `biaya training`, `bayar dulu`, `transfer dulu`, `deposit`, `depo saldo`, `registration fee` | #53 "diminta depo saldo dulu atau transfer dana", #67 "jangan pernah mau keluar duit … tiket, visa, certification, insurance" |
| Sensitive data before a contract | `kode otp`, `nomor kartu`, `kartu kredit`, `foto ktp`, `kartu keluarga` | #23 subscription scam with card data, #43 KTP/KK |
| Run unknown code | `clone repo`, `jalankan script`, `npm install`, `install aplikasi meeting` | #13, #41 coding-test malware, #53 "install program meeting yang asing" |
| Off-platform chat only | `via telegram`, `hanya via whatsapp`, `chat only`, `putuskan hari ini` | scam reports and the checklist |
| Free email domain | `@gmail.com`, `@yahoo.com`, `@outlook.com` | #48–49 recruiter using Gmail |
| Accounts sold | `akun siap pakai`, `jual akun`, `joki` | March 12, 2026 account sale |
| Fake login | `login di sini`, `verifikasi akun anda` | #65 fake login form |

### Weight from frequency

Weights are recomputed by a job **every hour**, and **on demand** from the dashboard.

- Only **counted reports** are used: reports where `is_counted = true`, with at most one report per reporter (`reporter_hash`) per platform name.
- A **bad report** is one whose `outcome = not_paid`, or that ticks at least one red-flag pattern.
- For each keyword *k*:
  - `bad_hits` = the number of counted bad reports whose text contains *k*;
  - `other_hits` = the number of the other counted reports that contain it.

```
weight(k) = 3 × (bad_hits + 1) / (bad_hits + other_hits + 2)      rounded to 1 decimal, range 0–3
```

How this behaves:
- **A brand-new phrase starts at 1.5.** The Laplace smoothing keeps it from swinging on one report.
- **A phrase seen in 13 bad and 2 other reports gets 2.5.** A phrase common in paid reports sinks towards 0.
- **Manual override:** the team can set `weight_override` in the dashboard, and it wins over the computed weight. Later, setting weights is the admin's job.

## Reports

No sign-in. Route `/lapor`.

| Field | Required | Rule |
| --- | --- | --- |
| Platform or company name | Yes | 2–80 chars |
| Link or domain | No | Max 300 chars |
| What you received | No | The vacancy text or recruiter message, max 3,000 chars. This is the main source for phrase weights. |
| Outcome | Yes | `paid`, `not_paid`, `in_process`, `stopped` ("Dibayar", "Tidak dibayar", "Masih proses", "Saya berhenti") |
| Red-flag patterns met | No | Multi-select of the patterns above |
| Story | Yes | 30–2,000 chars, plain text |
| Contact | No | WhatsApp or email, private, for the team only |
| Consent | Yes | "Ini pengalaman saya sendiri dan faktual. Saya paham laporan ini tidak ditampilkan ke publik dan dipakai untuk menyusun rekomendasi." |

Reports are **never public**. The team reads them in the PocketBase dashboard and can set `is_counted = false` for spam, duplicates or reports about a private person. A later admin app replaces this.

## Data Model

The full schema is in [`db_schema.dbml`](db_schema.dbml). Summary:

| Collection | Purpose | Public access |
| --- | --- | --- |
| `platforms` | Seed list: name, aliases, domains, email domains | None (server-side only) |
| `keywords` | Phrase, pattern, hit counts, computed weight, optional override, active flag | None (server-side only) |
| `reports` | Member reports, incl. pasted text and contact | Create only, through `POST /api/reports` |
| `check_stats` | Daily counters per tier (no input text) | None |

## API

Only the API Server touches PocketBase. `public_web` calls it from its server side.

| Route | Purpose |
| --- | --- |
| `POST /api/check` `{input}` | Returns `{tier, label, advice, reasons[], basis}`. The input is **not stored**. |
| `POST /api/reports` | Validates and stores a report. The response carries no private data. |

**Rate limits:** 30 checks and 5 reports per IP per hour, with a friendly Indonesian error.

## Security, Privacy and Abuse

- **Checked inputs are never stored or logged.** Only the daily tier counters are kept.
- **`reporter_hash`** is a salted hash of IP and user agent, used only to count one reporter once. The raw IP is not stored.
- **Contacts** are deleted 90 days after the report is created.
- **The link fetcher:**
  - refuses private and loopback addresses;
  - has a 5-second timeout and a 1 MB cap;
  - never executes scripts.
- **Spam defenses:** a honeypot field and rate limits on the report form. Add a CAPTCHA only if spam appears.

## Design

The look follows ContribReady (`../ContribReady/docs/mock/DESIGN.md`, `frontend/src/app.css`): dark only, plain CSS with no CSS framework.

- **Colors:**
  - background `#090b0a`, panel `#101311`, text `#f4f0e8`;
  - muted `rgba(244,240,232,.64)`, line `rgba(244,240,232,.12)`;
  - accent `#8fbc8f` / `#b6d8a8`, error `#f3b6a8`.
- **Type:** Geist Mono for all text, Space Grotesk for the large title.
- **Shapes:** pill inputs and buttons; panels with a 1rem radius.
- **Loading and error states:** plain boxes, no spinner.

Tier colors are muted and always come with their label: caution uses the error tone, mixed uses amber, positive uses the green accent. The final visual may change when the user sends another reference.

## Non-goals for the MVP

- An admin app (the PocketBase dashboard is used instead).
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
| Fake reports push keyword weights | One reporter counted once per platform, rate limits, Laplace smoothing, `is_counted` in the dashboard, `weight_override` |
| A legitimate vacancy gets "caution" | Tier is advice, reasons are shown, and a common phrase used by legitimate vacancies sinks in weight as paid reports arrive. Right of reply. |
| Too few reports at launch | The seed weights work without reports. Invite the members from the chat to report their own experiences. |
| Personal data in pasted texts | Inputs not stored; reports private; contacts deleted after 90 days |

## Roadmap

| Phase | Content | Exit criteria |
| --- | --- | --- |
| 0 | This PRD v2, schema | Approved by the user |
| 1 | Static HTML mockups in `docs/mock/` (Beranda, Memeriksa, Hasil in 3 tiers, Lapor + success) | Mockups approved |
| 2 | Backend: collections, seed, check and report routes, weight job, unit tests | `make test` passes; the worked examples above reproduce |
| 3 | `public_web` | Paste → result and report → weight change work locally |
| 4 | Deploy, legal review, launch in the WhatsApp groups | Public URL live |
| 5 (later) | Admin app: review reports, set weights, manage platforms | Decided after 90-day metrics |

## Open Questions

1. Subdomain: `ekushia.idnremote.com` or a separate domain?
2. Is a legal review available before launch, and from whom?
3. Who in the team reads the reports in the dashboard, and how often?
4. Should the link fetcher be in the MVP, or should links be matched only by domain at first?

## Appendix: Method Behind the Numbers

- **Source:** `_chat.txt`, a WhatsApp export, parsed line by line with the pattern `[dd/mm/yy, hh.mm.ss] Name: message`, continuation lines appended to the previous message. System lines (starting with U+200E, such as joins and leaves) are excluded.
- **Legitimacy messages (72 / 35):** first, messages under 1,500 characters matching these patterns (114 messages from 51 people), with word boundaries:
  - `legit`, `scam`, `penipu`, `nipu`, `modus`, `red flag`, `green flag`;
  - `aman/beneran/asli/valid/resmi` followed by `ga/gak/nggak/kah/gk` or `?`;
  - `dibayar beneran`, `dapet uang beneran`, `trusted`, `terpercaya`, `waspada`, `mencurigakan`, `sus`, `gmail`, `bayar dulu`, `biaya pendaftaran/admin/training`, `kartu kredit`, `otp`, `glassdoor`, `fomo.id`, `handelsregister`, `trustpilot`.

  Then every match was read, with surrounding messages checked when a match was ambiguous. 42 were dropped as off-topic: account OTP problems (7), scams unrelated to work such as mortgage, SMS and general fraud (12), promotions or ordinary vacancies (7), and other topics (16). The remaining 72 messages and the reason for each dropped one are in [`data/legitimacy-messages.md`](data/legitimacy-messages.md) and [`data/legitimacy-messages.csv`](data/legitimacy-messages.csv). Administrator accounts: "Riandy R", "Ghazlabs Geeks Agency", "Alfan Zain".
- **Platform mentions:** a case-insensitive substring count over all non-system messages, for example `outlier` gives 36 messages from 16 people.
- **Dated quotes:** cited by date and kept anonymous in this document. The original chat lines can be found by date in the export.
