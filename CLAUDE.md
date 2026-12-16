# Ekushia

Vacancy checker for Indonesian remote-work talent (IDNRemote community). The product spec is `docs/PRD.md`; the schema is `docs/db_schema.dbml`; the approved look is `docs/mock/` (admin app: `docs/mock/admin/`). Update the three together.

## Layout

- `backend/`: Go + PocketBase API Server, its own `go.mod` (Go 1.27, PocketBase v0.40).
- `frontend/public_web/`: SvelteKit 2, Svelte 5 runes, TypeScript, Tailwind v4, adapter-node.
- `frontend/admin_panel/`: the private admin app, same stack plus the PocketBase JS SDK, called only server-side; signs in as an `admins` record (httpOnly `pb_auth` cookie).
- `deploy/build/<service>/Dockerfile`, `deploy/local/docker-compose.yml`, `deploy/production/docker-compose.yml` (VPS; only the public web is public, through nginx).
- `Makefile`: `make run` (Docker), `make deploy` (on the VPS), `make test`, `make dev-api`, `make dev-web`, `make dev-admin`.

## Backend architecture (hexagonal, same as ../idnremote)

- `internal/api_server/core/`: `model.go` (entities, field-name constants), `ports.go` (driven ports), `service.go` (`Service`, `ServiceConfig`, `NewService`), `request.go`, `error.go`, plus pure logic (`scan.go`, `score.go`) and the result copy (`copy.go`). Core never imports PocketBase.
- `internal/api_server/driven/`: adapters for the ports (`storage/pocketbase`, `fetcher`).
- `internal/api_server/driver/`: PocketBase routes (`api.go`, `rest.go`, `error.go`), Go migrations and the `seed` command. Migrations and the seed write records directly and are not hexagonal.
- Only `cmd/api_server/main.go` wires driven, core and driver, and reads the env.
- Admin access uses PocketBase itself: `admins` API rules in the migrations, field allow-lists in `driver/hooks.go`, custom admin routes bound with `apis.RequireAuth("admins")`.
- Every adapter is built with `NewXxx(XxxConfig)` and checks its config with `utils.ValidateStruct`.
- Core tests use hand-written testify mocks; storage tests use `tests.NewTestApp(t.TempDir())`.

## Product rules that code must keep

- The checked input is never stored or logged, including in error messages from the fetcher.
- Report contacts are shown only in the admin app; never log report bodies or contacts.
- Results recommend, never judge: no "scam", "penipu", "legit", "aman", "terpercaya", and no "sinyal" wording. Labels are "Tunda dulu", "Periksa dulu", "Boleh lanjut".
- Results give action steps with a checkable reason; no paid/not-paid counts on the result screen; never tell the reader to ask in the WhatsApp group.
- Vacancies are mostly in English: every red-flag pattern has Indonesian and English phrases; reasons quote the phrase and explain in Indonesian.
- The link fetcher only reaches public addresses (checked after DNS), 5 s timeout, 1 MB cap, never runs scripts.
- UI copy in Bahasa Indonesia; code, comments and docs in English.

## Conventions

- Commit messages: `feat: add check route;` (prefix, trailing semicolon). Work on `feat/*` branches.
- Datetimes in UTC.
- Sample reports from the seed (`reporter_hash` starting with `sample-`) must be removed before launch: `api_server seed --remove-samples`.
