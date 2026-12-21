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

## Deploy

On the VPS, once:

```sh
cp deploy/production/.env.example deploy/production/.env   # then fill in every value
chmod 600 deploy/production/.env
```

Then, for every release:

```sh
git pull && make deploy
```

| Service | Port | Reachable from |
| --- | --- | --- |
| public_web | 7986 | The internet, through nginx: https://ekushia.fadhilr.com |
| admin_panel | 7987 | The VPS only, through the tunnel |
| api_server | 7988 | The VPS only, through the tunnel |

nginx on the VPS ends the HTTPS and proxies to `127.0.0.1:7986`. It must pass the reader's IP, which the rate limits and the reporter hash use:

```nginx
proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
```

Open the tunnel from your own computer, then use http://localhost:7987 (admin panel) and http://localhost:7988/_/ (PocketBase dashboard):

```sh
ssh -N -L 7987:127.0.0.1:7987 -L 7988:127.0.0.1:7988 <user>@54.179.59.79
```

The accounts in `.env` are created only on the first start. Change the passwords in the dashboard afterwards.

## Env

| Service | Variable | Purpose |
| --- | --- | --- |
| api_server | `PORT` | Port of `serve` (Docker entrypoint) |
| api_server | `SUPERUSER_EMAIL`, `SUPERUSER_PASS` | First dashboard account, created by the migration |
| api_server | `REPORTER_SALT` | Required. Salts the hash of IP and user agent that counts one reporter once; a long random value in production |
| api_server | `SEED_DATA` | `true` runs the migrations and the seed before serving (local only); `lists` does the same without the sample reports (production) |
| public_web | `ADDRESS_HEADER`, `XFF_DEPTH` | adapter-node settings that read the reader's IP behind nginx (production) |
| public_web | `API_SERVER_URL` | Where the public web's server calls `POST /api/check` |
| public_web | `PUBLIC_GA_ID` | Optional. Google Analytics 4 measurement ID (`G-...`); while empty, no analytics tag is loaded. Read the visits in Google Analytics (the admin panel links to it as "Analitik") |
| public_web, admin_panel | `PORT`, `ORIGIN` | adapter-node settings. `ORIGIN` must be the address in the browser, or every form gets a 403 |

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
├── deploy/{build,local,production}/
├── docs/
└── Makefile
```
