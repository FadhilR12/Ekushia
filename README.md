# Ekushia

Ekushia is a vacancy checker for Indonesian remote-work talent. A job seeker pastes a link, a vacancy text or a recruiter's message, and Ekushia recommends how careful to be before continuing, with concrete next steps. The recommendation comes from red-flag phrases (Indonesian and English) learned from the IDNRemote community and from members' reports. It is advice to the reader, never a verdict about a company.

> **Status:** MVP of the check flow (Beranda → Memeriksa → Hasil). The report form is next. Start with [`docs/PRD.md`](docs/PRD.md).

## Demo

Check a vacancy (Cek lowongan):

![Checking a vacancy](docs/cek_lowongan.gif)

Share an experience with a platform (Ceritakan pengalaman):

![Sharing an experience](docs/ceritakan_pengalaman.gif)

## Run locally

With Docker:

```sh
make run
```

- Public web: http://localhost:7986
- PocketBase dashboard: http://localhost:7988/_/ (superuser in `deploy/local/docker-compose.yml`)

Without Docker (Go 1.27 and Node 24):

```sh
make dev-api                                   # API Server on :7988, migrated and seeded
cd frontend/public_web && npm install && cd -  # once
make dev-web                                   # public web dev server
```

Tests: `make test`.

## Env

| Service | Variable | Purpose |
| --- | --- | --- |
| api_server | `PORT` | Port of `serve` (Docker entrypoint) |
| api_server | `SUPERUSER_EMAIL`, `SUPERUSER_PASS` | First dashboard account, created by the migration |
| api_server | `REPORTER_SALT` | Required. Salts the hash of IP and user agent that counts one reporter once; a long random value in production |
| api_server | `SEED_DATA` | `true` runs the migrations and the seed before serving (local only) |
| public_web | `API_SERVER_URL` | Where the public web's server calls `POST /api/check` |
| public_web | `PORT`, `ORIGIN` | adapter-node settings |

The API Server trusts `X-Forwarded-For` for its rate limit (30 checks per IP per hour), so it must only be reachable from the public web's server, never from the internet directly.

## Seed data

`api_server seed` adds the known platforms, about 200 red-flag phrases in 15 patterns (starting weight from severity, see [`docs/data/keyword-curation.md`](docs/data/keyword-curation.md)) and 12 **sample** Outlier reports (8 paid, 3 not paid, 1 in process). With the positive rule (≥ 10 recent reports, ≥ 70% paid, ≤ 15% not paid) they give "Periksa dulu", like a platform the community argues about. Re-running it updates the seeded phrases that no report or team override has touched yet. Delete the samples before launch:

```sh
./api_server seed --remove-samples
```

## Documents

| File | Content |
| --- | --- |
| [`docs/PRD.md`](docs/PRD.md) | Product requirements, the source of truth for behavior |
| [`docs/db_schema.dbml`](docs/db_schema.dbml) | PocketBase collections, enums and rules |
| [`docs/mock/`](docs/mock/) | Approved HTML mockups: `index.html` (check flow), `lapor.html` (report form) |
| [`docs/pitch/`](docs/pitch/) | Team pitch in three images (Bahasa Indonesia) |
| [`CLAUDE.md`](CLAUDE.md) | Architecture and code conventions |

## Structure

```
Ekushia/
├── backend/                  # Go + PocketBase, hexagonal (as in ../idnremote)
│   ├── cmd/api_server/
│   └── internal/api_server/{core,driver,driven}/
├── frontend/public_web/      # SvelteKit + Tailwind
├── deploy/{build,local}/
├── docs/
└── Makefile
```
