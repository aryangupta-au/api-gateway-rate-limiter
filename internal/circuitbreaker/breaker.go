// Package circuitbreaker implements a circuit breaker that protects the
// upstream service: after repeated failures the breaker opens and requests
// fail fast, then a half-open probe decides whether traffic may resume.
package circuitbreaker

import (
	"errors"
	"sync"
	"time"
)

// State is the breaker's current state.
type State string

const (
	StateClosed   State = "closed"
	StateOpen     State = "open"
	StateHalfOpen State = "half_open"
)

// ErrOpen is returned when a call is rejected without touching the upstream.
var ErrOpen = errors.New("circuit breaker is open")

// Breaker is safe for concurrent use. The clock is injected through the
// now parameters so state transitions are testable without sleeping.
type Breaker struct {
	mu               sync.Mutex
	failureThreshold int
	resetTimeout     time.Duration
	successThreshold int
	state            State
	consecutiveFails int
	halfOpenSuccess  int
	openedAt         time.Time
	totalRejected    int
}

// New creates a closed breaker. Invalid values are clamped to minimums.
func New(failureThreshold int, resetTimeout time.Duration, successThreshold int) *Breaker {
	if failureThreshold < 1 {
		failureThreshold = 1
	}
	if resetTimeout <= 0 {
		resetTimeout = 30 * time.Second
	}
	if successThreshold < 1 {
		successThreshold = 1
	}
	return &Breaker{
		failureThreshold: failureThreshold,
		resetTimeout:     resetTimeout,
		successThreshold: successThreshold,
		state:            StateClosed,
	}
}

// Allow reports whether a call may proceed at time now. An open breaker
// whose reset timeout has elapsed moves to half-open and allows a probe.
func (b *Breaker) Allow(now time.Time) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.state == StateOpen {
		if now.Sub(b.openedAt) >= b.resetTimeout {
			b.state = StateHalfOpen
			b.halfOpenSuccess = 0
			return true
		}
		b.totalRejected++
		return false
	}
	return true
}

// RecordSuccess notes a successful upstream call at time now.
func (b *Breaker) RecordSuccess(now time.Time) {
	b.mu.Lock()
	defer b.mu.Unlock()
	switch b.state {
	case StateHalfOpen:
		b.halfOpenSuccess++
		if b.halfOpenSuccess >= b.successThreshold {
			b.state = StateClosed
			b.consecutiveFails = 0
			b.halfOpenSuccess = 0
		}
	case StateClosed:
		b.consecutiveFails = 0
	}
}

// RecordFailure notes a failed upstream call at time now. Reaching the
// failure threshold (or failing a half-open probe) opens the breaker.
func (b *Breaker) RecordFailure(now time.Time) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.state == StateHalfOpen {
		b.open(now)
		return
	}
	b.consecutiveFails++
	if b.consecutiveFails >= b.failureThreshold {
		b.open(now)
	}
}

func (b *Breaker) open(now time.Time) {
	b.state = StateOpen
	b.openedAt = now
	b.halfOpenSuccess = 0
}

// Snapshot is a point-in-time view for health and admin endpoints.
type Snapshot struct {
	State            State `json:"state"`
	ConsecutiveFails int   `json:"consecutive_failures"`
	TotalRejected    int   `json:"total_rejected"`
}

// Snapshot returns the current breaker state without mutating it.
func (b *Breaker) Snapshot() Snapshot {
	b.mu.Lock()
	defer b.mu.Unlock()
	return Snapshot{
		State: b.state, ConsecutiveFails: b.consecutiveFails,
		TotalRejected: b.totalRejected,
	}
}
