![API Gateway Rate Limiter](assets/banner.svg)

# API Gateway Rate Limiter

A company-style API gateway built with **Go (standard library only)**, a
**TypeScript + React** admin dashboard, and a **PostgreSQL** schema. It sits
in front of an upstream API service and provides API-key authentication with
scopes, route-based rate-limit policies (token bucket and sliding window),
a circuit breaker for upstream failures, structured request logging,
metrics, and admin endpoints for keys, policies and usage.

All sample data in this repository is **synthetic** and labelled as such.
There are no real credentials, clients or production metrics anywhere in
the project.

![Architecture](assets/architecture.svg)

![Dashboard preview with synthetic sample data](assets/dashboard-preview.svg)

## Features

- **API-key authentication** — keys are generated with `crypto/rand`,
  stored only as SHA-256 hashes with a display prefix, compared in
  constant time, and shown in raw form exactly once at creation.
- **Scopes** — `proxy`, `read:usage`, `manage:keys`, `manage:policies`
  and `admin` (which implies every scope), validated against a closed set.
- **Two rate-limit algorithms**
  - *Token bucket* — smooth sustained rate with a configurable burst.
  - *Sliding window* — strict rolling count that cannot be gamed around
    fixed window boundaries.
- **Route-based policies** — exact paths or trailing `/*` wildcards,
  optional HTTP method, priority ordering, most-specific-route tiebreak,
  and a default policy when nothing matches.
- **Per-key limiting** — each API key has its own allowance, so one noisy
  client cannot starve the others.
- **Circuit breaker** — closed → open → half-open state machine that fails
  fast with `503` while the upstream is failing, then probes for recovery.
- **Correct HTTP semantics** — `401`/`403` for auth failures, `429` with
  `Retry-After`, and `X-RateLimit-Limit` / `Remaining` / `Reset` headers on
  proxied responses; gateway credentials are stripped before forwarding.
- **Admin API** — create/list/disable/delete keys, create/list/delete
  policies, and read usage metrics plus recent requests.
- **Observability** — structured JSON logs (`log/slog`) with request IDs,
  in-process metrics (outcomes, status classes, latency, top routes),
  `/healthz` and `/readyz` endpoints.
- **Dashboard** — React + TypeScript admin UI with stat cards, an SVG
  outcome chart, policy/key tables and a recent-requests view.
- **PostgreSQL schema** — tables, constraints, indexes and an hourly usage
  view mirroring the Go data model, ready for a persistent store.
- **Docker + CI** — multi-stage Dockerfile, docker-compose with PostgreSQL
  and a sample upstream, and a GitHub Actions workflow (`go vet`,
  race-enabled tests, Node harness, dashboard type check).

## Architecture

```text
cmd/gateway            entry point, wiring, graceful shutdown
internal/config        environment configuration + validation
internal/auth          API keys, hashing, scopes
internal/ratelimit     token bucket, sliding window, per-identity registry
internal/policy        route matching + policy selection
internal/circuitbreaker closed / open / half-open breaker
internal/metrics       request counters and latency
internal/store         Store interface + in-memory implementation
internal/httpapi       routes, middleware, admin handlers, proxy
internal/seed          synthetic development data (never in production)
dashboard/             TypeScript + React admin dashboard
migrations/            PostgreSQL schema + synthetic seed
docs/                  OpenAPI spec, architecture, security, operations
tests-node/            Node.js reference implementation + tests
sample-data/           synthetic JSON examples
assets/                original hand-written SVG artwork
```

See [docs/architecture.md](docs/architecture.md) for the full request path,
[docs/security.md](docs/security.md) for the security model and known
limits, and [docs/operations.md](docs/operations.md) for running it.

## Tech stack

| Layer | Technology |
| --- | --- |
| Backend | Go 1.22, standard library only (no external modules) |
| Dashboard | TypeScript, React 18, Vite |
| Database schema | PostgreSQL 16 (migrations in `migrations/`) |
| Packaging | Docker multi-stage build, docker-compose |
| CI | GitHub Actions (`.github/workflows/ci.yml`) |
| API contract | OpenAPI 3.0 (`docs/openapi.yaml`) |
| Reference tests | Node.js built-in test runner (`node --test`) |

## Setup and run

### Option A — Go directly

```bash
cp .env.example .env   # adjust values; placeholders only in the example
go run ./cmd/gateway   # listens on :8080, proxies to UPSTREAM_URL
```

Outside production the gateway seeds synthetic development data, including
a demo API key for local testing only:

```text
gw_live_demo_synthetic_key_for_local_use_only
```

Try it (with any HTTP service listening on the upstream port, default 9000):

