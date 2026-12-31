import { test } from "node:test";
import assert from "node:assert/strict";
import { hasScope, hasAllScopes, hasAnyScope, matchRoute, selectPolicy } from "./algorithms.mjs";

test("hasScope matches a granted scope only", () => {
  assert.equal(hasScope(["proxy"], "proxy"), true);
  assert.equal(hasScope(["proxy"], "manage:keys"), false);
});

test("admin scope implies every scope", () => {
  assert.equal(hasScope(["admin"], "manage:keys"), true);
  assert.equal(hasAllScopes(["admin"], ["proxy", "read:usage"]), true);
});

test("hasAllScopes requires every scope", () => {
  assert.equal(hasAllScopes(["proxy", "read:usage"], ["proxy", "read:usage"]), true);
  assert.equal(hasAllScopes(["proxy"], ["proxy", "admin"]), false);
});

test("hasAnyScope needs one match and passes empty requirements", () => {
  assert.equal(hasAnyScope(["proxy"], ["admin", "proxy"]), true);
  assert.equal(hasAnyScope(["proxy"], ["admin"]), false);
  assert.equal(hasAnyScope(["proxy"], []), true);
});

test("matchRoute handles exact paths", () => {
  assert.equal(matchRoute("/health", "/health"), true);
  assert.equal(matchRoute("/health", "/healthz"), false);
});

test("matchRoute handles wildcards and the base path", () => {
  assert.equal(matchRoute("/api/*", "/api/users"), true);
  assert.equal(matchRoute("/api/*", "/api"), true);
  assert.equal(matchRoute("/api/*", "/web/users"), false);
  assert.equal(matchRoute("/*", "/anything/at/all"), true);
});

test("matchRoute rejects empty inputs", () => {
  assert.equal(matchRoute("", "/api"), false);
  assert.equal(matchRoute("/api", ""), false);
});

test("selectPolicy prefers higher priority", () => {
  const policies = [
    { id: "broad", routePattern: "/api/*", priority: 1, enabled: true },
    { id: "strict", routePattern: "/api/*", priority: 10, enabled: true },
  ];
  assert.equal(selectPolicy(policies, "GET", "/api/users").id, "strict");
});

test("selectPolicy prefers the specific route at equal priority", () => {
  const policies = [
    { id: "broad", routePattern: "/api/*", priority: 5, enabled: true },
    { id: "exact", routePattern: "/api/users", priority: 5, enabled: true },
  ];
  assert.equal(selectPolicy(policies, "GET", "/api/users").id, "exact");
});

test("selectPolicy skips disabled and wrong-method policies", () => {
  const policies = [
    { id: "off", routePattern: "/api/*", priority: 99, enabled: false },
    { id: "post-only", routePattern: "/api/*", method: "POST", priority: 50, enabled: true },
    { id: "any", routePattern: "/api/*", priority: 1, enabled: true },
  ];
  assert.equal(selectPolicy(policies, "GET", "/api/users").id, "any");
  assert.equal(selectPolicy(policies, "POST", "/api/users").id, "post-only");
});

test("selectPolicy returns null when nothing matches", () => {
  const policies = [{ id: "a", routePattern: "/admin/*", priority: 1, enabled: true }];
  assert.equal(selectPolicy(policies, "GET", "/public"), null);
});
