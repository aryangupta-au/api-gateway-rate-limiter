# Security notes

- **Keys are hashed at rest.** Only a SHA-256 digest and a 12-character
  display prefix are stored. The raw key is shown once at creation.
- **Constant-time comparison.** Hash checks use `crypto/subtle` so response
  timing does not leak how much of a guess was correct.
- **Least-privilege scopes.** Keys carry explicit scopes (`proxy`,
  `read:usage`, `manage:keys`, `manage:policies`, `admin`); the proxy route
  requires `proxy`.
- **Credentials are stripped before forwarding.** `X-API-Key`,
  `Authorization` and `X-Admin-Token` never reach the upstream service.
- **Admin surface is token-guarded.** Set a long random `ADMIN_TOKEN`;
  production start-up refuses tokens shorter than 16 characters. With no
  token configured (local development) admin access is allowed but logged.
- **Bounded inputs.** JSON bodies are capped at 1 MiB, unknown fields are
  rejected, and the HTTP server sets read/write/idle timeouts.
- **No secrets in the repo.** `.env.example` contains placeholders only and
  the demo key is synthetic, published for local testing, and seeded only
  outside production.

## Known limits

- Rate-limit state is per-process memory: multiple gateway replicas would
  each enforce their own allowance until state moves to a shared store
  such as Redis or PostgreSQL.
- `X-Forwarded-For` is trusted for the client IP; only deploy behind a
  proxy that overwrites this header, otherwise clients can spoof it.
- There is no TLS termination in the gateway itself; run it behind a
  reverse proxy or load balancer that terminates HTTPS.
