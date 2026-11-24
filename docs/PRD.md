# Ekushia Product Requirements

| Status | Date | Source of truth |
| --- | --- | --- |
| Draft for team review | November 20, 2026 | This document |

Ekushia is a community-moderated directory of remote-work platforms for Indonesian talent. Members submit first-hand experiences with a platform, administrators moderate them, and each platform page summarizes the approved experiences next to objective signals. Ekushia shows evidence and never gives a verdict.

## Table of Contents

- [At a Glance](#at-a-glance)
- [Problem and Evidence](#problem-and-evidence)
- [Users and Goals](#users-and-goals)
- [Principles](#principles)
- [Shared Rules](#shared-rules)
  - [Platform Visibility](#platform-visibility)
  - [Report States](#report-states)
  - [Immutable Values](#immutable-values)
  - [Aggregates](#aggregates)
- [Public Website](#public-website)
  - [Directory](#directory)
  - [Platform Page](#platform-page)
  - [Submit Experience](#submit-experience)
  - [Red Flags](#red-flags)
  - [About and Right of Reply](#about-and-right-of-reply)
- [Administrator Application](#administrator-application)
  - [Moderation Queue](#moderation-queue)
  - [Review Report](#review-report)
  - [Manage Platforms](#manage-platforms)
  - [Manage Red Flags](#manage-red-flags)
- [Moderation Policy](#moderation-policy)
- [Data Model](#data-model)
- [API Rules](#api-rules)
- [Security, Privacy and Abuse](#security-privacy-and-abuse)
- [Non-goals for Version 1](#non-goals-for-version-1)
- [Success Metrics](#success-metrics)
- [Risks and Mitigations](#risks-and-mitigations)
- [Roadmap](#roadmap)
- [Technical Constraints](#technical-constraints)
- [Open Questions](#open-questions)
- [Appendix: Method Behind the Numbers](#appendix-method-behind-the-numbers)

## At a Glance

| Area | Version 1 decision |
| --- | --- |
| Scope | A directory of **platforms and companies** (AI-training marketplaces, freelance marketplaces, talent networks, payment services, EORs). Individual people are out of scope. |
| Content source | Member-submitted experience reports, moderated by administrators before they are public. Platform facts are written by administrators. |
| Verdicts | None. No "scam", "legit", stars or scores. Pages show counts, medians and approved stories. |
| Public URL | `/p/{slug}` per platform. `slug` is immutable once the platform is published. |
| Accounts | No member accounts. A submission needs no sign-in. PocketBase superuser provisions administrator accounts, as in IDNRemote. |
| Private data | Evidence files and contact details live in a separate collection that only administrators can read. |
| Stack | Go + PocketBase API Server, two SvelteKit apps (`public_web`, `admin_panel`), Docker Compose, the same conventions as IDNRemote. No queue or WhatsApp worker in version 1. |
| Language | Public UI in Bahasa Indonesia. Code, PRD and schema comments in English. |
| Time | Store UTC. Display `Asia/Jakarta` (WIB) in the admin app; the public site shows month and year only. |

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

| User | Goal | Ekushia gives them |
| --- | --- | --- |
| Job seeker considering a platform | Decide whether it is worth the time, data and money before signing up | A platform page with paid vs not-paid counts, payment methods, time to first payment, reported red flags and stories |
| Member with experience | Warn or reassure others without arguing in chat | A short form, moderation that protects them, an optional display name |
| Administrator | Stop answering the same question by hand and avoid legal exposure | A moderation queue, platform pages they control, and a written policy |
| Platform or company | Correct inaccurate information | A documented right of reply |

## Principles

1. **Evidence, not verdicts.** Every number shown is a count or median of approved reports. No page says "scam", "legit", "safe" or "trusted".
2. **First-hand only.** A report describes the reporter's own experience. Hearsay is rejected.
3. **Show disagreement.** Paid and not-paid experiences are shown side by side, newest first.
4. **Privacy by default.** Evidence and contact details are never public and never returned by a public API.
5. **Platforms, not people.** Version 1 never names an individual.

## Shared Rules

### Platform Visibility

A platform is public only when `status = published`. `draft` platforms are visible to administrators only. `archived` platforms disappear from the directory, but their page stays reachable by URL with an "archived" notice, so old links keep working.

### Report States

`moderation_status` is `pending`, `approved` or `rejected`.

- Every new report starts as `pending`. Only an administrator changes it.
- `pending → approved` makes it public and counts it in the aggregates.
- `pending → rejected` requires a `rejection_reason`. Rejected reports are never public.
- `approved → rejected` is allowed (for example after a right-of-reply review) and also requires a reason.
- A report has no draft state, and the reporter cannot edit it after submitting.

A report must reference an existing platform (`platform`) or propose a new one (`proposed_platform_name`), never both. A report with only `proposed_platform_name` cannot be approved until an administrator links it to a platform (see [Review Report](#review-report)).

### Immutable Values

- `platforms.slug` is lowercase `a-z0-9-`, unique, and cannot change after the platform is first published.
- `reports.consent` must be `true` on create and never changes.
- `reports.created_at` is the submission time and never changes. `experienced_at` is the month the reporter had the experience.

### Aggregates

Computed from **approved** reports of one platform. Computed on read in version 1 (data volume is small). Cache only if needed.

| Aggregate | Definition |
| --- | --- |
| Total reports | Count of approved reports |
| Outcome counts | Count per `outcome` (`paid`, `not_paid`, `in_process`, `rejected_by_platform`, `withdrew`) |
| Median days to first payment | Median of `days_to_first_payment` over reports with `outcome = paid` and a value. Hidden when fewer than 3 values. |
| Pay range | Min and max of `pay_amount` per (`pay_currency`, `pay_unit`). Hidden when fewer than 3 values for that pair. |
| Payment methods | Count per `payment_method` |
| Red flags | Count per red flag across approved reports, highest first |
| Latest report | Max `experienced_at` |

Show "Belum cukup data" instead of a statistic hidden by the minimum.

## Public Website

All public pages are in Bahasa Indonesia, responsive from 360px, and follow the accessibility rules IDNRemote uses: visible focus states, status never shown by color alone, and `aria-*` on tabs, filters and dialogs.

### Directory

Route `/`.

- A search box matches platform `name`, `aliases` and `category`, in the browser over the full published list (no pagination in version 1, same as IDNRemote).
- Filter chips by `category`.
- Sort options:
  - "Laporan terbanyak" (default)
  - "Laporan terbaru"
  - "Nama A–Z"
- Each platform card shows:
  - the name and category;
  - the parent company, if any;
  - total approved reports and the outcome counts in words and numbers ("8 dibayar · 3 tidak dibayar · 1 masih proses");
  - the latest report month;
  - up to three most-reported red flags as chips.
- A platform with zero approved reports shows "Belum ada laporan, jadilah yang pertama" and a link to the submit form.
- A persistent call to action, "Ceritakan pengalamanmu", links to `/submit`.

### Platform Page

Route `/p/{slug}`.

1. **Header:** name, category, `parent_company`, website link, last updated.
2. **About:** `description` and `how_it_works` (how to join, assessment, how work is assigned, how pay is calculated), written by administrators.
3. **Objective signals:** official domains (so readers can compare against the sender of an email), and links from `external_refs` (company registry, Glassdoor, Reddit, Trustpilot, official help page). Each link is labeled with its source, not a judgment.
4. **Community summary:** the [aggregates](#aggregates), outcome counts as a horizontal bar with numbers as text, payment methods, and red flags with counts.
5. **Experiences:** approved reports, newest `experienced_at` first, filterable by outcome. Each one shows:
   - the display name, or "Anggota komunitas";
   - the month and year;
   - the outcome and stage reached;
   - the work type and pay, if given;
   - the red flags met and the story;
   - an "Diedit moderator" note when `moderator_edited = true`.
6. **Disclaimer** (always visible): "Isi halaman ini adalah pengalaman anggota yang sudah dimoderasi, bukan penilaian Ekushia. Selalu lakukan riset sendiri."
7. Buttons: "Ceritakan pengalamanmu" (prefills the platform on `/submit`) and "Ajukan koreksi" (links to right of reply).

Return 404 for an unknown slug or a `draft` platform.

### Submit Experience

Route `/submit`, optionally `?platform={slug}`.

| Field | Required | Rule |
| --- | --- | --- |
| Platform | Yes | Pick a published platform, **or** choose "Platform belum ada" and type `proposed_platform_name` (2–80 chars) and an optional `proposed_platform_url` |
| Outcome | Yes | One of the outcome enum values, with Indonesian labels |
| Stage reached | Yes | `signed_up`, `assessment`, `got_work`, `got_paid` |
| Work type | No | Free text, max 80 chars (e.g. "AI trainer coding", "QA tester") |
| Experienced at | Yes | Month and year, not in the future, not before 2015 |
| Pay | No | `pay_amount` > 0, `pay_currency` (ISO 4217 from a short list: USD, IDR, EUR, GBP, SGD, AUD, JPY, MYR), `pay_unit` (`hour`, `task`, `month`, `project`) — all three or none |
| Payment method | No | Enum: `bank_transfer`, `paypal`, `wise`, `payoneer`, `airtm`, `crypto`, `platform_wallet`, `other` |
| Days to first payment | No | Integer 0–365 |
| Red flags met | No | Multi-select from published `red_flags` |
| Story | Yes | 80–3,000 chars, plain text |
| Display name | No | Max 40 chars; empty shows "Anggota komunitas" |
| Evidence | No | Up to 3 files, PNG/JPG/PDF, 5 MB each. **Private.** |
| Contact | No | WhatsApp number or email for verification. **Private.** |
| Consent | Yes | Checkbox: "Ini pengalaman saya sendiri, faktual, dan tidak menyebut data pribadi orang lain." |

After a successful submit, show: "Terima kasih. Laporanmu akan ditinjau moderator sebelum tampil." The submission creates the `reports` record and, when evidence or contact is given, one `report_private` record. Both are written by one server action so a failure leaves neither.

Validation errors are shown inline in Indonesian. The server enforces every rule again (see [API Rules](#api-rules)).

### Red Flags

Route `/red-flags`.

A checklist of red flags and green flags, from the `red_flags` collection grouped by `kind`. Each item has a short explanation, an anonymized real example and, for red flags, how many approved reports mention it. Seed content (administrators finalize the wording):

| Kind | Item |
| --- | --- |
| Red | Asked to pay before working (training, ticket, visa, certification, insurance) |
| Red | Recruiter writes from a free email domain (Gmail, Yahoo) or a domain that does not match the company |
| Red | Coding test asks you to run code, scripts or a repository on your own machine without a sandbox |
| Red | Asked for OTP, card number, KTP or bank login before a contract |
| Red | Platform accounts or "ready projects" sold by third parties |
| Red | Login page on a domain other than the platform's official domain |
| Red | Verified LinkedIn profile but the company cannot be traced (no registry, website or employees) |
| Red | Interview only by chat, with pressure to decide quickly |
| Green | Clear, detailed job description on an official channel |
| Green | Company traceable in a public registry, with a website and employees on LinkedIn |
| Green | Contract before work, payment terms in writing |

### About and Right of Reply

Route `/tentang`.

- What Ekushia is and is not (not a verdict, not legal advice).
- The [moderation policy](#moderation-policy) in plain Indonesian.
- **Right of reply:** a platform or company may email the contact address to correct facts or dispute a report. Administrators reply within 7 days, may add an administrator note to the platform page, or reject a report under the moderation policy. Every decision is logged in `moderation_log`.

## Administrator Application

Private, behind the VPN like the IDNRemote admin app. Administrator accounts have equal permissions.

### Moderation Queue

Home page `/`.

- The list of `pending` reports, oldest first, showing:
  - the platform name (or "Usulan: {proposed_platform_name}");
  - the outcome;
  - the submission time in WIB;
  - whether evidence or contact is attached;
  - the first 120 characters of the story.
- Tabs: Pending (default), Approved, Rejected.
- Counts per tab.

### Review Report

Route `/reports/{id}`.

- Shows every field, including `report_private` (evidence previews and contact).
- Actions:
  - **Approve:** only when `platform` is set and the platform is `published` or `draft`. If the platform is `draft`, the report becomes visible when the platform is published.
  - **Reject:** `rejection_reason` is required. Pick one of the policy reasons, with an optional note.
  - **Edit for privacy:** redact text in `story`, `work_type` or `display_name` only to remove personal data or names. Sets `moderator_edited = true`. Never changes the meaning.
  - **Link platform:** for a proposed platform, link to an existing one or create a `draft` platform prefilled from `proposed_platform_name` and `proposed_platform_url`.
- Every action writes a `moderation_log` entry (admin, action, reason, time).

### Manage Platforms

Route `/platforms`.

- List with status and report counts.
- Create and edit platforms.
- Change `status` between `draft`, `published` and `archived`.
- `slug` is editable only while the platform has never been published.
- Optional administrator note (`admin_note`) shown on the platform page, used for right-of-reply outcomes or factual updates such as "Platform ini berganti nama menjadi …".

### Manage Red Flags

Route `/red-flags`. Create, edit, reorder (`sort_order`) and unpublish red and green flags. A red flag referenced by reports cannot be deleted, only unpublished.

## Moderation Policy

An administrator **rejects** a report that:

1. is not first-hand ("kata teman saya …");
2. names or identifies a private individual, or includes personal data (phone, email, address, ID numbers) that cannot be redacted;
3. makes a criminal accusation ("penipu", "maling") instead of describing what happened;
4. is about a person rather than a platform or company;
5. is clearly promotional, spam or a duplicate of the same reporter's earlier report;
6. contradicts its own evidence.

An administrator **approves** a report that describes what happened with dates, amounts and steps, even when the outcome is negative. Approving does not mean Ekushia endorses the report.

Target: every report is reviewed within 3 days. The queue count is the main operational signal.

## Data Model

The full schema with enums and comments is in [`db_schema.dbml`](db_schema.dbml). Summary:

| Collection | Purpose | Public read |
| --- | --- | --- |
| `platforms` | Platform facts written by administrators | `status != draft` |
| `reports` | Member experiences | `moderation_status = approved` and platform not `draft` |
| `report_private` | Evidence files and contact, 1:1 with `reports` | Never |
| `red_flags` | Red and green flag reference list | `is_published = true` |
| `moderation_log` | Audit trail of administrator actions | Never |
| `admins` | Administrator auth collection | Never |

Public responses never include `rejection_reason`, `moderation_status` (implied), or any relation to `report_private`.

## API Rules

Only the API Server touches PocketBase. Frontends use the PocketBase JS SDK from the server side through `POCKETBASE_URL`, as in IDNRemote.

| Collection | list / view | create | update | delete |
| --- | --- | --- | --- | --- |
| `platforms` | Public: `status != "draft"`. Admins: all | Admins | Admins | Superuser only |
| `reports` | Public: `moderation_status = "approved" && platform.status != "draft"`. Admins: all | Public (see hook below) | Admins | Superuser only |
| `report_private` | Admins | Public, only together with its report (see hook) | Admins | Superuser only |
| `red_flags` | Public: `is_published = true`. Admins: all | Admins | Admins | Admins, only when unreferenced |
| `moderation_log` | Admins | Server only (hooks) | Never | Never |

**Create hook for `reports` (public):**

- Rejects any request that sets `moderation_status`, `rejection_reason`, `moderator_edited`, `reviewed_by` or `reviewed_at`. Uses the same pattern as IDNRemote `driver/request.go`, which rejects the fields a caller may not set.
- Forces `moderation_status = pending`.
- Validates every rule in [Submit Experience](#submit-experience) in the core, not only in the UI.

**Create hook for `report_private`:** the referenced report must be `pending`, created less than 10 minutes ago, and have no `report_private` yet. In practice the public web creates both from one server action.

**Rate limiting:** enable PocketBase rate limits on public creates, for example 5 report creates per IP per hour. Return a friendly Indonesian error.

## Security, Privacy and Abuse

- Evidence files are stored with PocketBase "protected" file access, so they are reachable only with an administrator file token.
- Strip EXIF metadata from uploaded images on the server.
- Contact details are deleted 90 days after the report is reviewed. The report itself stays.
- Honeypot field and rate limits on `/submit`. Add a CAPTCHA only if spam appears.
- `public_web` loads Google Analytics only when `PUBLIC_GA_MEASUREMENT_ID` is set, as in IDNRemote. Analytics never receives report content.
- Logs never contain story text, contact or evidence file names.

## Non-goals for Version 1

- Checking a single vacancy, recruiter email or offer message (a "checker"). This is the planned phase 2, decided after version 1 data.
- Reports about individual people.
- Member accounts, editing a submitted report, comments, votes or "helpful" buttons.
- Automatic signals (WHOIS, domain age, registry lookups). Administrators add links by hand in version 1.
- WhatsApp notifications, newsletters, public API.
- English UI.

## Success Metrics

Measured 90 days after launch.

| Metric | Target | Why |
| --- | --- | --- |
| Published platforms | ≥ 15 | Covers the platforms the community asks about most |
| Approved reports | ≥ 60 | Enough for medians on the top platforms |
| Platforms with ≥ 3 approved reports | ≥ 8 | Aggregates become visible |
| Median moderation time | ≤ 3 days | Keeps reporters motivated |
| Legitimacy questions in the WhatsApp group answered with an Ekushia link | ≥ 50% | The directory replaces repeated manual answers |
| Right-of-reply requests resolved within 7 days | 100% | Legal and trust safety |

## Risks and Mitigations

| Risk | Mitigation |
| --- | --- |
| **Defamation under UU ITE** (Law 11/2008 as last amended by Law 1/2024, Article 27A on attacking someone's honor or reputation) for statements about a company | No verdicts; first-hand reports only; criminal accusations rejected; companies and platforms only; documented right of reply; moderation log; legal review of the `/tentang` text before launch |
| Fake positive or negative reports by a platform or competitor | Moderation; optional evidence; duplicate checks; aggregates hide below 3 values; reports show month and year |
| Personal data leaks | Private collection, protected files, EXIF stripping, redaction, 90-day contact deletion |
| Too few reports at launch (empty pages) | Seed factual platform pages; invite members who already shared experiences in chat to submit their own reports; show the red-flag checklist, useful even with no reports |
| Moderation workload | Queue counts, policy reasons as presets, 3-day target; volume today is about 3 legitimacy messages a month (72 in 25 months) |
| Information gets stale | Show `experienced_at`, sort newest first, administrator note for platform changes |

## Roadmap

| Phase | Content | Exit criteria |
| --- | --- | --- |
| 0 | PRD, schema, pitch, team review | PRD approved |
| 1 | Static HTML mockups (`docs/mock/public_web`, `docs/mock/admin_panel`) | Mockups approved |
| 2 | Backend: migrations, rules, hooks, seeds, unit tests | `make test` and API-rule e2e pass |
| 3 | `public_web`: directory, platform page, submit, red flags, about | Manual flow submit → approve → visible works locally |
| 4 | `admin_panel`: login, queue, review, platforms, red flags | Moderation flow complete |
| 5 | Deploy (`deploy/ec2`), subdomain, legal review of copy, launch in the WhatsApp groups | Public URL live |
| 6 (later) | Vacancy and recruiter checker; automatic signals | Decided after 90-day metrics |

## Technical Constraints

- **Backend:** Go module under `backend/`, PocketBase extended in `cmd/api_server`, lightweight hexagonal layout (`core`, `driver`, `driven`), migrations in `driver/migrations`, adapters built with `NewXxx(XxxConfig)` and validated with a shared validator. Same conventions as IDNRemote's `CLAUDE.md`.
- **Frontends:** SvelteKit with adapter-node. Server-side PocketBase calls through `POCKETBASE_URL`. Tailwind.
- **Deploy:** Docker Compose in `deploy/local`, `deploy/e2e` and `deploy/ec2`, and a `Makefile` with `run`, `test`, `e2e` and `deploy`. No `.env` files: secrets come from the host environment.
- **Tests:**
  - Go unit tests for validation and aggregates.
  - e2e tests with the PocketBase JS SDK covering the API rules:
    - anonymous users can create a report but cannot read a pending report or `report_private`;
    - anonymous users cannot set `moderation_status`;
    - an approved report becomes visible;
    - a draft platform stays hidden.
- **Seeds:** factual platform records (name, website, category, parent company, external links) for Outlier, Mercor, micro1, AfterQuery, G2i, Mindrift, Toptal, Upwork, Airtm and withparallax, plus the red-flag list. **No reports are seeded from chat history**: those stories belong to members who did not consent to publication.

## Open Questions

1. Subdomain: `ekushia.idnremote.com` or a separate domain?
2. Who moderates, and how many administrators at launch?
3. Should IDNRemote vacancy pages link to the matching Ekushia platform page (by company name or domain)?
4. Is a legal review available before launch, and from whom?
5. Should reporters get an email when their report is reviewed (needs email sending, currently out of scope)?

## Appendix: Method Behind the Numbers

- **Source:** `_chat.txt`, a WhatsApp export, parsed line by line with the pattern `[dd/mm/yy, hh.mm.ss] Name: message`, continuation lines appended to the previous message. System lines (starting with U+200E, such as joins and leaves) are excluded.
- **Legitimacy messages (72 / 35):** first, messages under 1,500 characters matching these patterns (114 messages from 51 people), with word boundaries:
  - `legit`, `scam`, `penipu`, `nipu`, `modus`, `red flag`, `green flag`;
  - `aman/beneran/asli/valid/resmi` followed by `ga/gak/nggak/kah/gk` or `?`;
  - `dibayar beneran`, `dapet uang beneran`, `trusted`, `terpercaya`, `waspada`, `mencurigakan`, `sus`, `gmail`, `bayar dulu`, `biaya pendaftaran/admin/training`, `kartu kredit`, `otp`, `glassdoor`, `fomo.id`, `handelsregister`, `trustpilot`.

  Then every match was read, with surrounding messages checked when a match was ambiguous. 42 were dropped as off-topic: account OTP problems (7), scams unrelated to work such as mortgage, SMS and general fraud (12), promotions or ordinary vacancies (7), and other topics (16). The remaining 72 messages and the reason for each dropped one are in [`data/legitimacy-messages.md`](data/legitimacy-messages.md) and [`data/legitimacy-messages.csv`](data/legitimacy-messages.csv). Administrator accounts: "Riandy R", "Ghazlabs Geeks Agency", "Alfan Zain".
- **Platform mentions:** a case-insensitive substring count over all non-system messages, for example `outlier` gives 36 messages from 16 people.
- **Dated quotes:** cited by date and kept anonymous in this document. The original chat lines can be found by date in the export.
