// Package seed loads clearly labelled synthetic data for local development.
// It never runs in production and contains no real credentials: the demo
// key below is published in the README for local testing only.
package seed

import (
	"time"

	"github.com/aryangupta-au/api-gateway-rate-limiter/internal/auth"
	"github.com/aryangupta-au/api-gateway-rate-limiter/internal/ratelimit"
	"github.com/aryangupta-au/api-gateway-rate-limiter/internal/store"
)

// DemoAPIKey is a synthetic local-development key. Do not use it anywhere real.
const DemoAPIKey = "gw_live_demo_synthetic_key_for_local_use_only"

// LoadDevelopmentData inserts one demo key and two example policies.
func LoadDevelopmentData(st store.Store, now time.Time) error {
	if err := st.CreateKey(store.APIKeyRecord{
		Key: auth.Key{
			ID: "key_demo", Name: "Synthetic demo key", Prefix: auth.Prefix(DemoAPIKey),
			Hash: auth.HashKey(DemoAPIKey),
			Scopes: []auth.Scope{auth.ScopeProxy, auth.ScopeReadUsage}, Enabled: true,
		},
		CreatedAt: now,
	}); err != nil {
		return err
	}
	policies := []store.PolicyRecord{
		{
			Policy: ratelimit.Policy{
				ID: "pol_search", Name: "Search burst allowance (sample)",
				RoutePattern: "/search/*", Algorithm: ratelimit.AlgorithmTokenBucket,
				Capacity: 20, RefillPerSecond: 2, Priority: 10, Enabled: true,
			},
			CreatedAt: now, UpdatedAt: now,
		},
		{
			Policy: ratelimit.Policy{
				ID: "pol_reports", Name: "Reports strict window (sample)",
				RoutePattern: "/reports/*", Method: "GET",
				Algorithm: ratelimit.AlgorithmSlidingWindow,
				WindowLimit: 30, WindowSeconds: 60, Priority: 10, Enabled: true,
			},
			CreatedAt: now, UpdatedAt: now,
		},
	}
	for _, p := range policies {
		if err := st.CreatePolicy(p); err != nil {
			return err
		}
	}
	return nil
}
