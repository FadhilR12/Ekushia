# Ekushia

Ekushia is a community-moderated directory that shows whether remote-work platforms are legitimate, written for Indonesian talent. Each platform page lists the moderated first-hand experiences of IDNRemote community members (did they get paid, how, how long it took, which red flags they met) next to objective signals such as official domains and company registries. Ekushia never labels a platform "scam" or "legit": it shows the evidence and lets readers decide.

> **Status:** proposal and specification. No code yet. Start with [`docs/PRD.md`](docs/PRD.md).

## Why

Between November 2024 and November 2026, the IDNRemote WhatsApp community discussed whether a vacancy, platform or person was legitimate in **72 messages from 35 people** (read one by one out of 114 keyword matches), and the topic came up in **19 of 25 months**. The same questions keep coming back ("is Outlier legit? do they actually pay?"), and the answers stay scattered across chat history and often contradict each other. The full evidence is in [`docs/PRD.md`](docs/PRD.md#problem-and-evidence).

## Documents

| File | Content |
| --- | --- |
| [`docs/PRD.md`](docs/PRD.md) | Product requirements, the source of truth for behavior |
| [`docs/db_schema.dbml`](docs/db_schema.dbml) | PocketBase collections, enums and rules |
| [`docs/pitch/`](docs/pitch/) | Team pitch in three images (Bahasa Indonesia): `ekushia-pitch-1-masalah.png`, `ekushia-pitch-2-solusi.png`, `ekushia-pitch-3-rencana.png` |

## Planned Structure

The stack and conventions follow [IDNRemote](../idnremote), so the same team can maintain both.

```
Ekushia/
├── backend/                  # Go + PocketBase (extended), lightweight hexagonal
│   ├── cmd/api_server/
│   └── internal/api_server/{core,driver,driven}/
├── frontend/
│   ├── public_web/           # SvelteKit (adapter-node), public directory
│   ├── admin_panel/          # SvelteKit (adapter-node), moderation queue
│   └── e2e_test/             # PocketBase JS SDK tests against deploy/e2e
├── deploy/{build,local,ec2,e2e}/
├── docs/
│   ├── PRD.md
│   ├── db_schema.dbml
│   ├── mock/                 # static HTML mockups (next step)
│   └── pitch/
└── Makefile                  # make run | test | e2e | deploy
```

## Next Steps

1. Team review of the PRD and the pitch.
2. Static HTML mockups in `docs/mock/public_web` and `docs/mock/admin_panel`.
3. Backend migrations and API rules, then the public web, then the admin panel.
