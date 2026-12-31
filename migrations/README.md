# Migrations

PostgreSQL schema for a persistent deployment. The Go service ships with an
in-memory store for local development (`internal/store`), and these files
mirror that model so a PostgreSQL-backed store can be dropped in behind the
same `Store` interface.

| File | Purpose |
| --- | --- |
| `001_init.sql` | Tables, constraints, indexes and the `usage_hourly` view |
| `002_seed_sample_data.sql` | Synthetic sample key and policies (local only) |

With Docker Compose the files run automatically on first database start
(they are mounted into `/docker-entrypoint-initdb.d`). Manually:

```bash
psql "$DATABASE_URL" -f migrations/001_init.sql
psql "$DATABASE_URL" -f migrations/002_seed_sample_data.sql
```
