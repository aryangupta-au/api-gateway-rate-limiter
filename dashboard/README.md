# Dashboard

TypeScript + React admin dashboard for the API gateway. It reads
`/admin/usage`, `/admin/keys` and `/admin/policies` from the Go service and
refreshes every 15 seconds.

```bash
npm install
npm run dev        # http://localhost:5173 (proxies /admin to :8080)
npm run typecheck  # strict TypeScript check
npm run build
```

Start the Go gateway first (`go run ./cmd/gateway` from the repo root, or
`docker compose up`). If `ADMIN_TOKEN` is set on the gateway, paste the same
token into the dashboard header; it is kept in `sessionStorage` only.
