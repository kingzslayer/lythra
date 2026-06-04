# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

Dependencies/tooling: Go 1.25, Docker Compose, [air](https://github.com/air-verse/air) (live reload), [atlas](https://atlasgo.io) (migrations).

```sh
make up            # start Postgres + Redis (infra/docker/compose.yaml)
make down          # stop; make reset = wipe volumes + restart

make auth                          # run auth service with live reload (air)
go run ./services/auth/cmd/server  # run auth service directly (no reload)

go build ./...     # build everything
go vet ./...       # vet

# Migrations (atlas, gorm-derived). SERVICE defaults to auth; override SERVICE=<name>.
make migrate-diff NAME=<change>   # generate migration from gorm models
make migrate-apply                # apply (needs LYTHRA_DB_URL env)
make migrate-status
```

No test suite exists yet.

Per-service config comes from defaults → `.env` → process env, each key prefixed by the service's `EnvPrefix` (e.g. `AUTH_`). `.env` is gitignored; never commit secrets.

## Architecture

Go monorepo, module `lythra.ai`. One module, multiple services under `services/<name>/` sharing `pkg/`. Only `auth` is implemented; `integrations/github`, `integrations/linear`, `apps/web` are registered/Makefile stubs only.

**Service layering** (per service, e.g. `services/auth/`): `controllers/` (gin handlers, bind + delegate) → `services/` (interface) + `services/impl/` (logic) → `repositories/` (interface) + `repositories/impl/` (gorm/redis). Wiring is explicit DI via `go.uber.org/dig` in `injection/container.go` (`baseContainer` provides every dependency; `NewServerContainer` adds engine+server). `cmd/server/main.go` builds the container, invokes `run` to register routes, and starts the server. Models split into `models/db/`, `models/dto/`, `models/enum/`, `models/mappers/`.

**Shared `pkg/`** (reusable across all services — put cross-service infra here, not under a service):
- `pkg/config` — koanf layered loader + env helpers; `pkg/registry` — service identity (name/port/`EnvPrefix`).
- `pkg/server` — gin engine assembly (`engine.go`) + HTTP server lifecycle/graceful shutdown; `pkg/server/config` — server/security/ratelimit config structs.
- `pkg/middleware` — request context, request logger, session, rate limit, CORS, recovery, security headers, `RequireUser`/`RequireWorkspace`.
- `pkg/http/httpx` — response/pagination/bearer helpers; `pkg/http/httperr` — `HTTPError` (sanitized message + logged `Internal`).
- `pkg/logger` — context-carried zap; `pkg/scope` — request/trace/user/workspace context values.
- `pkg/clients` — `postgres`, `redis`, `resend` (each: `config.go` + client constructor, dig-provided).
- `pkg/orm` — `BaseAudit`/`FullAudit` embeddables; `pkg/health` — health controller; `pkg/utils` — generic helpers (token, otp, changeset).

**Config** (`pkg/config`): koanf layered — `injection/default_config_provider.go` supplies the default map, then `.env`, then env vars with the service `EnvPrefix` stripped and `_`→`.` mapped. Each config struct (e.g. `EnvConfig`, server/security/ratelimit, per-service `authconfig.*`) wraps the `*koanf.Koanf` and is dig-provided.

**Request pipeline** (`pkg/server/engine.go`): Recovery → RequestContext (assigns `request_id`, propagates `trace_id`) → RequestLogger → SecurityHeaders → IPBlocking → CORS → global RateLimit (Redis fixed-window). Guarded route groups additionally use `middleware.Session` (Redis-backed token, sliding TTL + hard cap). Responses go through `pkg/http/httpx` (`OK`/`Created`/`Paginated`/`Error`); errors are `*httperr.HTTPError` carrying a sanitized client `Message` plus an `Internal` error that is logged but never exposed.

**Identity / gateway model (important):** APISIX sits in front of every service — it validates auth and authorizes per service, then injects `X-User-ID` / `X-Workspace-ID`. Services trusting these headers (`middleware.RequireUser` / `RequireWorkspace`) and the auth service issuing/validating its own sessions are **by design**. Do not "harden" header-trust by re-deriving identity from tokens inside downstream services.

**Logging & scope** (`pkg/logger`, `pkg/scope`): a `*zap.Logger` is carried in `context.Context`; always log via `logger.Info/Warn/Error(ctx, ...)`. `logger.From(ctx)` auto-attaches `request_id`/`trace_id` from `scope`. `scope` also carries user/workspace UUIDs (`scope.MustUser(ctx)` in handlers behind Session/RequireUser). Env-aware: JSON+sampling in staging/prod, console in dev.

**Migrations**: gorm structs in `models/db/postgres` are the source of truth; atlas (`services/<svc>/atlas.hcl`) diffs them into versioned SQL under `migrations/postgres/`. Change a model → `make migrate-diff NAME=...` → review → `make migrate-apply`. `pkg/orm` provides `BaseAudit`/`FullAudit` (timestamps, soft-delete, created/updated-by) for embedding.

## Code conventions (enforced — follow exactly)

- **No `internal/` directory.** Place packages directly (`controllers/`, `services/`, `repositories/`, etc.).
- **Every non-nil error return must have a `logger.Error`/`logger.Warn` on the line immediately above it** — no exceptions, including plain propagation and not-found branches. Never return a bare error without logging; never swallow not-found as `(nil, nil)`. The resulting layered duplicate logging (repo → service → `httpx.Error`) is intentional and correlated by `request_id`.
- **Zero comments.** No inline, doc, or banner comments. Rely on strict, descriptive naming.
- **File ordering**, top to bottom: constants → structs → constructor struct → `New...` constructor → logic functions → helpers. Prefer pushing constants/structs into `models/`-style packages; reusable helpers go in a `utils` package, not inlined.
- New services mirror the `auth` layout and register every dependency in `injection/container.go`.
