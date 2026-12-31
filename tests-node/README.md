# Node reference test harness

This folder contains a small, dependency-free Node.js implementation of the
same algorithms used by the Go service — token bucket, sliding window,
circuit breaker, API-key scopes and route-policy matching — plus tests that
run with the built-in test runner:

```bash
cd tests-node
node --test
```

## Why it exists

The Go service is the real implementation and carries its own `go test`
suite under `internal/`. This harness mirrors the algorithm logic in plain
JavaScript so the behaviour can be executed and verified in environments
where a Go toolchain is not installed. It is a reference check, not a
replacement for running `go test ./...` (which the CI workflow does).
