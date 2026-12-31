// Package store defines the gateway's data model and an in-memory
// implementation used for local development and tests. The PostgreSQL
// schema in migrations/ mirrors these types for a persistent deployment;
// swapping the implementation only requires satisfying the Store interface.
package store

import (
	"time"

	"github.com/aryangupta-au/api-gateway-rate-limiter/internal/auth"
	"github.com/aryangupta-au/api-gateway-rate-limiter/internal/ratelimit"
)

// APIKeyRecord is a stored API key plus bookkeeping fields.
type APIKeyRecord struct {
	auth.Key
	CreatedAt  time.Time  `json:"created_at"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
}

// PolicyRecord is a stored rate-limit policy.
type PolicyRecord struct {
	ratelimit.Policy
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// UsageRecord is one logged gateway request (synthetic in sample data).
type UsageRecord struct {
	ID         string    `json:"id"`
	APIKeyID   string    `json:"api_key_id,omitempty"`
	ClientIP   string    `json:"client_ip"`
	Method     string    `json:"method"`
	Path       string    `json:"path"`
	StatusCode int       `json:"status_code"`
	Decision   string    `json:"decision"` // allowed | rate_limited | unauthorised | upstream_error
	LatencyMs  float64   `json:"latency_ms"`
	CreatedAt  time.Time `json:"created_at"`
}
