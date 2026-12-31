# Operations

## Health and readiness

- `GET /healthz` — liveness: the process is up.
- `GET /readyz` — readiness plus circuit-breaker state and the number of
  tracked rate-limit identities. Returns `503` while the breaker is open.

## Configuration

See `.env.example` for every variable. Invalid values fail start-up with a
message naming the variable, rather than degrading silently.

## Logs

Structured JSON via `log/slog`: one line per request with request ID,
method, path, status, client IP and latency. API keys and admin tokens are
never logged.

## Metrics and usage

`GET /admin/usage` returns in-process counters (allowed, rate-limited,
unauthorised, upstream errors, average latency, status classes, top
routes), the circuit-breaker snapshot and recent usage rows. Counters
reset on restart; the `usage_hourly` SQL view covers durable reporting
once the PostgreSQL store is in use.

## Tuning guidance

- Bursty interactive traffic suits a **token bucket**: capacity is the
  burst size, refill is the sustained rate.
- Strict quotas (for example 30 report exports per minute) suit a
  **sliding window**, which cannot be gamed around fixed boundaries.
- Set the circuit-breaker failure threshold above normal error noise and
  the reset timeout to roughly how long the upstream needs to recover.
