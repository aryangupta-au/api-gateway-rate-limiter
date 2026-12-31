package httpapi

import (
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/aryangupta-au/api-gateway-rate-limiter/internal/auth"
	"github.com/aryangupta-au/api-gateway-rate-limiter/internal/metrics"
	"github.com/aryangupta-au/api-gateway-rate-limiter/internal/policy"
	"github.com/aryangupta-au/api-gateway-rate-limiter/internal/ratelimit"
	"github.com/aryangupta-au/api-gateway-rate-limiter/internal/store"
)

// defaultPolicy applies when no stored policy matches a route.
func (s *Server) defaultPolicy() ratelimit.Policy {
	return ratelimit.Policy{
		ID: "default", Name: "Default token bucket", RoutePattern: "/*",
		Algorithm: ratelimit.AlgorithmTokenBucket,
		Capacity: s.cfg.DefaultCapacity, RefillPerSecond: s.cfg.DefaultRefillPerSecond,
		Enabled: true,
	}
}

// handleProxy is the data plane: authenticate, authorise, rate-limit,
// check the circuit breaker, then forward to the upstream service.
func (s *Server) handleProxy(w http.ResponseWriter, r *http.Request) {
	start := s.now()
	upstreamPath := strings.TrimPrefix(r.URL.Path, "/proxy")
	if upstreamPath == "" {
		upstreamPath = "/"
	}

	// 1. Authenticate the API key (header X-API-Key or Authorization bearer).
	rawKey := strings.TrimSpace(r.Header.Get("X-API-Key"))
	if rawKey == "" {
		rawKey, _ = auth.ParseBearer(r.Header.Get("Authorization"))
	}
	if rawKey == "" {
		s.reject(w, r, start, "", http.StatusUnauthorized, "unauthorised",
			"An API key is required. Send it as X-API-Key or a bearer token.", "unauthorised")
		return
	}
	record, found := s.store.KeyByHash(auth.HashKey(rawKey))
	if !found || !record.Enabled || !auth.Verify(rawKey, record.Hash) {
		s.reject(w, r, start, "", http.StatusUnauthorized, "unauthorised",
			"The API key is invalid or disabled.", "unauthorised")
		return
	}
	if !record.HasScope(auth.ScopeProxy) {
		s.reject(w, r, start, record.ID, http.StatusForbidden, "forbidden",
			"This API key does not have the proxy scope.", "unauthorised")
		return
	}
	s.store.TouchKey(record.ID, s.now().UTC())

	// 2. Select and apply the rate-limit policy for this route.
	selected, matched := policy.Select(s.store.ListPolicies(), r.Method, upstreamPath)
	if !matched {
		selected = s.defaultPolicy()
	}
	decision := s.limiter.Check(record.ID, selected, s.now())
	w.Header().Set("X-RateLimit-Limit", strconv.Itoa(decision.Limit))
	w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(decision.Remaining))
	w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(decision.ResetAt.Unix(), 10))
	if !decision.Allowed {
		retrySeconds := int(decision.RetryAfter.Seconds())
		if retrySeconds < 1 {
			retrySeconds = 1
		}
		w.Header().Set("Retry-After", strconv.Itoa(retrySeconds))
		s.reject(w, r, start, record.ID, http.StatusTooManyRequests, "rate_limited",
			"Rate limit exceeded. Retry after the period in the Retry-After header.", "rate_limited")
		return
	}

	// 3. Fail fast when the upstream is known to be unhealthy.
	if !s.breaker.Allow(s.now()) {
		s.reject(w, r, start, record.ID, http.StatusServiceUnavailable, "upstream_unavailable",
			"The upstream service is temporarily unavailable (circuit breaker open).", "upstream_error")
		return
	}

	// 4. Forward the request, stripping gateway-only credentials.
	target := s.cfg.UpstreamURL + upstreamPath
	if r.URL.RawQuery != "" {
		target += "?" + r.URL.RawQuery
	}
	upstreamReq, err := http.NewRequestWithContext(r.Context(), r.Method, target, r.Body)
	if err != nil {
		s.breaker.RecordFailure(s.now())
		s.reject(w, r, start, record.ID, http.StatusBadGateway, "bad_gateway",
			"The gateway could not build the upstream request.", "upstream_error")
		return
	}
	for name, values := range r.Header {
		if strings.EqualFold(name, "X-API-Key") || strings.EqualFold(name, "Authorization") ||
			strings.EqualFold(name, "X-Admin-Token") {
			continue
		}
		for _, value := range values {
			upstreamReq.Header.Add(name, value)
		}
	}
	upstreamReq.Header.Set("X-Forwarded-For", clientIP(r))
	upstreamReq.Header.Set("X-Gateway-Key-Id", record.ID)

	resp, err := s.client.Do(upstreamReq)
	if err != nil {
		s.breaker.RecordFailure(s.now())
		s.logger.Warn("upstream request failed", "error", err, "path", upstreamPath)
		s.reject(w, r, start, record.ID, http.StatusBadGateway, "bad_gateway",
			"The upstream service could not be reached.", "upstream_error")
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 500 {
		s.breaker.RecordFailure(s.now())
	} else {
		s.breaker.RecordSuccess(s.now())
	}
	for name, values := range resp.Header {
		for _, value := range values {
			w.Header().Add(name, value)
		}
	}
	w.WriteHeader(resp.StatusCode)
	_, _ = io.Copy(w, resp.Body)
	s.record(r, start, record.ID, resp.StatusCode, "allowed")
}

// reject writes an error response and records metrics plus a usage row.
func (s *Server) reject(w http.ResponseWriter, r *http.Request, start time.Time,
	keyID string, status int, code, message, decision string) {
	writeError(w, status, code, message)
	s.record(r, start, keyID, status, decision)
}

func (s *Server) record(r *http.Request, start time.Time, keyID string, status int, decision string) {
	latency := s.now().Sub(start)
	s.metrics.Observe(metrics.Observation{
		Route: r.URL.Path, StatusCode: status,
		RateLimited:  decision == "rate_limited",
		Unauthorised: decision == "unauthorised",
		UpstreamErr:  decision == "upstream_error",
		Latency:      latency,
	})
	s.store.AppendUsage(store.UsageRecord{
		ID: "use_" + requestID(), APIKeyID: keyID, ClientIP: clientIP(r),
		Method: r.Method, Path: r.URL.Path, StatusCode: status,
		Decision: decision, LatencyMs: float64(latency) / float64(time.Millisecond),
		CreatedAt: s.now().UTC(),
	})
}