```bash
curl -i http://localhost:8080/healthz
curl -i -H "X-API-Key: gw_live_demo_synthetic_key_for_local_use_only" \
  http://localhost:8080/proxy/search/items
curl -s http://localhost:8080/admin/usage
```

### Option B — Docker Compose

```bash
docker compose up --build
```

This starts the gateway on `:8080`, a synthetic sample upstream on `:9000`,
and PostgreSQL on `:5432` with the migrations applied on first start.

### Dashboard

```bash
cd dashboard
npm install
npm run dev   # http://localhost:5173, proxies /admin to the gateway
```

## API endpoints

Full contract: [docs/openapi.yaml](docs/openapi.yaml).

| Method | Path | Auth | Purpose |
| --- | --- | --- | --- |
| GET | `/healthz` | — | Liveness check |
| GET | `/readyz` | — | Readiness + circuit-breaker state |
| ANY | `/proxy/{path}` | API key (`proxy` scope) | Rate-limited forward to upstream |
| GET | `/admin/usage?limit=50` | Admin token | Metrics, breaker state, recent requests |
| GET | `/admin/keys` | Admin token | List keys (prefixes/scopes only) |
| POST | `/admin/keys` | Admin token | Create a key (raw value returned once) |
| PATCH | `/admin/keys/{id}` | Admin token | Enable or disable a key |
| DELETE | `/admin/keys/{id}` | Admin token | Delete a key |
| GET | `/admin/policies` | Admin token | List rate-limit policies |
| POST | `/admin/policies` | Admin token | Create a policy |
| DELETE | `/admin/policies/{id}` | Admin token | Delete a policy |

Example — create a strict sliding-window policy:

```bash
curl -X POST http://localhost:8080/admin/policies \
  -H "X-Admin-Token: $ADMIN_TOKEN" -H "Content-Type: application/json" \
  -d '{"name":"Reports strict window","route_pattern":"/reports/*",
       "method":"GET","algorithm":"sliding_window",
       "window_limit":30,"window_seconds":60,"priority":10}'
```

## Testing — what was actually run

Honesty note on verification, because it matters:

- **Node reference harness — executed.** `tests-node/` contains a
  dependency-free Node.js implementation of the same token-bucket,
  sliding-window, circuit-breaker, scope and policy-matching logic, with
  tests mirroring the Go test cases. It was run locally with `node --test`
  and **34 tests passed, 0 failed**.
- **Go tests — written, not executed locally.** The Go toolchain was not
  available in the environment where this project was built, so the Go
  code was **not compiled or test-run locally**. The suite under
  `internal/.../*_test.go` contains **51 test functions** covering the
  token bucket, sliding window, per-identity isolation, circuit-breaker
  transitions, scope checks, policy matching, config validation, metrics,
  the in-memory store, and HTTP behaviour (auth required, forwarding,
  header stripping, `429` + `Retry-After`, admin guard, key creation).
  The included GitHub Actions workflow runs `go vet`,
  `go test ./... -race` and a build, which is where the Go suite executes.
- **Dashboard** source is included with strict TypeScript settings; it was
  not built locally. CI type-checks it with `tsc --noEmit`.

Run everything yourself:

```bash
go test ./... -race -count=1   # Go suite
cd tests-node && node --test   # reference harness
cd dashboard && npm run typecheck
```

## Honest limits

- Rate-limit and metrics state live in process memory. That keeps local
  development zero-setup, but multiple replicas would each enforce their
  own allowance until state moves to a shared store (the PostgreSQL schema
  is provided; a Redis-backed limiter would be the usual next step).
- The `Store` implementation shipped is in-memory; the PostgreSQL schema
  mirrors the model so a persistent implementation can slot in behind the
  same interface.
- `X-Forwarded-For` is trusted for client IPs — deploy only behind a proxy
  that overwrites it. TLS termination belongs to a reverse proxy/load
  balancer in front of the gateway.
- This is a portfolio project demonstrating gateway design, not a
  production-hardened replacement for a managed API gateway.

## What I learned

- Why token buckets and sliding windows suit different traffic: bursts
  versus strict quotas, and how fixed windows can be gamed at boundaries.
- Designing for testability with injected clocks — every limiter and
  breaker transition becomes a deterministic unit test with no sleeping.
- API-key hygiene: hash at rest, show once, constant-time comparison,
  least-privilege scopes, and stripping credentials before forwarding.
- Circuit-breaker state machines and fail-fast behaviour under upstream
  failure, including half-open probing.
- Keeping a Go service dependency-free with method-pattern routing and
  structured logging, and where that trade-off starts to cost effort.
- Writing an OpenAPI contract and SQL schema that mirror the code model so
  the pieces stay consistent as the project grows.

## Licence

MIT — see [LICENSE](LICENSE). Built by Aryan Gupta as a portfolio project.
