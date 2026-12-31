// Package policy matches incoming requests to rate-limit policies.
//
// Matching rules, in order: disabled policies never match; the HTTP method
// must match when the policy names one; the route pattern must match the
// path (exact, or a trailing "/*" prefix wildcard). Among matches the
// highest priority wins, then the longest pattern (most specific route).
package policy

import (
	"sort"
	"strings"

	"github.com/aryangupta-au/api-gateway-rate-limiter/internal/ratelimit"
)

// MatchRoute reports whether pattern matches path.
// Supported forms: "/health" (exact), "/api/*" (prefix), "/*" (all).
func MatchRoute(pattern, path string) bool {
	if pattern == "" || path == "" {
		return false
	}
	if strings.HasSuffix(pattern, "/*") {
		prefix := strings.TrimSuffix(pattern, "*") // keeps trailing slash
		return strings.HasPrefix(path, prefix) || path == strings.TrimSuffix(prefix, "/")
	}
	return pattern == path
}

// Specificity ranks patterns so narrower routes beat broad wildcards.
func Specificity(pattern string) int {
	score := len(pattern)
	if !strings.HasSuffix(pattern, "/*") {
		score += 1000 // exact routes always outrank wildcards of similar length
	}
	return score
}

// Select returns the best enabled policy for a request, or false when no
// policy matches (the caller then applies its default policy).
func Select(policies []ratelimit.Policy, method, path string) (ratelimit.Policy, bool) {
	matches := make([]ratelimit.Policy, 0, len(policies))
	for _, p := range policies {
		if !p.Enabled {
			continue
		}
		if p.Method != "" && !strings.EqualFold(p.Method, method) {
			continue
		}
		if !MatchRoute(p.RoutePattern, path) {
			continue
		}
		matches = append(matches, p)
	}
	if len(matches) == 0 {
		return ratelimit.Policy{}, false
	}
	sort.SliceStable(matches, func(i, j int) bool {
		if matches[i].Priority != matches[j].Priority {
			return matches[i].Priority > matches[j].Priority
		}
		return Specificity(matches[i].RoutePattern) > Specificity(matches[j].RoutePattern)
	})
	return matches[0], true
}
