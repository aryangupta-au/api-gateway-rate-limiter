package httpapi

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/aryangupta-au/api-gateway-rate-limiter/internal/config"
	"github.com/aryangupta-au/api-gateway-rate-limiter/internal/seed"
	"github.com/aryangupta-au/api-gateway-rate-limiter/internal/store"
)

func testServer(t *testing.T, upstreamURL string) http.Handler {
	t.Helper()
	cfg := config.Config{
		Port: 8080, Environment: "test", UpstreamURL: upstreamURL,
		AdminToken: "test-admin-token", DefaultCapacity: 2,
		DefaultRefillPerSecond: 0.01, CircuitFailureThreshold: 2,
		CircuitResetTimeout: time.Minute, UpstreamTimeout: 2 * time.Second,
	}
	st := store.NewMemoryStore()
	if err := seed.LoadDevelopmentData(st, time.Now()); err != nil {
		t.Fatal(err)
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return New(cfg, st, logger).Handler()
}

func TestHealthEndpoint(t *testing.T) {
	handler := testServer(t, "http://127.0.0.1:1")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("health status = %d", rec.Code)
	}
}

func TestProxyRequiresAPIKey(t *testing.T) {
	handler := testServer(t, "http://127.0.0.1:1")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/proxy/widgets", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestProxyForwardsAndRateLimits(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-API-Key") != "" {
			t.Error("gateway must strip the API key before forwarding")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"widgets":[]}`))
	}))
	defer upstream.Close()
	handler := testServer(t, upstream.URL)
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodGet, "/proxy/widgets", nil)
		req.Header.Set("X-API-Key", seed.DemoAPIKey)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("request %d status = %d", i+1, rec.Code)
		}
		if rec.Header().Get("X-RateLimit-Limit") == "" {
			t.Fatal("rate-limit headers should be present")
		}
	}
	req := httptest.NewRequest(http.MethodGet, "/proxy/widgets", nil)
	req.Header.Set("X-API-Key", seed.DemoAPIKey)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("third request status = %d, want 429", rec.Code)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Fatal("429 responses must carry Retry-After")
	}
}

func TestAdminEndpointsRequireToken(t *testing.T) {
	handler := testServer(t, "http://127.0.0.1:1")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin/keys", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
	req := httptest.NewRequest(http.MethodGet, "/admin/keys", nil)
	req.Header.Set("X-Admin-Token", "test-admin-token")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if strings.Contains(rec.Body.String(), seed.DemoAPIKey) {
		t.Fatal("admin key list must never expose raw keys")
	}
}

func TestCreateKeyReturnsRawKeyOnce(t *testing.T) {
	handler := testServer(t, "http://127.0.0.1:1")
	req := httptest.NewRequest(http.MethodPost, "/admin/keys",
		strings.NewReader(`{"name":"Synthetic client","scopes":["proxy"]}`))
	req.Header.Set("X-Admin-Token", "test-admin-token")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d body %s", rec.Code, rec.Body.String())
	}
	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	raw, _ := payload["api_key"].(string)
	if !strings.HasPrefix(raw, "gw_live_") {
		t.Fatalf("unexpected api_key %q", raw)
	}
}
