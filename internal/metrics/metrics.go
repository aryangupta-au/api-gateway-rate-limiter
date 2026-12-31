// Package metrics collects in-process request counters for the admin and
// health endpoints. It is intentionally small: a production deployment would
// export these to Prometheus or a similar system instead.
package metrics

import (
	"sort"
	"sync"
	"time"
)

// Recorder is a concurrency-safe counter set.
type Recorder struct {
	mu            sync.Mutex
	startedAt     time.Time
	total         int
	allowed       int
	rateLimited   int
	unauthorised  int
	upstreamErrs  int
	byRoute       map[string]int
	byStatusClass map[string]int
	latencyMsSum  float64
	latencyCount  int
}

// NewRecorder creates a recorder stamped with its start time.
func NewRecorder(now time.Time) *Recorder {
	return &Recorder{
		startedAt: now, byRoute: map[string]int{},
		byStatusClass: map[string]int{},
	}
}

// Observation describes one completed gateway request.
type Observation struct {
	Route        string
	StatusCode   int
	RateLimited  bool
	Unauthorised bool
	UpstreamErr  bool
	Latency      time.Duration
}

// Observe records one request outcome.
func (r *Recorder) Observe(o Observation) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.total++
	if o.RateLimited {
		r.rateLimited++
	} else if !o.Unauthorised {
		r.allowed++
	}
	if o.Unauthorised {
		r.unauthorised++
	}
	if o.UpstreamErr {
		r.upstreamErrs++
	}
	route := o.Route
	if route == "" {
		route = "unknown"
	}
	r.byRoute[route]++
	r.byStatusClass[statusClass(o.StatusCode)]++
	r.latencyMsSum += float64(o.Latency) / float64(time.Millisecond)
	r.latencyCount++
}

func statusClass(code int) string {
	switch {
	case code >= 500:
		return "5xx"
	case code >= 400:
		return "4xx"
	case code >= 300:
		return "3xx"
	case code >= 200:
		return "2xx"
	default:
		return "other"
	}
}

// RouteCount pairs a route with its request count.
type RouteCount struct {
	Route string `json:"route"`
	Count int    `json:"count"`
}

// Snapshot is the JSON view returned by the admin usage endpoint.
type Snapshot struct {
	StartedAt       time.Time      `json:"started_at"`
	UptimeSeconds   float64        `json:"uptime_seconds"`
	TotalRequests   int            `json:"total_requests"`
	Allowed         int            `json:"allowed"`
	RateLimited     int            `json:"rate_limited"`
	Unauthorised    int            `json:"unauthorised"`
	UpstreamErrors  int            `json:"upstream_errors"`
	AverageLatencyMs float64       `json:"average_latency_ms"`
	ByStatusClass   map[string]int `json:"by_status_class"`
	TopRoutes       []RouteCount   `json:"top_routes"`
}

// Snapshot returns a copy of the counters at time now.
func (r *Recorder) Snapshot(now time.Time) Snapshot {
	r.mu.Lock()
	defer r.mu.Unlock()
	avg := 0.0
	if r.latencyCount > 0 {
		avg = r.latencyMsSum / float64(r.latencyCount)
	}
	routes := make([]RouteCount, 0, len(r.byRoute))
	for route, count := range r.byRoute {
		routes = append(routes, RouteCount{Route: route, Count: count})
	}
	sort.Slice(routes, func(i, j int) bool {
		if routes[i].Count != routes[j].Count {
			return routes[i].Count > routes[j].Count
		}
		return routes[i].Route < routes[j].Route
	})
	if len(routes) > 10 {
		routes = routes[:10]
	}
	classes := make(map[string]int, len(r.byStatusClass))
	for k, v := range r.byStatusClass {
		classes[k] = v
	}
	return Snapshot{
		StartedAt: r.startedAt, UptimeSeconds: now.Sub(r.startedAt).Seconds(),
		TotalRequests: r.total, Allowed: r.allowed, RateLimited: r.rateLimited,
		Unauthorised: r.unauthorised, UpstreamErrors: r.upstreamErrs,
		AverageLatencyMs: avg, ByStatusClass: classes, TopRoutes: routes,
	}
}
