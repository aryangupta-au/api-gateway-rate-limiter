package httpapi

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/aryangupta-au/api-gateway-rate-limiter/internal/auth"
	"github.com/aryangupta-au/api-gateway-rate-limiter/internal/ratelimit"
	"github.com/aryangupta-au/api-gateway-rate-limiter/internal/store"
)

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok", "service": "api-gateway-rate-limiter",
		"environment": s.cfg.Environment, "time": s.now().UTC().Format(time.RFC3339),
	})
}

func (s *Server) handleReady(w http.ResponseWriter, r *http.Request) {
	breaker := s.breaker.Snapshot()
	status := http.StatusOK
	ready := true
	if string(breaker.State) == "open" {
		// Still ready to serve (and fail fast), but report degradation.
		ready = false
		status = http.StatusServiceUnavailable
	}
	writeJSON(w, status, map[string]any{
		"ready": ready, "circuit_breaker": breaker,
		"tracked_identities": s.limiter.TrackedIdentities(),
	})
}

func (s *Server) handleNotFound(w http.ResponseWriter, r *http.Request) {
	writeError(w, http.StatusNotFound, "not_found", "The requested route does not exist. See docs/openapi.yaml.")
}

func (s *Server) handleUsage(w http.ResponseWriter, r *http.Request) {
	limit := 50
	if v := r.URL.Query().Get("limit"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed > 0 && parsed <= 500 {
			limit = parsed
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"metrics":         s.metrics.Snapshot(s.now()),
		"circuit_breaker": s.breaker.Snapshot(),
		"recent_requests": s.store.RecentUsage(limit),
		"note":            "In-process counters; they reset when the gateway restarts.",
	})
}

// --- API keys ---

type createKeyRequest struct {
	Name   string       `json:"name"`
	Scopes []auth.Scope `json:"scopes"`
}

func (s *Server) handleListKeys(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"keys": s.store.ListKeys()})
}

func (s *Server) handleCreateKey(w http.ResponseWriter, r *http.Request) {
	var req createKeyRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Request body must be valid JSON with name and scopes.")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		writeError(w, http.StatusBadRequest, "validation_failed", "name is required.")
		return
	}
	if len(req.Scopes) == 0 {
		req.Scopes = []auth.Scope{auth.ScopeProxy}
	}
	scopes, err := auth.ValidateScopes(req.Scopes)
	if err != nil {
		writeError(w, http.StatusBadRequest, "validation_failed", err.Error())
		return
	}
	raw, err := auth.GenerateKey()
	if err != nil {
		s.logger.Error("generate api key failed", "error", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "Could not generate an API key.")
		return
	}
	record := store.APIKeyRecord{
		Key: auth.Key{
			ID: "key_" + requestID(), Name: req.Name,
			Prefix: auth.Prefix(raw), Hash: auth.HashKey(raw),
			Scopes: scopes, Enabled: true,
		},
		CreatedAt: s.now().UTC(),
	}
	if err := s.store.CreateKey(record); err != nil {
		writeError(w, http.StatusConflict, "conflict", err.Error())
		return
	}
	// The raw key is returned exactly once; only its hash is stored.
	writeJSON(w, http.StatusCreated, map[string]any{
		"key": record, "api_key": raw,
		"warning": "Store this API key now. It cannot be retrieved again.",
	})
}

type patchKeyRequest struct {
	Enabled *bool `json:"enabled"`
}

func (s *Server) handlePatchKey(w http.ResponseWriter, r *http.Request) {
	var req patchKeyRequest
	if err := decodeJSON(r, &req); err != nil || req.Enabled == nil {
		writeError(w, http.StatusBadRequest, "validation_failed", "Body must be {\"enabled\": true|false}.")
		return
	}
	if err := s.store.SetKeyEnabled(r.PathValue("id"), *req.Enabled); err != nil {
		s.writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": r.PathValue("id"), "enabled": *req.Enabled})
}

func (s *Server) handleDeleteKey(w http.ResponseWriter, r *http.Request) {
	if err := s.store.DeleteKey(r.PathValue("id")); err != nil {
		s.writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- Policies ---

type createPolicyRequest struct {
	Name            string  `json:"name"`
	RoutePattern    string  `json:"route_pattern"`
	Method          string  `json:"method"`
	Algorithm       string  `json:"algorithm"`
	Capacity        int     `json:"capacity"`
	RefillPerSecond float64 `json:"refill_per_second"`
	WindowLimit     int     `json:"window_limit"`
	WindowSeconds   int     `json:"window_seconds"`
	Priority        int     `json:"priority"`
}

func (s *Server) handleListPolicies(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"policies": s.store.ListPolicyRecords()})
}

func (s *Server) handleCreatePolicy(w http.ResponseWriter, r *http.Request) {
	var req createPolicyRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Request body must be valid JSON.")
		return
	}
	if err := validatePolicyRequest(req); err != nil {
		writeError(w, http.StatusBadRequest, "validation_failed", err.Error())
		return
	}
	now := s.now().UTC()
	record := store.PolicyRecord{
		Policy: ratelimit.Policy{
			ID: "pol_" + requestID(), Name: strings.TrimSpace(req.Name),
			RoutePattern: req.RoutePattern, Method: strings.ToUpper(req.Method),
			Algorithm: ratelimit.Algorithm(req.Algorithm),
			Capacity: req.Capacity, RefillPerSecond: req.RefillPerSecond,
			WindowLimit: req.WindowLimit, WindowSeconds: req.WindowSeconds,
			Priority: req.Priority, Enabled: true,
		},
		CreatedAt: now, UpdatedAt: now,
	}
	if err := s.store.CreatePolicy(record); err != nil {
		writeError(w, http.StatusConflict, "conflict", err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"policy": record})
}

func validatePolicyRequest(req createPolicyRequest) error {
	if strings.TrimSpace(req.Name) == "" {
		return fmt.Errorf("name is required")
	}
	if !strings.HasPrefix(req.RoutePattern, "/") {
		return fmt.Errorf("route_pattern must start with /")
	}
	switch ratelimit.Algorithm(req.Algorithm) {
	case ratelimit.AlgorithmTokenBucket:
		if req.Capacity <= 0 || req.RefillPerSecond <= 0 {
			return fmt.Errorf("token_bucket policies need positive capacity and refill_per_second")
		}
	case ratelimit.AlgorithmSlidingWindow:
		if req.WindowLimit <= 0 || req.WindowSeconds <= 0 {
			return fmt.Errorf("sliding_window policies need positive window_limit and window_seconds")
		}
	default:
		return fmt.Errorf("algorithm must be token_bucket or sliding_window")
	}
	return nil
}

func (s *Server) handleDeletePolicy(w http.ResponseWriter, r *http.Request) {
	if err := s.store.DeletePolicy(r.PathValue("id")); err != nil {
		s.writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) writeStoreError(w http.ResponseWriter, err error) {
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "The requested record does not exist.")
		return
	}
	s.logger.Error("store operation failed", "error", err)
	writeError(w, http.StatusInternalServerError, "internal_error", "The operation could not be completed.")
}
