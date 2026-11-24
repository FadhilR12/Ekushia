# Keyword curation of `remote-job-scam-indicators.json`

The red-flag phrases in `backend/internal/api_server/driver/command/seed.json` come from two sources: the IDNRemote community data (`legitimacy-messages.*`) and [`remote-job-scam-indicators.json`](remote-job-scam-indicators.json). The second source has 19 categories of English and Indonesian indicators, summarized from LinkedIn, Reddit and Indonesian articles. This note records how it was turned into seed phrases on November 24, 2026.

## Rules

- **A phrase must be text that can appear in a vacancy or recruiter message.** Descriptions of a situation ("no website", "poor grammar", "few connections") cannot be matched in the pasted text, so they were left out.
- **Placeholders and alternatives were rewritten or dropped.** For example, "[big brand]" was dropped, and "beli voucher/gift card" became two phrases.
- **Words common in ordinary vacancies were left out**, so that real vacancies are not flagged. Examples: "mentor", "kindly", "start today", "you've been shortlisted", "no experience needed".
- **A long phrase whose core is already a seed phrase was dropped** to avoid duplicates. Phrases are matched as substrings on word boundaries, so "send a photo of your id" is covered by "photo of your id".
- **Each phrase starts at the weight of its category's severity:** critical 3.0, high 2.0, medium 1.0. A score of 3 or more gives "Tunda dulu". A critical phrase alone is enough; a high phrase needs another red flag.
- **An ambiguous phrase starts one level lower:** `deposit`, `starter kit`, `npm install`, `app optimization`, `data optimization` and `product optimization` start at 2.0.
- **Every phrase found counts in the score**, also when phrases of one pattern overlap: "interview via telegram" matches both `interview via telegram` and `telegram` (2.0 + 2.0).

## Categories to patterns

| Source category | Severity | Ekushia pattern | Weight |
| --- | --- | --- | --- |
| upfront_payment | critical | `pay_first` | 3.0 |
| malware_fake_tech_interview | critical | `run_code` | 3.0 |
| fake_check_equipment | critical | `fake_check` (new) | 3.0 |
| task_scam | critical | `task_scam` (new) | 3.0 |
| money_mule_reshipping | critical | `money_mule` (new) | 3.0 |
| sensitive_data_early | high | `sensitive_data` | 2.0 |
| chat_only_interview | high | `chat_only` | 2.0 |
| suspicious_email_domain | high | `free_email` | 2.0 |
| too_good_to_be_true | high | `too_good` (new) | 2.0 |
| urgency_pressure | high | `urgency` (new); "putuskan hari ini" and "decide today" moved here from `chat_only` | 2.0 |
| unsolicited_contact | high | `unsolicited` (new) | 2.0 |
| too_fast_process | high | `too_fast` (new) | 2.0 |
| vague_job_description | medium | `vague_job` (new) | 1.0 |
| impersonation | high | skipped: placeholders, or brand names that appear in ordinary vacancies | none |
| no_digital_footprint | high | skipped: describes the company, not the text | none |
| fake_recruiter_profile | medium | skipped: describes a profile, not the text | none |
| poor_communication | low | skipped: describes the writing style | none |
| fake_remote_label | low | skipped: wastes time but asks for nothing; descriptions | none |
| ghost_job | low | skipped: describes the posting history | none |

The community patterns `sold_account` and `fake_login` keep their phrases and start at 2.0.

## Source phrases not taken, by reason

**Covered by a shorter seed phrase.** These are still matched:
- will be refunded with your first paycheck, pay for your own laptop from our vendor
- App Optimization Agent, Data Optimization Specialist
- passive income job, work only 1-2 hours a day, flexible hours, unlimited income
- our HR will contact you on Telegram, klik link wa.me
- send a photo of your ID, bank login for direct deposit, credit card for verification
- kirim foto KTP, kirim nomor rekening dan PIN, kirim kode OTP, data kartu kredit
- run npm install and start the project, update driver kamera untuk interview
- @gmail.com recruiter
- quality control from home (repackage and ship), beli voucher/gift card

**Common in ordinary vacancies.** Left out to avoid flagging real jobs:
- nanti dikembalikan, akan di-refund, overpayment
- rate products, product reviewer, boost ratings, USDT, hotel reviews, movie ratings
- kerja paruh waktu, part time online, tugas sederhana, misi, tugas berbayar, mentor, resepsionis, simpel job, kerja dari HP, komisi 30%
- financial assistant, transfer agent, package inspector, personal assistant to CEO
- no experience needed, no experience required, hired immediately, open to everyone worldwide, rapid career advancement, langsung kerja, langsung diterima, dibayar harian
- you've been shortlisted, limited slots, start today, confidential position, segera daftar, kamu terpilih, selamat anda lolos, jangan sampai ketinggalan
- saya HRD dari, start tomorrow
- web3 / crypto startup, blockchain developer high salary
- mitra resmi, anak perusahaan, agensi resmi, mengatasnamakan Shopee/Tokopedia/Jobstreet, on behalf of Amazon, Edelman company, partnered with Indeed

**Amounts that vary in every message.** Too specific to match:
- earn $1,000 weekly working 2 hours a day, $5K/week, $50+/hour entry level, $100 an hour, we chose you out of 2,000 applicants

**Descriptions or placeholders, not text.** These cannot be matched:
- Teams chat only (no video), random text job offer, Hi, I'm a recruiter from [big company], lowongan dari nomor tidak dikenal, offer letter after one chat
- routing number before offer, NPWP sebelum kontrak
- take-home coding task from GitHub repo, fix a bug in our repo within 1 hour, private repo invite from unknown recruiter
- company-careers.com, company-hr.com, companyjobs.net, company-recruitment.org, misspelled company domain, reply-to differs from sender, email HRD pakai gmail, domain mirip perusahaan, email tanpa tanda tangan resmi
- [big brand] variants
- everything under no_digital_footprint, fake_recruiter_profile, poor_communication, fake_remote_label and ghost_job
- various tasks, data entry clerk (high pay), customer service rep (no details), no company info, no salary range, no clear responsibilities, generic job title, copy-paste listing, deskripsi tidak jelas, tidak disebut nama perusahaan

Some skipped indicators are worth a later, non-text check: a lookalike domain, a recently created website, or a link missing from the official careers page. They are listed as non-goals of the MVP (PRD, Non-goals).
