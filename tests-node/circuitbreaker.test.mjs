import { test } from "node:test";
import assert from "node:assert/strict";
import { CircuitBreaker } from "./algorithms.mjs";

const T0 = 1_700_000_000_000;

test("breaker starts closed and allows calls", () => {
  const breaker = new CircuitBreaker(3, 30_000);
  assert.equal(breaker.state, "closed");
  assert.equal(breaker.allow(T0), true);
});

test("breaker opens after the failure threshold", () => {
  const breaker = new CircuitBreaker(3, 30_000);
  breaker.recordFailure(T0);
  breaker.recordFailure(T0);
  assert.equal(breaker.state, "closed");
  breaker.recordFailure(T0);
  assert.equal(breaker.state, "open");
  assert.equal(breaker.allow(T0 + 1000), false);
});

test("success resets consecutive failures", () => {
  const breaker = new CircuitBreaker(3, 30_000);
  breaker.recordFailure(T0);
  breaker.recordFailure(T0);
  breaker.recordSuccess();
  breaker.recordFailure(T0);
  breaker.recordFailure(T0);
  assert.equal(breaker.state, "closed");
});

test("breaker half-opens after the reset timeout", () => {
  const breaker = new CircuitBreaker(1, 30_000);
  breaker.recordFailure(T0);
  assert.equal(breaker.allow(T0 + 29_000), false);
  assert.equal(breaker.allow(T0 + 30_000), true);
  assert.equal(breaker.state, "half_open");
});

test("successful probe closes the breaker", () => {
  const breaker = new CircuitBreaker(1, 30_000);
  breaker.recordFailure(T0);
  breaker.allow(T0 + 31_000);
  breaker.recordSuccess();
  assert.equal(breaker.state, "closed");
});

test("failed probe reopens the breaker", () => {
  const breaker = new CircuitBreaker(1, 30_000);
  breaker.recordFailure(T0);
  breaker.allow(T0 + 31_000);
  breaker.recordFailure(T0 + 31_000);
  assert.equal(breaker.state, "open");
  assert.equal(breaker.allow(T0 + 32_000), false);
});

test("breaker counts fail-fast rejections", () => {
  const breaker = new CircuitBreaker(1, 60_000);
  breaker.recordFailure(T0);
  breaker.allow(T0 + 1000);
  breaker.allow(T0 + 2000);
  assert.equal(breaker.totalRejected, 2);
});

test("breaker can require multiple probe successes", () => {
  const breaker = new CircuitBreaker(1, 10_000, 2);
  breaker.recordFailure(T0);
  breaker.allow(T0 + 11_000);
  breaker.recordSuccess();
  assert.equal(breaker.state, "half_open");
  breaker.recordSuccess();
  assert.equal(breaker.state, "closed");
});
