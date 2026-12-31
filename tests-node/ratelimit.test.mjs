import { test } from "node:test";
import assert from "node:assert/strict";
import { TokenBucket, SlidingWindow, Limiter } from "./algorithms.mjs";

const T0 = 1_700_000_000_000;

test("token bucket allows a burst up to capacity then rejects", () => {
  const bucket = new TokenBucket(3, 1, T0);
  assert.equal(bucket.allow(T0).allowed, true);
  assert.equal(bucket.allow(T0).allowed, true);
  assert.equal(bucket.allow(T0).allowed, true);
  assert.equal(bucket.allow(T0).allowed, false);
});

test("token bucket remaining counts down", () => {
  const bucket = new TokenBucket(5, 1, T0);
  assert.equal(bucket.allow(T0).remaining, 4);
  assert.equal(bucket.allow(T0).remaining, 3);
});

test("token bucket refills over time", () => {
  const bucket = new TokenBucket(2, 1, T0);
  bucket.allow(T0);
  bucket.allow(T0);
  assert.equal(bucket.allow(T0).allowed, false);
  assert.equal(bucket.allow(T0 + 2000).allowed, true);
});

test("token bucket refill caps at capacity", () => {
  const bucket = new TokenBucket(2, 10, T0);
  bucket.allow(T0);
  assert.equal(bucket.peek(T0 + 3_600_000).remaining, 2);
});

test("token bucket retry-after is positive and within one refill period", () => {
  const bucket = new TokenBucket(1, 0.5, T0);
  bucket.allow(T0);
  const decision = bucket.allow(T0);
  assert.equal(decision.allowed, false);
  assert.ok(decision.retryAfterMs > 0 && decision.retryAfterMs <= 2000);
});

test("token bucket peek does not consume", () => {
  const bucket = new TokenBucket(1, 1, T0);
  assert.equal(bucket.peek(T0).allowed, true);
  assert.equal(bucket.peek(T0).allowed, true);
  assert.equal(bucket.allow(T0).allowed, true);
});

test("token bucket clamps invalid values", () => {
  const bucket = new TokenBucket(0, 0, T0);
  assert.equal(bucket.allow(T0).allowed, true);
  assert.equal(bucket.allow(T0).allowed, false);
});

test("token bucket backwards clock keeps tokens", () => {
  const bucket = new TokenBucket(2, 1, T0);
  bucket.allow(T0);
  assert.equal(bucket.peek(T0 - 3_600_000).remaining, 1);
});

test("sliding window allows up to the limit then rejects", () => {
  const window = new SlidingWindow(3, 60_000);
  assert.equal(window.allow(T0).allowed, true);
  assert.equal(window.allow(T0 + 1000).allowed, true);
  assert.equal(window.allow(T0 + 2000).allowed, true);
  assert.equal(window.allow(T0 + 3000).allowed, false);
});

test("sliding window expires old hits", () => {
  const window = new SlidingWindow(1, 60_000);
  window.allow(T0);
  assert.equal(window.allow(T0 + 30_000).allowed, false);
  assert.equal(window.allow(T0 + 61_000).allowed, true);
});

test("sliding window remaining and retry-after", () => {
  const window = new SlidingWindow(2, 60_000);
  assert.equal(window.allow(T0).remaining, 1);
  window.allow(T0 + 1000);
  const decision = window.allow(T0 + 2000);
  assert.equal(decision.allowed, false);
  assert.ok(decision.retryAfterMs > 0 && decision.retryAfterMs <= 60_000);
});

test("sliding window count prunes expired hits", () => {
  const window = new SlidingWindow(10, 60_000);
  window.allow(T0);
  window.allow(T0 + 1000);
  assert.equal(window.count(T0 + 2000), 2);
  assert.equal(window.count(T0 + 120_000), 0);
});

test("sliding window clamps invalid values", () => {
  const window = new SlidingWindow(0, 0);
  assert.equal(window.allow(T0).allowed, true);
  assert.equal(window.allow(T0).allowed, false);
});

test("limiter isolates identities", () => {
  const limiter = new Limiter();
  const policy = { id: "p1", algorithm: "token_bucket", capacity: 1, refillPerSecond: 0.01 };
  assert.equal(limiter.check("key-a", policy, T0).allowed, true);
  assert.equal(limiter.check("key-a", policy, T0).allowed, false);
  assert.equal(limiter.check("key-b", policy, T0).allowed, true);
});

test("limiter separates policies for the same identity", () => {
  const limiter = new Limiter();
  const p1 = { id: "p1", algorithm: "sliding_window", windowLimit: 1, windowSeconds: 60 };
  const p2 = { id: "p2", algorithm: "sliding_window", windowLimit: 1, windowSeconds: 60 };
  limiter.check("key-a", p1, T0);
  assert.equal(limiter.check("key-a", p2, T0).allowed, true);
  assert.equal(limiter.trackedIdentities(), 2);
});
