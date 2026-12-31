// Package auth handles API-key authentication and scope authorisation.
//
// Raw API keys are never stored. Only a SHA-256 hash and a short display
// prefix are kept, so a database leak does not hand out usable credentials.
// Hash comparison uses crypto/subtle to avoid timing side channels.
package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"strings"
)

// Scope is a permission granted to an API key, for example "read:usage".
type Scope string

const (
	ScopeProxy       Scope = "proxy"
	ScopeReadUsage   Scope = "read:usage"
	ScopeManageKeys  Scope = "manage:keys"
	ScopeManageRules Scope = "manage:policies"
	ScopeAdmin       Scope = "admin"
)

// ValidScopes is the closed set of scopes the gateway understands.
var ValidScopes = map[Scope]bool{
	ScopeProxy: true, ScopeReadUsage: true, ScopeManageKeys: true,
	ScopeManageRules: true, ScopeAdmin: true,
}

// Key is the stored representation of an API key. Hash is hex-encoded SHA-256.
type Key struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Prefix  string  `json:"prefix"`
	Hash    string  `json:"-"`
	Scopes  []Scope `json:"scopes"`
	Enabled bool    `json:"enabled"`
}

// GenerateKey creates a new raw key in the form gw_live_<48 hex chars>.
// The caller must show the raw value once and store only HashKey(raw).
func GenerateKey() (string, error) {
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate api key: %w", err)
	}
	return "gw_live_" + hex.EncodeToString(buf), nil
}

// HashKey returns the hex SHA-256 digest stored for a raw key.
func HashKey(raw string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(raw)))
	return hex.EncodeToString(sum[:])
}

// Prefix returns the non-secret display prefix of a raw key.
func Prefix(raw string) string {
	raw = strings.TrimSpace(raw)
	if len(raw) <= 12 {
		return raw
	}
	return raw[:12]
}

// Verify reports whether raw matches the stored hash, in constant time.
func Verify(raw, storedHash string) bool {
	if raw == "" || storedHash == "" {
		return false
	}
	candidate := HashKey(raw)
	return subtle.ConstantTimeCompare([]byte(candidate), []byte(storedHash)) == 1
}

// HasScope reports whether the key carries scope (or the admin scope).
func (k Key) HasScope(scope Scope) bool {
	for _, s := range k.Scopes {
		if s == scope || s == ScopeAdmin {
			return true
		}
	}
	return false
}

// HasAllScopes reports whether the key carries every required scope.
func (k Key) HasAllScopes(required []Scope) bool {
	for _, scope := range required {
		if !k.HasScope(scope) {
			return false
		}
	}
	return true
}

// HasAnyScope reports whether the key carries at least one required scope.
// An empty requirement list is satisfied by any authenticated key.
func (k Key) HasAnyScope(required []Scope) bool {
	if len(required) == 0 {
		return true
	}
	for _, scope := range required {
		if k.HasScope(scope) {
			return true
		}
	}
	return false
}

// ValidateScopes checks every scope is known and removes duplicates,
// preserving first-seen order.
func ValidateScopes(scopes []Scope) ([]Scope, error) {
	seen := map[Scope]bool{}
	out := make([]Scope, 0, len(scopes))
	for _, s := range scopes {
		s = Scope(strings.TrimSpace(string(s)))
		if !ValidScopes[s] {
			return nil, fmt.Errorf("unknown scope %q", s)
		}
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out, nil
}

// ParseBearer extracts the token from an Authorization header value.
// It accepts "Bearer <token>" and, for convenience in local testing, a bare
// token. The second return value reports whether a token was present.
func ParseBearer(header string) (string, bool) {
	header = strings.TrimSpace(header)
	if header == "" {
		return "", false
	}
	if len(header) > 7 && strings.EqualFold(header[:7], "Bearer ") {
		token := strings.TrimSpace(header[7:])
		return token, token != ""
	}
	return header, true
}

// VerifyHash compares two stored hashes in constant time. It lets the store
// look a key up by hash without re-hashing an already-hashed value.
func VerifyHash(candidateHash, storedHash string) bool {
	if candidateHash == "" || storedHash == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(candidateHash), []byte(storedHash)) == 1
}
