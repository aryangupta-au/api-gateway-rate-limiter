// Package ratelimit implements the two limiting algorithms used by the
// gateway: a token bucket (smooth, allows short bursts) and a sliding
// window log (strict count over a rolling period). Both are safe for
// concurrent use and take an explicit clock value so tests are deterministic.
package ratelimit

import (
	"math"
	"sync"
	"time"
)

// Decision is the outcome of a rate-limit check.
type Decision struct {
	Allowed    bool
	Limit      int
	Remaining  int
	RetryAfter time.Duration
	ResetAt    time.Time
}

// TokenBucket refills continuously at a fixed rate up to a capacity.
// A request consumes one token; bursts up to Capacity are allowed.
type TokenBucket struct {
	mu            sync.Mutex
	capacity      float64
	refillPerSec  float64
	tokens        float64
	lastRefill    time.Time
}

// NewTokenBucket creates a full bucket. Invalid values are clamped to safe
// minimums so a bad policy cannot disable limiting entirely.
func NewTokenBucket(capacity int, refillPerSecond float64, now time.Time) *TokenBucket {
	if capacity < 1 {
		capacity = 1
	}
	if refillPerSecond <= 0 {
		refillPerSecond = 1
	}
	return &TokenBucket{
		capacity: float64(capacity), refillPerSec: refillPerSecond,
		tokens: float64(capacity), lastRefill: now,
	}
}

// Allow consumes one token if available at time now.
func (b *TokenBucket) Allow(now time.Time) Decision {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.refill(now)
	limit := int(b.capacity)
	if b.tokens >= 1 {
		b.tokens--
		return Decision{
			Allowed: true, Limit: limit,
			Remaining: int(math.Floor(b.tokens)),
			ResetAt:   b.fullAt(now),
		}
	}
	missing := 1 - b.tokens
	retry := time.Duration(missing / b.refillPerSec * float64(time.Second))
	if retry < time.Millisecond {
		retry = time.Millisecond
	}
	return Decision{
		Allowed: false, Limit: limit, Remaining: 0,
		RetryAfter: retry, ResetAt: now.Add(retry),
	}
}

// Peek reports the decision Allow would make, without consuming a token.
func (b *TokenBucket) Peek(now time.Time) Decision {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.refill(now)
	return Decision{
		Allowed: b.tokens >= 1, Limit: int(b.capacity),
		Remaining: int(math.Floor(b.tokens)), ResetAt: b.fullAt(now),
	}
}

func (b *TokenBucket) refill(now time.Time) {
	if now.Before(b.lastRefill) {
		return // clock moved backwards; never remove tokens
	}
	elapsed := now.Sub(b.lastRefill).Seconds()
	b.tokens = math.Min(b.capacity, b.tokens+elapsed*b.refillPerSec)
	b.lastRefill = now
}

func (b *TokenBucket) fullAt(now time.Time) time.Time {
	if b.tokens >= b.capacity {
		return now
	}
	seconds := (b.capacity - b.tokens) / b.refillPerSec
	return now.Add(time.Duration(seconds * float64(time.Second)))
}
