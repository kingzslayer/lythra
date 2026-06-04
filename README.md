# Lythra

The central execution intelligence layer for engineering organizations.

Lythra is an integration-first orchestration layer that sits on top of the tools teams already use — Jira, Linear, GitHub, GitLab, Jenkins, Slack — and turns fragmented delivery activity into a single, intelligent execution timeline. It does not replace those tools; it connects them.

It is **not** a task manager, a Jira competitor, a CI/CD replacement, or an AI coding assistant.

## Why

Software delivery is fragmented across planning, code, communication, CI/CD, and QA. That fragmentation costs context, repeated coordination, unclear release visibility, and risky merges. No layer today understands *why* a change exists, *what* changed, *what the risks are*, *what QA should verify*, and *whether it is ready to release*. Lythra is that layer.

## Core ideas

- **Integration first** — enhance existing tools, never replace them.
- **Automation first** — users never manually update multiple systems; the platform infers PR relationships, release state, QA context, risk, and readiness.
- **AI is invisible** — intelligence enhances workflows naturally; users feel a smart platform, not a chatbot.
- **Unified visibility** — every stakeholder sees implementation progress, release readiness, blockers, and risk through one timeline.

One ticket maps to exactly one **execution flow**. PRs, reviews, AI analysis, QA activity, approvals, and release state all attach to that single flow and stream into a live timeline.

See [PRODUCT.md](PRODUCT.md) for the full product definition.

## Architecture

Go monorepo, module `lythra.ai` — one module, multiple services under `services/<name>/` sharing `pkg/`. Currently only `auth` is implemented.

APISIX sits in front of every service: it validates auth, authorizes per service, and injects `X-User-ID` / `X-Workspace-ID`, which downstream services trust by design.

**Service layering** (per service): `controllers/` → `services/` (+ `impl/`) → `repositories/` (+ `impl/`), wired by explicit DI (`go.uber.org/dig`) in `injection/container.go`. Models split into `models/db`, `models/dto`, `models/enum`, `models/mappers`.

Shared infrastructure lives in `pkg/` — config, server, middleware, http helpers, logger, scope, clients (postgres/redis/resend), orm, health, utils.

See [CLAUDE.md](CLAUDE.md) for architecture and conventions in depth.

## Getting started

Requires Go 1.25, Docker Compose, [air](https://github.com/air-verse/air), and [atlas](https://atlasgo.io).

```sh
make up                            # start Postgres + Redis
make auth                          # run auth service with live reload
go run ./services/auth/cmd/server  # run auth service directly

go build ./...                     # build everything
go vet ./...                       # vet
```

Config layers as defaults → `.env` → process env, each key prefixed by the service's `EnvPrefix` (e.g. `AUTH_`). `.env` is gitignored — never commit secrets.

### Migrations

Gorm structs in `models/db/postgres` are the source of truth; atlas diffs them into versioned SQL.

```sh
make migrate-diff NAME=<change>    # generate migration from gorm models
make migrate-apply                 # apply (needs LYTHRA_DB_URL)
make migrate-status
```
