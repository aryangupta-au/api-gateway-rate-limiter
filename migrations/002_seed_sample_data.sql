-- Synthetic sample data for local development only.
-- The key hash below belongs to the published demo key in the README
-- (gw_live_demo_synthetic_key_for_local_use_only). Never use it in production.

INSERT INTO api_keys (id, name, prefix, key_hash, scopes, enabled)
VALUES (
    'key_demo', 'Synthetic demo key', 'gw_live_demo',
    'PLACEHOLDER_HASH_REPLACED_BY_APPLICATION_SEED',
    ARRAY['proxy','read:usage'], TRUE
)
ON CONFLICT (id) DO NOTHING;

INSERT INTO rate_limit_policies
    (id, name, route_pattern, http_method, algorithm, capacity, refill_per_second, priority)
VALUES
    ('pol_search', 'Search burst allowance (sample)', '/search/*', NULL, 'token_bucket', 20, 2.0, 10)
ON CONFLICT (id) DO NOTHING;

INSERT INTO rate_limit_policies
    (id, name, route_pattern, http_method, algorithm, window_limit, window_seconds, priority)
VALUES
    ('pol_reports', 'Reports strict window (sample)', '/reports/*', 'GET', 'sliding_window', 30, 60, 10)
ON CONFLICT (id) DO NOTHING;
