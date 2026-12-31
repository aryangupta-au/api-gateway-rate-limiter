package ratelimit

import (
	"sync"
	"time"
)

// Algorithm names a limiting strategy a policy can select.
type Algorithm string

const (
	AlgorithmTokenBucket   Algorithm = "token_bucket"
	AlgorithmSlidingWindow Algorithm = "sliding_window"
)

// Policy describes how one route (or the default) is limited.
type Policy struct {
	ID              string
	Name            string
	RoutePattern    string
	Method          string // empty means any method
	Algorithm       Algorithm
	Capacity        int
	RefillPerSecond float64
	WindowLimit     int
	WindowSeconds   int
	Priority        int
	Enabled         bool
}

// Limiter owns per-identity buckets/windows. Identities are API key IDs for
// authenticated traffic and client IPs for anonymous traffic, so one noisy
// client cannot exhaust another client's allowance.
type Limiter struct {
	mu      sync.Mutex
	buckets map[string]*TokenBucket
	windows map[string]*SlidingWindow
}

// NewLimiter creates an empty limiter registry.
func NewLimiter() *Limiter {
	return &Limiter{
		buckets: map[string]*TokenBucket{},
		windows: map[string]*SlidingWindow{},
	}
}

// Check applies policy to identity at time now, creating state on first use.
// The map key includes the policy ID so different routes limit separately.
func (l *Limiter) Check(identity string, policy Policy, now time.Time) Decision {
	key := policy.ID + "|" + identity
	if policy.Algorithm == AlgorithmSlidingWindow {
		l.mu.Lock()
		window, ok := l.windows[key]
		if !ok {
			window = NewSlidingWindow(policy.WindowLimit, time.Duration(policy.WindowSeconds)*time.Second)
			l.windows[key] = window
		}
		l.mu.Unlock()
		return window.Allow(now)
	}
	l.mu.Lock()
	bucket, ok := l.buckets[key]
	if !ok {
		bucket = NewTokenBucket(policy.Capacity, policy.RefillPerSecond, now)
		l.buckets[key] = bucket
	}
	l.mu.Unlock()
	return bucket.Allow(now)
}

// TrackedIdentities reports how many limiter states are held in memory.
// Exposed for the admin usage endpoint and operational visibility.
func (l *Limiter) TrackedIdentities() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.buckets) + len(l.windows)
}
