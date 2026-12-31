package ratelimit

import (
	"sync"
	"time"
)

// SlidingWindow keeps the timestamps of recent requests and allows a new
// request only when fewer than Limit requests fall inside the rolling
// window ending at now. It is stricter than a fixed window because the
// boundary cannot be gamed by bursting either side of a minute tick.
type SlidingWindow struct {
	mu     sync.Mutex
	limit  int
	window time.Duration
	hits   []time.Time
}

// NewSlidingWindow creates an empty window. Invalid values are clamped.
func NewSlidingWindow(limit int, window time.Duration) *SlidingWindow {
	if limit < 1 {
		limit = 1
	}
	if window <= 0 {
		window = time.Minute
	}
	return &SlidingWindow{limit: limit, window: window}
}

// Allow records a request at now if the window has capacity.
func (w *SlidingWindow) Allow(now time.Time) Decision {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.prune(now)
	if len(w.hits) < w.limit {
		w.hits = append(w.hits, now)
		return Decision{
			Allowed: true, Limit: w.limit,
			Remaining: w.limit - len(w.hits),
			ResetAt:   w.hits[0].Add(w.window),
		}
	}
	reset := w.hits[0].Add(w.window)
	retry := reset.Sub(now)
	if retry < 0 {
		retry = 0
	}
	return Decision{
		Allowed: false, Limit: w.limit, Remaining: 0,
		RetryAfter: retry, ResetAt: reset,
	}
}

// Count returns how many requests are inside the window at now.
func (w *SlidingWindow) Count(now time.Time) int {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.prune(now)
	return len(w.hits)
}

func (w *SlidingWindow) prune(now time.Time) {
	cutoff := now.Add(-w.window)
	kept := w.hits[:0]
	for _, hit := range w.hits {
		if hit.After(cutoff) {
			kept = append(kept, hit)
		}
	}
	w.hits = kept
}
