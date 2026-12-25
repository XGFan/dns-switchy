package util

import (
	"strings"
	"testing"
)

func TestDomainSet_match(t *testing.T) {
	var set = NewDomainSet([]string{
		"qq.com",
		"a.qq.com",
		"b.qq.com",
		"cn",
		"z.cn",
		"google.com",
	})
	tests := []struct {
		testDomain string
		want       bool
	}{
		{testDomain: "qqq.com", want: false},
		{testDomain: "s.qq.com", want: true},
		{testDomain: "ffff.cn", want: true},
		{testDomain: "google.com", want: true},
		{testDomain: "ggoogle.com", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.testDomain, func(t *testing.T) {
			if got := set.MatchDomain(tt.testDomain); got != tt.want {
				t.Errorf("match() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDomainMatcherBlacklistOnlyAllowAllExceptBlacklist(t *testing.T) {
	matcher, err := NewDomainMatcher([]string{"!blocked.example.com"})
	if err != nil {
		t.Fatalf("NewDomainMatcher() error = %v", err)
	}

	tests := []struct {
		name   string
		domain string
		want   bool
	}{
		{name: "BlacklistOnlyExactDomain", domain: "blocked.example.com", want: false},
		{name: "BlacklistOnlySubDomain", domain: "api.blocked.example.com", want: false},
		{name: "BlacklistOnlyUnlistedDomain", domain: "allowed.example.com", want: true},
		{name: "BlacklistOnlyOtherSuffix", domain: "example.net", want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := matcher.MatchDomain(tt.domain); got != tt.want {
				t.Fatalf("MatchDomain(%q) = %v, want %v", tt.domain, got, tt.want)
			}
		})
	}
}

func TestDomainMatcherNormalize(t *testing.T) {
	matcher, err := NewDomainMatcher([]string{"  ExAmPlE.COM.  ", " !  Bad.Example.COM.  "})
	if err != nil {
		t.Fatalf("NewDomainMatcher() error = %v", err)
	}

	tests := []struct {
		name   string
		domain string
		want   bool
	}{
		{name: "ExactMatchCanonicalized", domain: " example.com. ", want: true},
		{name: "SubdomainCanonicalized", domain: "WWW.Example.com.", want: true},
		{name: "BlacklistedCanonicalized", domain: "bad.example.com.", want: false},
		{name: "BlacklistedSubdomainCanonicalized", domain: "Api.Bad.Example.COM.", want: false},
		{name: "OtherSuffixRejected", domain: "other.example.net.", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := matcher.MatchDomain(tt.domain); got != tt.want {
				t.Fatalf("MatchDomain(%q) = %v, want %v", tt.domain, got, tt.want)
			}
		})
	}
}

func TestNewQueryTypeMatcherInvalidQueryType(t *testing.T) {
	_, err := NewQueryTypeMatcher([]string{" A ", "NOT_A_DNS_TYPE"})
	if err == nil {
		t.Fatal("NewQueryTypeMatcher() error = nil, want constructor failure")
	}
	if !strings.Contains(err.Error(), "unknown query type") {
		t.Fatalf("NewQueryTypeMatcher() error = %v, want unknown query type", err)
	}
}

func TestDomainMatcherFullMatch(t *testing.T) {
	matcher, err := NewDomainMatcher([]string{"full:example.com"})
	if err != nil {
		t.Fatalf("NewDomainMatcher() error = %v", err)
	}
	tests := []struct {
		domain string
		want   bool
	}{
		{"example.com", true},
		{"EXAMPLE.COM", true},
		{"sub.example.com", false},
		{"notexample.com", false},
		{"example.com.cn", false},
	}
	for _, tt := range tests {
		t.Run(tt.domain, func(t *testing.T) {
			if got := matcher.MatchDomain(tt.domain); got != tt.want {
				t.Fatalf("MatchDomain(%q) = %v, want %v", tt.domain, got, tt.want)
			}
		})
	}
}

func TestDomainMatcherKeyword(t *testing.T) {
	matcher, err := NewDomainMatcher([]string{"keyword:google"})
	if err != nil {
		t.Fatalf("NewDomainMatcher() error = %v", err)
	}
	tests := []struct {
		domain string
		want   bool
	}{
		{"google.com", true},
		{"www.google.com", true},
		{"mail.google.co.jp", true},
		{"ungoogle.me", true},
		{"example.com", false},
	}
	for _, tt := range tests {
		t.Run(tt.domain, func(t *testing.T) {
			if got := matcher.MatchDomain(tt.domain); got != tt.want {
				t.Fatalf("MatchDomain(%q) = %v, want %v", tt.domain, got, tt.want)
			}
		})
	}
}

func TestDomainMatcherRegexp(t *testing.T) {
	matcher, err := NewDomainMatcher([]string{`regexp:^.+-mihayo\.akamaized\.net$`})
	if err != nil {
		t.Fatalf("NewDomainMatcher() error = %v", err)
	}
	tests := []struct {
		domain string
		want   bool
	}{
		{"cdn-mihayo.akamaized.net", true},
		{"ab-mihayo.akamaized.net", true},
		{"mihayo.akamaized.net", false},
		{"other.example.com", false},
	}
	for _, tt := range tests {
		t.Run(tt.domain, func(t *testing.T) {
			if got := matcher.MatchDomain(tt.domain); got != tt.want {
				t.Fatalf("MatchDomain(%q) = %v, want %v", tt.domain, got, tt.want)
			}
		})
	}
}

func TestDomainMatcherRegexpInvalid(t *testing.T) {
	_, err := NewDomainMatcher([]string{`regexp:[invalid`})
	if err == nil {
		t.Fatal("NewDomainMatcher() error = nil, want regexp compile error")
	}
	if !strings.Contains(err.Error(), "invalid regexp rule") {
		t.Fatalf("NewDomainMatcher() error = %v, want 'invalid regexp rule'", err)
	}
}

func TestDomainMatcherMixedTypes(t *testing.T) {
	matcher, err := NewDomainMatcher([]string{
		"example.com",
		"full:exact.org",
		"keyword:tracker",
		`regexp:^ad\d+\.`,
		"!blocked.example.com",
	})
	if err != nil {
		t.Fatalf("NewDomainMatcher() error = %v", err)
	}
	tests := []struct {
		name   string
		domain string
		want   bool
	}{
		{"suffix match", "sub.example.com", true},
		{"suffix exact", "example.com", true},
		{"full exact", "exact.org", true},
		{"full rejects subdomain", "sub.exact.org", false},
		{"keyword hit", "ad-tracker.io", true},
		{"keyword miss", "example.net", false},
		{"regexp hit", "ad123.cdn.com", true},
		{"regexp miss", "notad.cdn.com", false},
		{"blacklist blocks suffix", "blocked.example.com", false},
		{"blacklist blocks sub-sub", "api.blocked.example.com", false},
		{"unmatched domain", "random.net", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := matcher.MatchDomain(tt.domain); got != tt.want {
				t.Fatalf("MatchDomain(%q) = %v, want %v", tt.domain, got, tt.want)
			}
		})
	}
}

func TestDomainSetEmptyAndEdgeCases(t *testing.T) {
	var nilSet DomainSet
	emptySet := NewDomainSet(nil)
	populated := NewDomainSet([]string{"qq.com", "google.com"})

	inputs := []struct {
		name          string
		domain        string
		wantPopulated bool
	}{
		{name: "EmptyString", domain: "", wantPopulated: false},
		{name: "WhitespaceOnly", domain: "   \t  ", wantPopulated: false},
		{name: "RootDot", domain: ".", wantPopulated: false},
		{name: "MultipleDots", domain: "...", wantPopulated: false},
		{name: "WhitespaceAndRootDot", domain: "  .  ", wantPopulated: false},
		{name: "MixedCaseWithTrailingDot", domain: "  WWW.QQ.COM.  ", wantPopulated: true},
		{name: "ExactWithMultipleTrailingDots", domain: "Google.COM..", wantPopulated: true},
		{name: "UnmatchedMixedCase", domain: "API.GitHub.COM.", wantPopulated: false},
	}

	for _, tt := range inputs {
		t.Run(tt.name, func(t *testing.T) {
			norm := NormalizeDomain(tt.domain)
			if nilSet.MatchDomain(tt.domain) || nilSet.MatchNormalizedDomain(norm) {
				t.Fatalf("nil DomainSet matched %q", tt.domain)
			}
			if emptySet.MatchDomain(tt.domain) || emptySet.MatchNormalizedDomain(norm) {
				t.Fatalf("empty DomainSet matched %q", tt.domain)
			}
			gotDirect := populated.MatchDomain(tt.domain)
			gotNorm := populated.MatchNormalizedDomain(norm)
			if gotDirect != tt.wantPopulated {
				t.Fatalf("MatchDomain(%q) = %v, want %v", tt.domain, gotDirect, tt.wantPopulated)
			}
			if gotNorm != gotDirect {
				t.Fatalf("MatchNormalizedDomain(%q) = %v, want %v (MatchDomain)", norm, gotNorm, gotDirect)
			}
		})
	}
}

func TestMatchNormalizedDomainEquivalence(t *testing.T) {
	whitelistOnly, err := NewDomainMatcher([]string{"example.com", "full:exact.org"})
	if err != nil {
		t.Fatalf("NewDomainMatcher(whitelistOnly) error = %v", err)
	}
	blacklistOnly, err := NewDomainMatcher([]string{"!blocked.example.com"})
	if err != nil {
		t.Fatalf("NewDomainMatcher(blacklistOnly) error = %v", err)
	}
	mixed, err := NewDomainMatcher([]string{
		"example.com",
		"full:exact.org",
		"keyword:tracker",
		`regexp:^ad\d+\.`,
		"!blocked.example.com",
	})
	if err != nil {
		t.Fatalf("NewDomainMatcher(mixed) error = %v", err)
	}

	matchers := []struct {
		name    string
		matcher DomainMatcher
	}{
		{name: "AcceptAll", matcher: AcceptAll},
		{name: "EmptyDomainSet", matcher: DomainSet{}},
		{name: "DomainSet", matcher: NewDomainSet([]string{"example.com", "cn"})},
		{name: "EmptyComplexDomainSet", matcher: &ComplexDomainSet{}},
		{name: "WhitelistOnly", matcher: whitelistOnly},
		{name: "BlacklistOnly", matcher: blacklistOnly},
		{name: "MixedComplex", matcher: mixed},
	}

	domains := []string{
		"",
		"   ",
		".",
		"...",
		"  .  ",
		"example.com",
		"EXAMPLE.COM.",
		"  Sub.Example.COM.. ",
		"blocked.example.com",
		"API.Blocked.Example.COM.",
		"exact.org.",
		"sub.exact.org",
		"MY-TRACKER.IO.",
		"AD42.CDN.COM.",
		"a.cn.",
		"random.net",
	}

	for _, m := range matchers {
		t.Run(m.name, func(t *testing.T) {
			nm, ok := m.matcher.(NormalizedDomainMatcher)
			if !ok {
				t.Fatalf("%T does not implement NormalizedDomainMatcher", m.matcher)
			}
			for _, raw := range domains {
				want := m.matcher.MatchDomain(raw)
				got := nm.MatchNormalizedDomain(NormalizeDomain(raw))
				if got != want {
					t.Fatalf("matcher %s domain %q: MatchNormalizedDomain(%q) = %v, want %v", m.name, raw, NormalizeDomain(raw), got, want)
				}
			}
		})
	}
}

func buildBenchRouterMatchers(b *testing.B) []DomainMatcher {
	b.Helper()
	ruleSets := [][]string{
		// 1. tunnel (empty blacklist)
		{"tunnel.example.com", "cftunnel.example.com"},
		// 2. ech filter (empty blacklist)
		{"example.com"},
		// 3. corp preloader (with blacklist)
		{"!login.corp.example", "mysql.db.example", "corp.example"},
		// 4. mock (with blacklist)
		{"!app.example.com", "!www.example.com", "example.com"},
		// 5. dnsmasq (empty blacklist)
		{"lan", "local", "arpa"},
		// 6. cn-dns (with blacklist + representative suffix list)
		{"!cdn.example.com", "aaplimg.com", "cn", "qq.com", "baidu.com", "taobao.com", "jd.com", "alicdn.com"},
		// 7. final-dns (accept all)
		nil,
	}
	matchers := make([]DomainMatcher, 0, len(ruleSets))
	for _, rules := range ruleSets {
		m, err := NewDomainMatcher(rules)
		if err != nil {
			b.Fatalf("NewDomainMatcher(%v) error = %v", rules, err)
		}
		matchers = append(matchers, m)
	}
	return matchers
}

func BenchmarkSingleMatcherMatchDomain(b *testing.B) {
	matcher, err := NewDomainMatcher([]string{
		"!cdn.example.com",
		"aaplimg.com",
		"cn",
		"qq.com",
		"baidu.com",
		"taobao.com",
		"example.com",
	})
	if err != nil {
		b.Fatalf("NewDomainMatcher() error = %v", err)
	}
	cases := []struct {
		name   string
		domain string
	}{
		{name: "HitShort", domain: "www.qq.com."},
		{name: "MissShort14B", domain: "api.github.com"},
		{name: "MissLong42B", domain: "sub.service.prod.us-east-1.example-app.org"},
		{name: "MissMixedCase", domain: "API.GitHub.COM."},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				_ = matcher.MatchDomain(tc.domain)
			}
		})
	}
}

func BenchmarkRouterChainFallthroughMatchDomain(b *testing.B) {
	matchers := buildBenchRouterMatchers(b)
	cases := []struct {
		name   string
		domain string
	}{
		{name: "Short14B", domain: "api.github.com"},
		{name: "Long42B", domain: "sub.service.prod.us-east-1.example-app.org"},
		{name: "MixedCase", domain: "API.GitHub.COM."},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				for _, m := range matchers {
					if m.MatchDomain(tc.domain) {
						break
					}
				}
			}
		})
	}
}

func BenchmarkRouterChainFallthroughNormalized(b *testing.B) {
	matchers := buildBenchRouterMatchers(b)
	cases := []struct {
		name   string
		domain string
	}{
		{name: "Short14B", domain: "api.github.com"},
		{name: "Long42B", domain: "sub.service.prod.us-east-1.example-app.org"},
		{name: "MixedCase", domain: "API.GitHub.COM."},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				norm := NormalizeDomain(tc.domain)
				for _, m := range matchers {
					if nm, ok := m.(NormalizedDomainMatcher); ok {
						if nm.MatchNormalizedDomain(norm) {
							break
						}
					} else if m.MatchDomain(tc.domain) {
						break
					}
				}
			}
		})
	}
}
