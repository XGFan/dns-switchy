package resolver

import (
	"dns-switchy/config"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/miekg/dns"
)

func TestFilter(t *testing.T) {
	filter, err := NewFilter(&config.FilterConfig{
		QueryType: []string{"AAAA"},
	})
	if err != nil {
		t.Fatalf("NewFilter() error = %v", err)
	}

	tests := []struct {
		question *dns.Msg
		want     bool
	}{
		{question: &dns.Msg{
			Question: []dns.Question{{
				Name:  "google.com",
				Qtype: dns.TypeAAAA,
			}},
		}, want: true},
		{question: &dns.Msg{
			Question: []dns.Question{{
				Name:  "baidu.com",
				Qtype: dns.TypeA,
			}},
		}, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.question.Question[0].Name, func(t *testing.T) {
			accept := filter.Accept(tt.question)
			if accept != tt.want {
				t.Errorf("Accept = %v, want %v", accept, tt.want)
			}
			if accept {
				resolve, _ := filter.Resolve(tt.question)
				if len(resolve.Answer) != 0 {
					t.Errorf("Answer should be empty, got %v", resolve.Answer)
				}
			}
		})
	}
}

func TestFilterWithRulesetIntegration(t *testing.T) {
	dir := t.TempDir()
	emptyPath := filepath.Join(dir, "empty.yaml")
	if err := os.WriteFile(emptyPath, []byte("payload: []\n"), 0600); err != nil {
		t.Fatal(err)
	}
	normalPath := filepath.Join(dir, "rules.yaml")
	if err := os.WriteFile(normalPath, []byte("payload:\n  - DOMAIN-SUFFIX,blocked.example.com\n  - DOMAIN,exact.example.org\n"), 0600); err != nil {
		t.Fatal(err)
	}
	origBase := config.BasePath
	config.BasePath = dir
	t.Cleanup(func() { config.BasePath = origBase })

	makeMsg := func(name string, qtype uint16) *dns.Msg {
		m := new(dns.Msg)
		m.SetQuestion(dns.Fqdn(name), qtype)
		return m
	}

	t.Run("empty ruleset does not collapse to AcceptAll", func(t *testing.T) {
		cfg, err := config.ParseConfig(strings.NewReader(`
addr: ":1053"
resolvers:
  - name: no-ipv6-empty
    type: filter
    queryType: [AAAA, HTTPS]
    rule:
      - ruleset:empty.yaml
`))
		if err != nil {
			t.Fatalf("ParseConfig() error = %v", err)
		}
		filter, err := NewFilter(cfg.Resolvers[0].(*config.FilterConfig))
		if err != nil {
			t.Fatalf("NewFilter() error = %v", err)
		}
		if filter.String() != "no-ipv6-empty" {
			t.Errorf("filter.String() = %q, want %q", filter.String(), "no-ipv6-empty")
		}
		if filter.Accept(makeMsg("example.com", dns.TypeAAAA)) {
			t.Fatal("empty ruleset filter unexpectedly accepted real domain example.com")
		}
	})

	t.Run("normal ruleset matches listed domains only", func(t *testing.T) {
		cfg, err := config.ParseConfig(strings.NewReader(`
addr: ":1053"
resolvers:
  - name: no-ipv6
    type: filter
    queryType: [AAAA, HTTPS]
    rule:
      - ruleset:rules.yaml
`))
		if err != nil {
			t.Fatalf("ParseConfig() error = %v", err)
		}
		filter, err := NewFilter(cfg.Resolvers[0].(*config.FilterConfig))
		if err != nil {
			t.Fatalf("NewFilter() error = %v", err)
		}
		if !filter.Accept(makeMsg("sub.blocked.example.com", dns.TypeAAAA)) {
			t.Error("expected sub.blocked.example.com AAAA to match")
		}
		if !filter.Accept(makeMsg("exact.example.org", dns.TypeHTTPS)) {
			t.Error("expected exact.example.org HTTPS to match")
		}
		if filter.Accept(makeMsg("sub.exact.example.org", dns.TypeAAAA)) {
			t.Error("expected sub.exact.example.org not to match DOMAIN exact rule")
		}
		if filter.Accept(makeMsg("other.example.com", dns.TypeAAAA)) {
			t.Error("expected other.example.com not to match")
		}
	})
}
