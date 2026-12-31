package circuitbreaker

import (
	"testing"
	"time"
)

var base = time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC)

func TestBreakerStartsClosed(t *testing.T) {
	b := New(3, 30*time.Second, 1)
	if !b.Allow(base) || b.Snapshot().State != StateClosed {
		t.Fatal("new breaker should be closed and allow calls")
	}
}

func TestBreakerOpensAfterThreshold(t *testing.T) {
	b := New(3, 30*time.Second, 1)
	for i := 0; i < 3; i++ {
		b.RecordFailure(base)
	}
	if b.Snapshot().State != StateOpen {
		t.Fatal("breaker should open at the failure threshold")
	}
	if b.Allow(base.Add(time.Second)) {
		t.Fatal("open breaker should reject calls")
	}
}

func TestBreakerSuccessResetsFailures(t *testing.T) {
	b := New(3, 30*time.Second, 1)
	b.RecordFailure(base)
	b.RecordFailure(base)
	b.RecordSuccess(base)
	b.RecordFailure(base)
	b.RecordFailure(base)
	if b.Snapshot().State != StateClosed {
		t.Fatal("success should reset the consecutive failure count")
	}
}

func TestBreakerHalfOpenAfterTimeout(t *testing.T) {
	b := New(1, 30*time.Second, 1)
	b.RecordFailure(base)
	if b.Allow(base.Add(29 * time.Second)) {
		t.Fatal("breaker should stay open before the timeout")
	}
	if !b.Allow(base.Add(30 * time.Second)) {
		t.Fatal("breaker should allow a probe after the timeout")
	}
	if b.Snapshot().State != StateHalfOpen {
		t.Fatal("breaker should be half-open during the probe")
	}
}

func TestBreakerClosesAfterSuccessfulProbe(t *testing.T) {
	b := New(1, 30*time.Second, 1)
	b.RecordFailure(base)
	b.Allow(base.Add(31 * time.Second))
	b.RecordSuccess(base.Add(31 * time.Second))
	if b.Snapshot().State != StateClosed {
		t.Fatal("successful probe should close the breaker")
	}
}

func TestBreakerReopensAfterFailedProbe(t *testing.T) {
	b := New(1, 30*time.Second, 1)
	b.RecordFailure(base)
	b.Allow(base.Add(31 * time.Second))
	b.RecordFailure(base.Add(31 * time.Second))
	if b.Snapshot().State != StateOpen {
		t.Fatal("failed probe should reopen the breaker")
	}
	if b.Allow(base.Add(32 * time.Second)) {
		t.Fatal("reopened breaker should reject until the next timeout")
	}
}

func TestBreakerCountsRejections(t *testing.T) {
	b := New(1, time.Minute, 1)
	b.RecordFailure(base)
	b.Allow(base.Add(time.Second))
	b.Allow(base.Add(2 * time.Second))
	if got := b.Snapshot().TotalRejected; got != 2 {
		t.Fatalf("rejected = %d, want 2", got)
	}
}

func TestBreakerNeedsMultipleProbeSuccesses(t *testing.T) {
	b := New(1, 10*time.Second, 2)
	b.RecordFailure(base)
	b.Allow(base.Add(11 * time.Second))
	b.RecordSuccess(base.Add(11 * time.Second))
	if b.Snapshot().State != StateHalfOpen {
		t.Fatal("one success should not close a two-success breaker")
	}
	b.RecordSuccess(base.Add(12 * time.Second))
	if b.Snapshot().State != StateClosed {
		t.Fatal("second success should close the breaker")
	}
}
