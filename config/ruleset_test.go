package config

import (
	"bytes"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestParseRulesetContentFormatsAndCounts(t *testing.T) {
	tests := []struct {
		name        string
		content     string
		wantRules   []string
		wantSkipped int
		wantErr     bool
	}{
		{
			name: "yaml classical with non-domain rules skipped",
			content: `payload:
  - DOMAIN-SUFFIX,example.com
  - DOMAIN-SUFFIX,sub.example.com,no-resolve
  - DOMAIN,exact.example.com
  - DOMAIN-KEYWORD,track
  - DOMAIN-REGEX,^cdn-\d{1,3}\.example\.com$
  - SRC-IP-CIDR,10.0.0.0/8,no-resolve
  - IP-CIDR,1.1.1.1/32,no-resolve
  - IP-CIDR6,2001:db8::/32
  - GEOIP,CN
  - GEOSITE,cn
  - DST-PORT,443
  - PROCESS-NAME,curl
  - MATCH,DIRECT
  - MATCH
  - UNKNOWN-TYPE,foo
`,
			wantRules: []string{
				"example.com",
				"sub.example.com",
				"full:exact.example.com",
				"keyword:track",
				`regexp:^cdn-\d{1,3}\.example\.com$`,
			},
			wantSkipped: 10,
		},
		{
			name: "yaml domain format",
			content: `payload:
  - "+.plus.example.com"
  - ".dot.example.com"
  - "*.star.example.com"
  - "bare.example.com"
`,
			wantRules: []string{
				"plus.example.com",
				"dot.example.com",
				"star.example.com",
				"full:bare.example.com",
			},
			wantSkipped: 0,
		},
		{
			name: "plain text classical and domain with wildcard",
			content: `
# comment line
  # indented comment

DOMAIN-SUFFIX,classical.example.com
DOMAIN,exact.example.com
+.plus.example.com
.dot.example.com
*.star.example.com
bare.example.com
IP-CIDR,192.0.2.0/24,no-resolve
`,
			wantRules: []string{
				"classical.example.com",
				"full:exact.example.com",
				"plus.example.com",
				"dot.example.com",
				"star.example.com",
				"full:bare.example.com",
			},
			wantSkipped: 1,
		},
		{
			name: "invalid regexp skipped individually",
			content: `payload:
  - DOMAIN-REGEX,[unclosed
  - DOMAIN-SUFFIX,keep.example.com
  - DOMAIN-KEYWORD,also-keep
`,
			wantRules: []string{
				"keep.example.com",
				"keyword:also-keep",
			},
			wantSkipped: 1,
		},
		{
			name: "yaml payload empty list",
			content: `payload: []
`,
			wantRules:   []string{},
			wantSkipped: 0,
		},
		{
			name: "all non-domain rules",
			content: `payload:
  - IP-CIDR,1.2.3.4/32
  - GEOIP,CN
  - MATCH
`,
			wantRules:   []string{},
			wantSkipped: 3,
		},
		{
			name:    "broken yaml payload returns error",
			content: "payload:\n  - [unclosed\n",
			wantErr: true,
		},
		{
			name:    "non-list yaml payload returns error",
			content: "payload: not-a-list\n",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotRules, gotSkipped, err := parseRulesetContent([]byte(tt.content), "test.yaml")
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseRulesetContent() err = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if gotSkipped != tt.wantSkipped {
				t.Errorf("skipped = %d, want %d", gotSkipped, tt.wantSkipped)
			}
			if len(gotRules) == 0 && len(tt.wantRules) == 0 {
				return
			}
			if !reflect.DeepEqual(gotRules, tt.wantRules) {
				t.Errorf("rules = %#v, want %#v", gotRules, tt.wantRules)
			}
		})
	}
}

func TestLoadRulesetFileSentinelsAndCache(t *testing.T) {
	dir := t.TempDir()

	t.Run("missing file without cache returns pending sentinel", func(t *testing.T) {
		missing := filepath.Join(dir, "missing.yaml")
		got := loadRulesetFile(dir, "missing.yaml", missing)
		want := []string{rulesetPendingSentinel}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %#v, want %#v", got, want)
		}
	})

	t.Run("deleted file after load keeps cached rules", func(t *testing.T) {
		path := filepath.Join(dir, "cached.yaml")
		if err := os.WriteFile(path, []byte("payload:\n  - DOMAIN-SUFFIX,cached.example.com\n"), 0600); err != nil {
			t.Fatal(err)
		}
		var logBuf bytes.Buffer
		origOut := log.Writer()
		log.SetOutput(&logBuf)
		defer log.SetOutput(origOut)

		got1 := loadRulesetFile(dir, "cached.yaml", path)
		want := []string{"cached.example.com"}
		if !reflect.DeepEqual(got1, want) {
			t.Fatalf("initial load = %#v, want %#v", got1, want)
		}
		if !strings.Contains(logBuf.String(), path) || !strings.Contains(logBuf.String(), "loaded 1") || !strings.Contains(logBuf.String(), "skipped 0") {
			t.Fatalf("expected load summary log with path/loaded/skipped, got %q", logBuf.String())
		}

		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
		got2 := loadRulesetFile(dir, "cached.yaml", path)
		if !reflect.DeepEqual(got2, want) {
			t.Fatalf("after delete = %#v, want cached %#v", got2, want)
		}
	})

	t.Run("empty file returns empty sentinel", func(t *testing.T) {
		empty := filepath.Join(dir, "empty.txt")
		if err := os.WriteFile(empty, []byte("# only comments\n\n"), 0600); err != nil {
			t.Fatal(err)
		}
		got := loadRulesetFile(dir, "empty.txt", empty)
		want := []string{rulesetEmptySentinel}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %#v, want %#v", got, want)
		}
	})

	t.Run("all non-domain rules returns empty sentinel", func(t *testing.T) {
		nonDomain := filepath.Join(dir, "nondomain.yaml")
		if err := os.WriteFile(nonDomain, []byte("payload:\n  - IP-CIDR,192.0.2.0/24\n"), 0600); err != nil {
			t.Fatal(err)
		}
		got := loadRulesetFile(dir, "nondomain.yaml", nonDomain)
		want := []string{rulesetEmptySentinel}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %#v, want %#v", got, want)
		}
	})
}

