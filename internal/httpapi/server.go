// Package httpapi exposes the gateway over HTTP: health checks, admin
// endpoints for keys/policies/usage, and the rate-limited proxy route.
package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/aryangupta-au/api-gateway-rate-limiter/internal/circuitbreaker"
	"github.com/aryangupta-au/api-gateway-rate-limiter/internal/config"
	"github.com/aryangupta-au/api-gateway-rate-limiter/internal/metrics"
	"github.com/aryangupta-au/api-gateway-rate-limiter/internal/ratelimit"
	"github.com/aryangupta-au/api-gateway-rate-limiter/internal/store"
)

// Server bundles the gateway's dependencies. Construct with New.
type Server struct {
	cfg     config.Config
	store   store.Store
	limiter *ratelimit.Limiter
	breaker *circuitbreaker.Breaker
	metrics *metrics.Recorder
	client  *http.Client
	logger  *slog.Logger
	now     func() time.Time
}

// New builds a Server with production defaults.
func New(cfg config.Config, st store.Store, logger *slog.Logger) *Server {
	if logger == nil {
		logger = slog.Default()
	}
	return &Server{
		cfg:     cfg,
		store:   st,
		limiter: ratelimit.NewLimiter(),
		breaker: circuitbreaker.New(cfg.CircuitFailureThreshold, cfg.CircuitResetTimeout, 1),
		metrics: metrics.NewRecorder(time.Now()),
		client:  &http.Client{Timeout: cfg.UpstreamTimeout},
		logger:  logger,
		now:     time.Now,
	}
}

// Handler returns the root HTTP handler with all routes registered.
// Go 1.22 method patterns keep routing explicit without a framework.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("GET /readyz", s.handleReady)
	mux.HandleFunc("GET /admin/usage", s.requireAdmin(s.handleUsage))
	mux.HandleFunc("GET /admin/keys", s.requireAdmin(s.handleListKeys))
	mux.HandleFunc("POST /admin/keys", s.requireAdmin(s.handleCreateKey))
	mux.HandleFunc("PATCH /admin/keys/{id}", s.requireAdmin(s.handlePatchKey))
	mux.HandleFunc("DELETE /admin/keys/{id}", s.requireAdmin(s.handleDeleteKey))
	mux.HandleFunc("GET /admin/policies", s.requireAdmin(s.handleListPolicies))
	mux.HandleFunc("POST /admin/policies", s.requireAdmin(s.handleCreatePolicy))
	mux.HandleFunc("DELETE /admin/policies/{id}", s.requireAdmin(s.handleDeletePolicy))
	mux.HandleFunc("/proxy/", s.handleProxy)
	mux.HandleFunc("/", s.handleNotFound)
	return s.withRequestLogging(mux)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{
		"error": map[string]string{"code": code, "message": message},
	})
}

func decodeJSON(r *http.Request, target any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	return decoder.Decode(target)
}
