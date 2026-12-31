package store

import (
	"testing"
	"time"

	"github.com/aryangupta-au/api-gateway-rate-limiter/internal/auth"
	"github.com/aryangupta-au/api-gateway-rate-limiter/internal/ratelimit"
)

func testKey() APIKeyRecord {
	return APIKeyRecord{
		Key: auth.Key{
			ID: "key_1", Name: "Synthetic", Prefix: "gw_live_demo",
			Hash: auth.HashKey("gw_live_demo"), Scopes: []auth.Scope{auth.ScopeProxy},
			Enabled: true,
		},
		CreatedAt: time.Now(),
	}
}

func TestMemoryStoreKeyLifecycle(t *testing.T) {
	s := NewMemoryStore()
	if err := s.CreateKey(testKey()); err != nil {
		t.Fatal(err)
	}
	if err := s.CreateKey(testKey()); err == nil {
		t.Fatal("duplicate key id should fail")
	}
	found, ok := s.KeyByHash(auth.HashKey("gw_live_demo"))
	if !ok || found.ID != "key_1" {
		t.Fatal("key should be findable by hash")
	}
	if err := s.SetKeyEnabled("key_1", false); err != nil {
		t.Fatal(err)
	}
	if s.ListKeys()[0].Enabled {
		t.Fatal("key should be disabled")
	}
	if err := s.DeleteKey("key_1"); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteKey("key_1"); err == nil {
		t.Fatal("deleting a missing key should fail")
	}
}

func TestMemoryStorePoliciesAndUsage(t *testing.T) {
	s := NewMemoryStore()
	err := s.CreatePolicy(PolicyRecord{
		Policy: ratelimit.Policy{ID: "pol_1", RoutePattern: "/api/*", Enabled: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(s.ListPolicies()) != 1 {
		t.Fatal("policy should be listed")
	}
	s.AppendUsage(UsageRecord{ID: "use_1", Path: "/proxy/a"})
	s.AppendUsage(UsageRecord{ID: "use_2", Path: "/proxy/b"})
	recent := s.RecentUsage(1)
	if len(recent) != 1 || recent[0].ID != "use_2" {
		t.Fatalf("recent usage should be newest first: %+v", recent)
	}
	if err := s.DeletePolicy("missing"); err == nil {
		t.Fatal("deleting a missing policy should fail")
	}
}
