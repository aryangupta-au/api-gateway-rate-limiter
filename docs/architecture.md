# Architecture

![Architecture diagram](../assets/architecture.svg)

## Request path

1. **Logging middleware** assigns a request ID and records structured logs.
2. **Authentication** reads `X-API-Key` (or a bearer token), hashes it with
   SHA-256 and looks the hash up in the store. Raw keys are never stored.
3. **Authorisation** checks the key carries the `proxy` scope (the `admin`
   scope implies every scope).
4. **Policy selection** picks the best enabled policy for the route:
   highest priority first, then the most specific route pattern. A default
   token bucket applies when nothing matches.
5. **Rate limiting** runs per API key, so one client cannot exhaust another
   client's allowance. Token-bucket policies allow smooth bursts;
   sliding-window policies enforce a strict rolling count.
6. **Circuit breaker** fails fast with `503` while the upstream is known to
   be failing, then allows a half-open probe after the reset timeout.
7. **Proxy** forwards the request with gateway credentials stripped, copies
   the upstream response back, and records metrics plus a usage row.

## Layers

| Layer | Package | Responsibility |
| --- | --- | --- |
| Entry point | `cmd/gateway` | Config, wiring, graceful shutdown |
| Configuration | `internal/config` | Environment parsing and validation |
| Identity | `internal/auth` | Key generation, hashing, scopes |
| Limiting | `internal/ratelimit` | Token bucket, sliding window, per-identity registry |
| Routing rules | `internal/policy` | Route pattern matching and policy selection |
| Resilience | `internal/circuitbreaker` | Closed / open / half-open state machine |
| Observability | `internal/metrics` | Counters, latency, top routes |
| Persistence | `internal/store` | `Store` interface + in-memory implementation |
| HTTP | `internal/httpapi` | Routes, admin handlers, proxy, middleware |
| Seed | `internal/seed` | Synthetic development data (never in production) |

## Design choices

- **Standard library only.** Routing uses Go 1.22 method patterns, logging
  uses `log/slog`, and there are no external modules to audit or vendor.
  The trade-off is hand-rolled helpers where a framework would provide them.
- **Injected clocks.** Limiters and the breaker take explicit `now` values,
  which makes every state transition deterministically testable.
- **Interface-first store.** The in-memory store keeps local development
  zero-setup; `migrations/` defines the PostgreSQL schema a persistent
  implementation would use behind the same interface.
- **Fail fast, fail clearly.** Bad configuration stops start-up; clients get
  stable error codes, `Retry-After` on `429`, and `X-RateLimit-*` headers on
  every proxied response.
