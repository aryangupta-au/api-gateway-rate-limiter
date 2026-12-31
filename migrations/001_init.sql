-- API Gateway Rate Limiter - initial PostgreSQL schema.
-- Mirrors the Go types in internal/store. Synthetic seed data lives in
-- 002_seed_sample_data.sql and is labelled as such.

CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS api_keys (
    id           TEXT PRIMARY KEY,
    name         TEXT NOT NULL CHECK (char_length(name) BETWEEN 1 AND 120),
    prefix       TEXT NOT NULL,
    key_hash     TEXT NOT NULL UNIQUE,
    scopes       TEXT[] NOT NULL DEFAULT ARRAY['proxy'],
    enabled      BOOLEAN NOT NULL DEFAULT TRUE,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_used_at TIMESTAMPTZ,
    revoked_at   TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS rate_limit_policies (
    id                 TEXT PRIMARY KEY,
    name               TEXT NOT NULL CHECK (char_length(name) BETWEEN 1 AND 120),
    route_pattern      TEXT NOT NULL CHECK (route_pattern LIKE '/%'),
    http_method        TEXT CHECK (http_method IN ('GET','POST','PUT','PATCH','DELETE','HEAD','OPTIONS')),
    algorithm          TEXT NOT NULL CHECK (algorithm IN ('token_bucket','sliding_window')),
    capacity           INTEGER CHECK (capacity > 0),
    refill_per_second  DOUBLE PRECISION CHECK (refill_per_second > 0),
    window_limit       INTEGER CHECK (window_limit > 0),
    window_seconds     INTEGER CHECK (window_seconds > 0),
    priority           INTEGER NOT NULL DEFAULT 0,
    enabled            BOOLEAN NOT NULL DEFAULT TRUE,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT policy_algorithm_fields CHECK (
        (algorithm = 'token_bucket' AND capacity IS NOT NULL AND refill_per_second IS NOT NULL)
        OR
        (algorithm = 'sliding_window' AND window_limit IS NOT NULL AND window_seconds IS NOT NULL)
    )
);

CREATE TABLE IF NOT EXISTS usage_logs (
    id          TEXT PRIMARY KEY,
    api_key_id  TEXT REFERENCES api_keys(id) ON DELETE SET NULL,
    client_ip   INET NOT NULL,
    http_method TEXT NOT NULL,
    path        TEXT NOT NULL,
    status_code INTEGER NOT NULL CHECK (status_code BETWEEN 100 AND 599),
    decision    TEXT NOT NULL CHECK (decision IN ('allowed','rate_limited','unauthorised','upstream_error')),
    latency_ms  DOUBLE PRECISION NOT NULL CHECK (latency_ms >= 0),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS circuit_breaker_events (
    id          BIGSERIAL PRIMARY KEY,
    from_state  TEXT NOT NULL CHECK (from_state IN ('closed','open','half_open')),
    to_state    TEXT NOT NULL CHECK (to_state IN ('closed','open','half_open')),
    reason      TEXT NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Indexes for the queries the admin API and dashboards actually run.
CREATE INDEX IF NOT EXISTS idx_api_keys_enabled ON api_keys (enabled);
CREATE INDEX IF NOT EXISTS idx_policies_enabled_priority
    ON rate_limit_policies (enabled, priority DESC);
CREATE INDEX IF NOT EXISTS idx_usage_created_at ON usage_logs (created_at DESC);
CREATE INDEX IF NOT EXISTS idx_usage_api_key_time ON usage_logs (api_key_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_usage_decision_time ON usage_logs (decision, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_usage_path_time ON usage_logs (path, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_breaker_events_time ON circuit_breaker_events (created_at DESC);

-- Handy aggregate for the usage dashboard: hourly decisions per key.
CREATE OR REPLACE VIEW usage_hourly AS
SELECT
    date_trunc('hour', created_at) AS hour,
    api_key_id,
    decision,
    count(*) AS requests,
    round(avg(latency_ms)::numeric, 2) AS avg_latency_ms
FROM usage_logs
GROUP BY 1, 2, 3;
