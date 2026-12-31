package auth

import "testing"

func TestGenerateKeyFormatAndUniqueness(t *testing.T) {
	a, err := GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	b, err := GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	if len(a) != len("gw_live_")+48 {
		t.Fatalf("unexpected key length %d", len(a))
	}
	if a == b {
		t.Fatal("generated keys must differ")
	}
}

func TestHashAndVerifyRoundTrip(t *testing.T) {
	raw := "gw_live_synthetic_test_key"
	if !Verify(raw, HashKey(raw)) {
		t.Fatal("correct key should verify")
	}
	if Verify("gw_live_wrong", HashKey(raw)) {
		t.Fatal("wrong key must not verify")
	}
	if Verify("", HashKey(raw)) || Verify(raw, "") {
		t.Fatal("empty values must not verify")
	}
}

func TestPrefixHidesSecret(t *testing.T) {
	raw := "gw_live_1234567890abcdef"
	if got := Prefix(raw); got != "gw_live_1234" {
		t.Fatalf("prefix = %q", got)
	}
	if got := Prefix("short"); got != "short" {
		t.Fatalf("short prefix = %q", got)
	}
}

func TestHasScopeAndAdminOverride(t *testing.T) {
	key := Key{Scopes: []Scope{ScopeProxy}}
	if !key.HasScope(ScopeProxy) {
		t.Fatal("proxy scope should match")
	}
	if key.HasScope(ScopeManageKeys) {
		t.Fatal("missing scope must not match")
	}
	admin := Key{Scopes: []Scope{ScopeAdmin}}
	if !admin.HasScope(ScopeManageKeys) {
		t.Fatal("admin scope should imply every scope")
	}
}

func TestHasAllAndAnyScopes(t *testing.T) {
	key := Key{Scopes: []Scope{ScopeProxy, ScopeReadUsage}}
	if !key.HasAllScopes([]Scope{ScopeProxy, ScopeReadUsage}) {
		t.Fatal("all present scopes should pass")
	}
	if key.HasAllScopes([]Scope{ScopeProxy, ScopeAdmin}) {
		t.Fatal("a missing scope should fail HasAllScopes")
	}
	if !key.HasAnyScope([]Scope{ScopeAdmin, ScopeProxy}) {
		t.Fatal("one present scope should pass HasAnyScope")
	}
	if !key.HasAnyScope(nil) {
		t.Fatal("empty requirement should pass")
	}
}

func TestValidateScopesDeduplicatesAndRejectsUnknown(t *testing.T) {
	got, err := ValidateScopes([]Scope{ScopeProxy, ScopeProxy, ScopeReadUsage})
	if err != nil || len(got) != 2 {
		t.Fatalf("got %v, err %v", got, err)
	}
	if _, err := ValidateScopes([]Scope{Scope("delete:everything")}); err == nil {
		t.Fatal("unknown scope should be rejected")
	}
}

func TestParseBearer(t *testing.T) {
	cases := []struct {
		header string
		want   string
		ok     bool
	}{
		{"Bearer gw_live_abc", "gw_live_abc", true},
		{"bearer gw_live_abc", "gw_live_abc", true},
		{"gw_live_abc", "gw_live_abc", true},
		{"", "", false},
		{"Bearer ", "", false},
	}
	for _, tc := range cases {
		got, ok := ParseBearer(tc.header)
		if got != tc.want || ok != tc.ok {
			t.Fatalf("ParseBearer(%q) = %q,%v want %q,%v", tc.header, got, ok, tc.want, tc.ok)
		}
	}
}
