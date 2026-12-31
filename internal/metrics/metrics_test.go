package metrics

import (
	"testing"
	"time"
)

func TestRecorderCountsOutcomes(t *testing.T) {
	now := time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC)
	r := NewRecorder(now)
	r.Observe(Observation{Route: "/proxy/search", StatusCode: 200, Latency: 10 * time.Millisecond})
	r.Observe(Observation{Route: "/proxy/search", StatusCode: 429, RateLimited: true, Latency: 2 * time.Millisecond})
	r.Observe(Observation{Route: "/proxy/reports", StatusCode: 401, Unauthorised: true})
	snap := r.Snapshot(now.Add(time.Minute))
	if snap.TotalRequests != 3 || snap.Allowed != 1 || snap.RateLimited != 1 || snap.Unauthorised != 1 {
		t.Fatalf("unexpected snapshot %+v", snap)
	}
	if snap.ByStatusClass["2xx"] != 1 || snap.ByStatusClass["4xx"] != 2 {
		t.Fatalf("unexpected status classes %v", snap.ByStatusClass)
	}
	if len(snap.TopRoutes) == 0 || snap.TopRoutes[0].Route != "/proxy/search" || snap.TopRoutes[0].Count != 2 {
		t.Fatalf("unexpected top routes %+v", snap.TopRoutes)
	}
}

func TestRecorderEmptySnapshot(t *testing.T) {
	now := time.Now()
	snap := NewRecorder(now).Snapshot(now)
	if snap.TotalRequests != 0 || snap.AverageLatencyMs != 0 {
		t.Fatalf("empty snapshot should be zeroed: %+v", snap)
	}
}
