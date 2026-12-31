package policy

import (
	"testing"

	"github.com/aryangupta-au/api-gateway-rate-limiter/internal/ratelimit"
)

func TestMatchRouteExact(t *testing.T) {
	if !MatchRoute("/health", "/health") {
		t.Fatal("exact route should match")
	}
	if MatchRoute("/health", "/healthz") {
		t.Fatal("different route must not match")
	}
}

func TestMatchRouteWildcard(t *testing.T) {
	if !MatchRoute("/api/*", "/api/users") {
		t.Fatal("wildcard should match nested paths")
	}
	if !MatchRoute("/api/*", "/api") {
		t.Fatal("wildcard should match its base path")
	}
	if MatchRoute("/api/*", "/web/users") {
		t.Fatal("wildcard must not match other prefixes")
	}
	if !MatchRoute("/*", "/anything/at/all") {
		t.Fatal("root wildcard should match everything")
	}
}

func TestMatchRouteRejectsEmpty(t *testing.T) {
	if MatchRoute("", "/api") || MatchRoute("/api", "") {
		t.Fatal("empty pattern or path must not match")
	}
}

func TestSelectPrefersHigherPriority(t *testing.T) {
	policies := []ratelimit.Policy{
		{ID: "broad", RoutePattern: "/api/*", Priority: 1, Enabled: true},
		{ID: "strict", RoutePattern: "/api/*", Priority: 10, Enabled: true},
	}
	got, ok := Select(policies, "GET", "/api/users")
	if !ok || got.ID != "strict" {
		t.Fatalf("selected %+v ok=%v", got, ok)
	}
}

func TestSelectPrefersSpecificRoute(t *testing.T) {
	policies := []ratelimit.Policy{
		{ID: "broad", RoutePattern: "/api/*", Priority: 5, Enabled: true},
		{ID: "exact", RoutePattern: "/api/users", Priority: 5, Enabled: true},
	}
	got, _ := Select(policies, "GET", "/api/users")
	if got.ID != "exact" {
		t.Fatalf("selected %q, want exact", got.ID)
	}
}

func TestSelectSkipsDisabledAndWrongMethod(t *testing.T) {
	policies := []ratelimit.Policy{
		{ID: "off", RoutePattern: "/api/*", Priority: 99, Enabled: false},
		{ID: "post-only", RoutePattern: "/api/*", Method: "POST", Priority: 50, Enabled: true},
		{ID: "any", RoutePattern: "/api/*", Priority: 1, Enabled: true},
	}
	got, ok := Select(policies, "GET", "/api/users")
	if !ok || got.ID != "any" {
		t.Fatalf("selected %+v ok=%v", got, ok)
	}
	got, _ = Select(policies, "POST", "/api/users")
	if got.ID != "post-only" {
		t.Fatalf("selected %q, want post-only", got.ID)
	}
}

func TestSelectNoMatch(t *testing.T) {
	policies := []ratelimit.Policy{{ID: "a", RoutePattern: "/admin/*", Enabled: true}}
	if _, ok := Select(policies, "GET", "/public"); ok {
		t.Fatal("unrelated route must not match")
	}
}
