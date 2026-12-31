package ratelimit

import (
	"testing"
	"time"
)

var base = time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC)

func TestTokenBucketAllowsBurstUpToCapacity(t *testing.T) {
	b := NewTokenBucket(3, 1, base)
	for i := 0; i < 3; i++ {
		if d := b.Allow(base); !d.Allowed {
			t.Fatalf("request %d should be allowed", i+1)
		}
	}
	if d := b.Allow(base); d.Allowed {
		t.Fatal("fourth request should be rejected")
	}
}

func TestTokenBucketRemainingCountsDown(t *testing.T) {
	b := NewTokenBucket(5, 1, base)
	if d := b.Allow(base); d.Remaining != 4 {
		t.Fatalf("remaining = %d, want 4", d.Remaining)
	}
	if d := b.Allow(base); d.Remaining != 3 {
		t.Fatalf("remaining = %d, want 3", d.Remaining)
	}
}

func TestTokenBucketRefillsOverTime(t *testing.T) {
	b := NewTokenBucket(2, 1, base)
	b.Allow(base)
	b.Allow(base)
	if b.Allow(base).Allowed {
		t.Fatal("empty bucket should reject")
	}
	if !b.Allow(base.Add(2 * time.Second)).Allowed {
		t.Fatal("bucket should refill after two seconds")
	}
}

func TestTokenBucketRefillCapsAtCapacity(t *testing.T) {
	b := NewTokenBucket(2, 10, base)
	b.Allow(base)
	d := b.Peek(base.Add(time.Hour))
	if d.Remaining != 2 {
		t.Fatalf("remaining = %d, want capped at 2", d.Remaining)
	}
}

func TestTokenBucketRetryAfterIsPositive(t *testing.T) {
	b := NewTokenBucket(1, 0.5, base)
	b.Allow(base)
	d := b.Allow(base)
	if d.Allowed || d.RetryAfter <= 0 {
		t.Fatalf("expected rejection with retry-after, got %+v", d)
	}
	if d.RetryAfter > 2*time.Second {
		t.Fatalf("retry-after %v longer than one refill period", d.RetryAfter)
	}
}

func TestTokenBucketPeekDoesNotConsume(t *testing.T) {
	b := NewTokenBucket(1, 1, base)
	if !b.Peek(base).Allowed || !b.Peek(base).Allowed {
		t.Fatal("peek should not consume the only token")
	}
	if !b.Allow(base).Allowed {
		t.Fatal("token should still be available after peeking")
	}
}

func TestTokenBucketClampsInvalidValues(t *testing.T) {
	b := NewTokenBucket(0, 0, base)
	if !b.Allow(base).Allowed {
		t.Fatal("clamped bucket should allow its single token")
	}
	if b.Allow(base).Allowed {
		t.Fatal("clamped bucket should then reject")
	}
}

func TestTokenBucketBackwardsClockKeepsTokens(t *testing.T) {
	b := NewTokenBucket(2, 1, base)
	b.Allow(base)
	d := b.Peek(base.Add(-time.Hour))
	if d.Remaining != 1 {
		t.Fatalf("remaining = %d, want 1 after backwards clock", d.Remaining)
	}
}

func TestSlidingWindowAllowsUpToLimit(t *testing.T) {
	w := NewSlidingWindow(3, time.Minute)
	for i := 0; i < 3; i++ {
		if !w.Allow(base.Add(time.Duration(i) * time.Second)).Allowed {
			t.Fatalf("request %d should be allowed", i+1)
		}
	}
	if w.Allow(base.Add(3 * time.Second)).Allowed {
		t.Fatal("fourth request inside window should be rejected")
	}
}

func TestSlidingWindowExpiresOldHits(t *testing.T) {
	w := NewSlidingWindow(1, time.Minute)
	w.Allow(base)
	if w.Allow(base.Add(30 * time.Second)).Allowed {
		t.Fatal("second request inside window should be rejected")
	}
	if !w.Allow(base.Add(61 * time.Second)).Allowed {
		t.Fatal("request after window should be allowed")
	}
}

func TestSlidingWindowRemainingAndRetry(t *testing.T) {
	w := NewSlidingWindow(2, time.Minute)
	if d := w.Allow(base); d.Remaining != 1 {
		t.Fatalf("remaining = %d, want 1", d.Remaining)
	}
	w.Allow(base.Add(time.Second))
	d := w.Allow(base.Add(2 * time.Second))
	if d.Allowed || d.RetryAfter <= 0 || d.RetryAfter > time.Minute {
		t.Fatalf("unexpected rejection decision %+v", d)
	}
}

func TestSlidingWindowCountPrunes(t *testing.T) {
	w := NewSlidingWindow(10, time.Minute)
	w.Allow(base)
	w.Allow(base.Add(time.Second))
	if got := w.Count(base.Add(2 * time.Second)); got != 2 {
		t.Fatalf("count = %d, want 2", got)
	}
	if got := w.Count(base.Add(2 * time.Minute)); got != 0 {
		t.Fatalf("count after expiry = %d, want 0", got)
	}
}

func TestSlidingWindowClampsInvalidValues(t *testing.T) {
	w := NewSlidingWindow(0, 0)
	if !w.Allow(base).Allowed {
		t.Fatal("clamped window should allow one request")
	}
	if w.Allow(base).Allowed {
		t.Fatal("clamped window should reject the second request")
	}
}

func TestLimiterIsolatesIdentities(t *testing.T) {
	l := NewLimiter()
	p := Policy{ID: "p1", Algorithm: AlgorithmTokenBucket, Capacity: 1, RefillPerSecond: 0.01}
	if !l.Check("key-a", p, base).Allowed {
		t.Fatal("first identity should be allowed")
	}
	if l.Check("key-a", p, base).Allowed {
		t.Fatal("first identity should now be limited")
	}
	if !l.Check("key-b", p, base).Allowed {
		t.Fatal("second identity must have its own allowance")
	}
}

func TestLimiterSeparatesPolicies(t *testing.T) {
	l := NewLimiter()
	p1 := Policy{ID: "p1", Algorithm: AlgorithmSlidingWindow, WindowLimit: 1, WindowSeconds: 60}
	p2 := Policy{ID: "p2", Algorithm: AlgorithmSlidingWindow, WindowLimit: 1, WindowSeconds: 60}
	l.Check("key-a", p1, base)
	if !l.Check("key-a", p2, base).Allowed {
		t.Fatal("a different policy should have separate state")
	}
	if got := l.TrackedIdentities(); got != 2 {
		t.Fatalf("tracked identities = %d, want 2", got)
	}
}