func TestParseConfigRulesetPathsIsolated(t *testing.T) {
	dir := t.TempDir()
	r1 := filepath.Join(dir, "a.yaml")
	r2 := filepath.Join(dir, "b.yaml")
	if err := os.WriteFile(r1, []byte("payload:\n  - DOMAIN-SUFFIX,a.example.com\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(r2, []byte("payload:\n  - DOMAIN-SUFFIX,b.example.com\n"), 0600); err != nil {
		t.Fatal(err)
	}

	origBase := BasePath
	BasePath = dir
	defer func() { BasePath = origBase }()

	cfg1, err := ParseConfig(strings.NewReader(`
addr: ":1053"
resolvers:
  - name: no-ipv6
    type: filter
    queryType: [AAAA, HTTPS]
    rule:
      - ruleset:a.yaml
      - ruleset:./a.yaml
`))
	if err != nil {
		t.Fatalf("ParseConfig(cfg1) error = %v", err)
	}
	if fc, ok := cfg1.Resolvers[0].(*FilterConfig); !ok || fc.Name != "no-ipv6" {
		t.Fatalf("FilterConfig = %#v, want Name=no-ipv6", cfg1.Resolvers[0])
	}
	if !reflect.DeepEqual(cfg1.RulesetPaths, []string{r1}) {
		t.Fatalf("cfg1.RulesetPaths = %#v, want [%s]", cfg1.RulesetPaths, r1)
	}

	// Parsing a second config (simulating /api/config/validate) must not alter
	// cfg1.RulesetPaths or leak into any global set.
	cfg2, err := ParseConfig(strings.NewReader(`
addr: ":1053"
resolvers:
  - type: filter
    rule:
      - ruleset:b.yaml
`))
	if err != nil {
		t.Fatalf("ParseConfig(cfg2) error = %v", err)
	}
	if !reflect.DeepEqual(cfg2.RulesetPaths, []string{r2}) {
		t.Fatalf("cfg2.RulesetPaths = %#v, want [%s]", cfg2.RulesetPaths, r2)
	}
	if !reflect.DeepEqual(cfg1.RulesetPaths, []string{r1}) {
		t.Fatalf("cfg1.RulesetPaths mutated to %#v, want [%s]", cfg1.RulesetPaths, r1)
	}
}

func TestParseConfigRulesetRejectsHTTPAndEmpty(t *testing.T) {
	tests := []struct {
		name string
		rule string
	}{
		{"http url", "ruleset:http://example.com/rules.yaml"},
		{"https url", "ruleset:https://example.com/rules.yaml"},
		{"empty path", "ruleset:   "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseConfig(strings.NewReader("addr: \":1053\"\nresolvers:\n  - type: filter\n    rule:\n      - " + tt.rule + "\n"))
			if err == nil {
				t.Fatalf("expected error for %q, got nil", tt.rule)
			}
		})
	}
}

func TestParseConfigRulesetConfinement(t *testing.T) {
	parent := t.TempDir()
	confDir := filepath.Join(parent, "conf")
	outsideDir := filepath.Join(parent, "outside")
	if err := os.MkdirAll(filepath.Join(confDir, "subdir"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(outsideDir, 0o755); err != nil {
		t.Fatal(err)
	}

	outsideFile := filepath.Join(outsideDir, "secret.yaml")
	if err := os.WriteFile(outsideFile, []byte("payload:\n  - DOMAIN-SUFFIX,leaked.example\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outsideFile, filepath.Join(confDir, "escape.yaml")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(outsideDir, "nonexistent.yaml"), filepath.Join(confDir, "dangling-escape.yaml")); err != nil {
		t.Fatal(err)
	}

	origBase := BasePath
	BasePath = confDir
	t.Cleanup(func() { BasePath = origBase })

	tests := []struct {
		name string
		rule string
	}{
		{"absolute path", "ruleset:" + outsideFile},
		{"parent traversal", "ruleset:../outside/secret.yaml"},
		{"symlink escaping root", "ruleset:escape.yaml"},
		{"dangling symlink escaping root", "ruleset:dangling-escape.yaml"},
		{"directory non-regular", "ruleset:subdir"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := ParseConfig(strings.NewReader("addr: \":1053\"\nresolvers:\n  - type: filter\n    rule:\n      - " + tt.rule + "\n"))
			if err == nil {
				t.Fatalf("expected confinement error for %q, got nil (RulesetPaths=%v)", tt.rule, cfg.RulesetPaths)
			}
			if strings.Contains(err.Error(), "no such file") {
				t.Fatalf("error %q leaked raw OS ENOENT", err.Error())
			}
		})
	}
}
