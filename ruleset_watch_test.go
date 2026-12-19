package main

import (
	"bytes"
	"dns-switchy/config"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/miekg/dns"
)

func TestRulesetWatcherContentHashVsMtime(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "rules.yaml")
	initial := []byte("payload:\n  - DOMAIN-SUFFIX,a.example.com\n")
	if err := os.WriteFile(path, initial, 0600); err != nil {
		t.Fatal(err)
	}

	calls := 0
	paths := []string{path}
	w := newRulesetWatcher(func() []string { return paths }, func() error {
		calls++
		return nil
	})
	w.Seed()

	// Touch mtime without changing content: must NOT trigger callback.
	future := time.Now().Add(10 * time.Minute)
	if err := os.Chtimes(path, future, future); err != nil {
		t.Fatal(err)
	}
	if changed := w.Check(); changed || calls != 0 {
		t.Fatalf("mtime-only touch: changed=%v calls=%d, want false / 0", changed, calls)
	}

	// Change content: MUST trigger callback.
	updated := []byte("payload:\n  - DOMAIN-SUFFIX,b.example.com\n")
	if err := os.WriteFile(path, updated, 0600); err != nil {
		t.Fatal(err)
	}
	if changed := w.Check(); !changed || calls != 1 {
		t.Fatalf("content change: changed=%v calls=%d, want true / 1", changed, calls)
	}

	// Subsequent check with unchanged updated content: must NOT trigger again.
	if changed := w.Check(); changed || calls != 1 {
		t.Fatalf("steady state: changed=%v calls=%d, want false / 1", changed, calls)
	}
}

// A path added after Seed (by a config change) may have been rewritten between
// the config load and the first poll, so the first poll must reload once.
func TestRulesetWatcherReloadsNewlyAddedPath(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "rules.yaml")
	if err := os.WriteFile(path, []byte("payload:\n  - DOMAIN-SUFFIX,b.example.com\n"), 0600); err != nil {
		t.Fatal(err)
	}

	calls := 0
	var paths []string
	w := newRulesetWatcher(func() []string { return paths }, func() error {
		calls++
		return nil
	})
	w.Seed()

	paths = []string{path}
	if changed := w.Check(); !changed || calls != 1 {
		t.Fatalf("first poll of a new path: changed=%v calls=%d, want true / 1", changed, calls)
	}
	if changed := w.Check(); changed || calls != 1 {
		t.Fatalf("steady state: changed=%v calls=%d, want false / 1", changed, calls)
	}
}

func TestReloadRulesetsHotSwapsWithoutFullRebuild(t *testing.T) {
	dir := t.TempDir()
	rulesetPath := filepath.Join(dir, "rules.yaml")
	cfgPath := filepath.Join(dir, "config.yaml")

	if err := os.WriteFile(rulesetPath, []byte("payload:\n  - DOMAIN-SUFFIX,first.example.com\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cfgContent := `addr: "0.0.0.0:1153"
ttl: 5m
resolvers:
  - name: no-ipv6
    type: filter
    queryType: [AAAA]
    rule:
      - ruleset:rules.yaml
`
	writeConfigFile(t, cfgPath, cfgContent)

	origBase := config.BasePath
	config.BasePath = dir
	defer func() { config.BasePath = origBase }()

	conf, err := config.ParseConfig(namedBytesReader{Reader: bytes.NewReader([]byte(cfgContent)), name: cfgPath})
	if err != nil {
		t.Fatalf("ParseConfig() error = %v", err)
	}
	cache := &fakeCache{}
	srv, err := Create(conf)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	srv.dnsCache = cache
	fullReloads := 0
	ctl := NewConfigController(cfgPath, srv, func(*config.SwitchyConfig) error {
		fullReloads++
		return nil
	})
	ctl.SetRulesetPaths(conf.RulesetPaths)
	srv.configCtl = ctl

	genBefore := srv.gen.Load()

	// Update ruleset file on disk and trigger ReloadRulesets via watcher.
	if err := os.WriteFile(rulesetPath, []byte("payload:\n  - DOMAIN-SUFFIX,second.example.com\n"), 0600); err != nil {
		t.Fatal(err)
	}
	w := newRulesetWatcher(ctl.RulesetPaths, ctl.ReloadRulesets)
	// Seed with old hash to simulate the watcher having seen the initial file.
	w.hashes[rulesetPath] = "stale-hash"
	if changed := w.Check(); !changed {
		t.Fatal("expected watcher Check() to detect change and reload")
	}

	if fullReloads != 0 {
		t.Fatalf("fullReloads = %d, want 0 (must use SwapResolvers)", fullReloads)
	}
	genAfter := srv.gen.Load()
	if genAfter == genBefore {
		t.Fatal("resolver generation was not swapped")
	}
	if cache.clearCalls == 0 {
		t.Fatal("expected SwapResolvers to clear cache")
	}
	r := genAfter.resolvers[0]
	if r.Accept(makeQuery("first.example.com.", dns.TypeAAAA)) {
		t.Error("expected first.example.com to stop matching after ruleset update")
	}
	if !r.Accept(makeQuery("second.example.com.", dns.TypeAAAA)) {
		t.Error("expected second.example.com to match after ruleset update")
	}
}
