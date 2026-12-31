// Reference implementations mirroring the Go packages:
//   internal/ratelimit      -> TokenBucket, SlidingWindow, Limiter
//   internal/circuitbreaker -> CircuitBreaker
//   internal/auth           -> hasScope / hasAllScopes / hasAnyScope
//   internal/policy         -> matchRoute / selectPolicy
// Times are milliseconds since an arbitrary epoch, injected by callers so
// tests are deterministic (the Go code injects time.Time the same way).

export class TokenBucket {
  constructor(capacity, refillPerSecond, nowMs) {
    this.capacity = Math.max(1, capacity);
    this.refillPerSecond = refillPerSecond > 0 ? refillPerSecond : 1;
    this.tokens = this.capacity;
    this.lastRefill = nowMs;
  }

  refill(nowMs) {
    if (nowMs < this.lastRefill) return; // backwards clock never removes tokens
    const elapsedSeconds = (nowMs - this.lastRefill) / 1000;
    this.tokens = Math.min(this.capacity, this.tokens + elapsedSeconds * this.refillPerSecond);
    this.lastRefill = nowMs;
  }

  allow(nowMs) {
    this.refill(nowMs);
    if (this.tokens >= 1) {
      this.tokens -= 1;
      return { allowed: true, limit: this.capacity, remaining: Math.floor(this.tokens), retryAfterMs: 0 };
    }
    const missing = 1 - this.tokens;
    const retryAfterMs = Math.max(1, (missing / this.refillPerSecond) * 1000);
    return { allowed: false, limit: this.capacity, remaining: 0, retryAfterMs };
  }

  peek(nowMs) {
    this.refill(nowMs);
    return { allowed: this.tokens >= 1, limit: this.capacity, remaining: Math.floor(this.tokens) };
  }
}

export class SlidingWindow {
  constructor(limit, windowMs) {
    this.limit = Math.max(1, limit);
    this.windowMs = windowMs > 0 ? windowMs : 60_000;
    this.hits = [];
  }

  prune(nowMs) {
    const cutoff = nowMs - this.windowMs;
    this.hits = this.hits.filter((hit) => hit > cutoff);
  }

  allow(nowMs) {
    this.prune(nowMs);
    if (this.hits.length < this.limit) {
      this.hits.push(nowMs);
      return { allowed: true, limit: this.limit, remaining: this.limit - this.hits.length, retryAfterMs: 0 };
    }
    const resetAt = this.hits[0] + this.windowMs;
    return { allowed: false, limit: this.limit, remaining: 0, retryAfterMs: Math.max(0, resetAt - nowMs) };
  }

  count(nowMs) {
    this.prune(nowMs);
    return this.hits.length;
  }
}

export class Limiter {
  constructor() {
    this.buckets = new Map();
    this.windows = new Map();
  }

  check(identity, policy, nowMs) {
    const key = `${policy.id}|${identity}`;
    if (policy.algorithm === "sliding_window") {
      if (!this.windows.has(key)) {
        this.windows.set(key, new SlidingWindow(policy.windowLimit, policy.windowSeconds * 1000));
      }
      return this.windows.get(key).allow(nowMs);
    }
    if (!this.buckets.has(key)) {
      this.buckets.set(key, new TokenBucket(policy.capacity, policy.refillPerSecond, nowMs));
    }
    return this.buckets.get(key).allow(nowMs);
  }

  trackedIdentities() {
    return this.buckets.size + this.windows.size;
  }
}

export class CircuitBreaker {
  constructor(failureThreshold, resetTimeoutMs, successThreshold = 1) {
    this.failureThreshold = Math.max(1, failureThreshold);
    this.resetTimeoutMs = resetTimeoutMs > 0 ? resetTimeoutMs : 30_000;
    this.successThreshold = Math.max(1, successThreshold);
    this.state = "closed";
    this.consecutiveFails = 0;
    this.halfOpenSuccess = 0;
    this.openedAt = 0;
    this.totalRejected = 0;
  }

  allow(nowMs) {
    if (this.state === "open") {
      if (nowMs - this.openedAt >= this.resetTimeoutMs) {
        this.state = "half_open";
        this.halfOpenSuccess = 0;
        return true;
      }
      this.totalRejected += 1;
      return false;
    }
    return true;
  }

  recordSuccess() {
    if (this.state === "half_open") {
      this.halfOpenSuccess += 1;
      if (this.halfOpenSuccess >= this.successThreshold) {
        this.state = "closed";
        this.consecutiveFails = 0;
        this.halfOpenSuccess = 0;
      }
    } else if (this.state === "closed") {
      this.consecutiveFails = 0;
    }
  }

  recordFailure(nowMs) {
    if (this.state === "half_open") {
      this.open(nowMs);
      return;
    }
    this.consecutiveFails += 1;
    if (this.consecutiveFails >= this.failureThreshold) this.open(nowMs);
  }

  open(nowMs) {
    this.state = "open";
    this.openedAt = nowMs;
    this.halfOpenSuccess = 0;
  }
}

export function hasScope(scopes, required) {
  return scopes.some((scope) => scope === required || scope === "admin");
}

export function hasAllScopes(scopes, required) {
  return required.every((scope) => hasScope(scopes, scope));
}

export function hasAnyScope(scopes, required) {
  if (required.length === 0) return true;
  return required.some((scope) => hasScope(scopes, scope));
}

export function matchRoute(pattern, path) {
  if (!pattern || !path) return false;
  if (pattern.endsWith("/*")) {
    const prefix = pattern.slice(0, -1); // keeps trailing slash
    return path.startsWith(prefix) || path === prefix.slice(0, -1);
  }
  return pattern === path;
}

function specificity(pattern) {
  return pattern.length + (pattern.endsWith("/*") ? 0 : 1000);
}

export function selectPolicy(policies, method, path) {
  const matches = policies.filter(
    (policy) =>
      policy.enabled &&
      (!policy.method || policy.method.toUpperCase() === method.toUpperCase()) &&
      matchRoute(policy.routePattern, path),
  );
  if (matches.length === 0) return null;
  matches.sort((a, b) => {
    if (b.priority !== a.priority) return b.priority - a.priority;
    return specificity(b.routePattern) - specificity(a.routePattern);
  });
  return matches[0];
}
