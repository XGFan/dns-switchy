package main

import (
	"bytes"
	"dns-switchy/config"
	"dns-switchy/util"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sampleConfig = `addr: "0.0.0.0:1153"
ttl: 5m
http: :7070
nftset_table: inet fw4
resolvers:
    - name: cn
      type: forward
      ttl: 600s
      rule:
        - v2fly:cn
        - "!ads.qq.com"
      url: 114.114.114.114
    - type: mock
      queryType:
        - A
      rule:
        - mock.example
      answer: 1.2.3.4
`

// newConfigEditorServer writes sampleConfig to a temp file and returns a server
// wired with a ConfigController plus an httptest.Server fronting its mux.
func newConfigEditorServer(t *testing.T) (*DnsSwitchyServer, *ConfigController, string) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte(sampleConfig), 0600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	server := &DnsSwitchyServer{dnsCache: &util.NoCache{}}
	server.gen.Store(&resolverGen{})
	ctl := NewConfigController(path, server, nil)
	server.configCtl = ctl
	return server, ctl, path
}

func doJSON(t *testing.T, ts *httptest.Server, method, path, body string, headers map[string]string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(method, ts.URL+path, strings.NewReader(body))
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	if headers == nil {
		headers = map[string]string{"Content-Type": "application/json"}
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := ts.Client().Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	return resp
}

func decodeBody(t *testing.T, resp *http.Response) map[string]interface{} {
	t.Helper()
	defer resp.Body.Close()
	var m map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&m); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	return m
}

func TestConfigGetReturnsStringTTLAndVersion(t *testing.T) {
	server, _, _ := newConfigEditorServer(t)
	ts := httptest.NewServer(server.httpMux())
	defer ts.Close()

	resp := doJSON(t, ts, http.MethodGet, "/api/config", "", map[string]string{})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET status = %d, want 200", resp.StatusCode)
	}
	body := decodeBody(t, resp)
	version, _ := body["version"].(string)
	if version == "" {
		t.Fatal("GET response missing version")
	}
	cfg, ok := body["config"].(map[string]interface{})
	if !ok {
		t.Fatalf("config is %T, want object", body["config"])
	}
	if cfg["ttl"] != "5m" {
		t.Fatalf("top-level ttl = %v, want string \"5m\"", cfg["ttl"])
	}
	resolvers, ok := cfg["resolvers"].([]interface{})
	if !ok || len(resolvers) != 2 {
		t.Fatalf("resolvers = %v, want 2 entries", cfg["resolvers"])
	}
	cn := resolvers[0].(map[string]interface{})
	if cn["ttl"] != "600s" {
		t.Fatalf("resolver ttl = %v, want string \"600s\"", cn["ttl"])
	}
	rules, _ := cn["rule"].([]interface{})
	if len(rules) != 2 || rules[0] != "v2fly:cn" || rules[1] != "!ads.qq.com" {
		t.Fatalf("rules = %v, want [v2fly:cn !ads.qq.com] unexpanded", rules)
	}
}

// TestConfigGetPreservesBoolAndBlacklistRules guards the two fidelity edge
// cases that bit during development: a yaml bool (break-on-fail: true) must come
// back as a JSON bool (so it round-trips into the typed bool field), and an
// unquoted `!`-tagged blacklist rule must survive as its original text.
func TestConfigGetPreservesBoolAndBlacklistRules(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	cfg := `addr: ":53"
ttl: 5m
resolvers:
    - type: preloader
      name: ric
      ttl: 1m
      url: 1.1.1.1
      break-on-fail: true
      rule:
        - !blocked.example
        - "!quoted.example"
        - keep.example
`
	if err := os.WriteFile(path, []byte(cfg), 0600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	server := &DnsSwitchyServer{dnsCache: &util.NoCache{}}
	server.gen.Store(&resolverGen{})
	server.configCtl = NewConfigController(path, server, nil)
	ts := httptest.NewServer(server.httpMux())
	defer ts.Close()

	resp := doJSON(t, ts, http.MethodGet, "/api/config", "", map[string]string{})
	body := decodeBody(t, resp)
	cfgObj := body["config"].(map[string]interface{})
	ric := cfgObj["resolvers"].([]interface{})[0].(map[string]interface{})
	if ric["break-on-fail"] != true {
		t.Fatalf("break-on-fail = %#v, want JSON bool true", ric["break-on-fail"])
	}
	rules := ric["rule"].([]interface{})
	want := []interface{}{"!blocked.example", "!quoted.example", "keep.example"}
	if len(rules) != len(want) {
		t.Fatalf("rules = %v, want %v", rules, want)
	}
	for i := range want {
		if rules[i] != want[i] {
			t.Fatalf("rule[%d] = %q, want %q", i, rules[i], want[i])
		}
	}

	// Round-trip: POST the same resolvers back; the typed parse must recover the
	// bool and all three blacklist rules.
	version := body["version"].(string)
	rj, _ := json.Marshal(map[string]interface{}{"version": version, "resolvers": cfgObj["resolvers"]})
	postResp := doJSON(t, ts, http.MethodPost, "/api/config", string(rj), nil)
	if postResp.StatusCode != http.StatusOK {
		t.Fatalf("round-trip POST status = %d, want 200; body=%s", postResp.StatusCode, readAll(t, postResp))
	}
	updated, _ := os.ReadFile(path)
	if !bytes.Contains(updated, []byte("break-on-fail: true")) {
		t.Fatalf("break-on-fail not preserved as bool:\n%s", updated)
	}
	for _, rule := range []string{"!blocked.example", "!quoted.example", "keep.example"} {
		if !bytes.Contains(updated, []byte(rule)) {
			t.Fatalf("rule %q lost on round-trip:\n%s", rule, updated)
		}
	}
}

func getVersion(t *testing.T, ts *httptest.Server) string {
	t.Helper()
	resp := doJSON(t, ts, http.MethodGet, "/api/config", "", map[string]string{})
	body := decodeBody(t, resp)
	return body["version"].(string)
}

func TestConfigValidateParseError(t *testing.T) {
	server, _, _ := newConfigEditorServer(t)
	ts := httptest.NewServer(server.httpMux())
	defer ts.Close()

	// type missing -> ParseConfig fails at parse stage.
	body := `{"resolvers":[{"name":"bad","url":"1.1.1.1"}]}`
	resp := doJSON(t, ts, http.MethodPost, "/api/config/validate", body, nil)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("validate parse status = %d, want 400", resp.StatusCode)
	}
	m := decodeBody(t, resp)
	if m["stage"] != "parse" || m["valid"] != false {
		t.Fatalf("validate parse body = %v, want stage=parse valid=false", m)
	}
}

func TestConfigValidateConstructError(t *testing.T) {
	server, _, _ := newConfigEditorServer(t)
	ts := httptest.NewServer(server.httpMux())
	defer ts.Close()

	// A forward with no upstream URL passes ParseConfig but is rejected by the
	// construct/strict stage ("forward ... has no upstream").
	body := `{"resolvers":[{"type":"forward","name":"x","rule":["example.com"]}]}`
	resp := doJSON(t, ts, http.MethodPost, "/api/config/validate", body, nil)
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("validate construct status = %d, want 409", resp.StatusCode)
	}
	m := decodeBody(t, resp)
	if m["stage"] != "construct" {
		t.Fatalf("validate construct stage = %v, want construct", m["stage"])
	}
}

func TestConfigValidateStrictFileLocation(t *testing.T) {
	server, _, _ := newConfigEditorServer(t)
	ts := httptest.NewServer(server.httpMux())
	defer ts.Close()

	body := `{"resolvers":[{"type":"file","fileType":"host","location":"/nonexistent/path/hosts"}]}`
	resp := doJSON(t, ts, http.MethodPost, "/api/config/validate", body, nil)
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("validate strict status = %d, want 409", resp.StatusCode)
	}
	m := decodeBody(t, resp)
	if m["stage"] != "construct" {
		t.Fatalf("validate strict stage = %v, want construct", m["stage"])
	}
}

func TestConfigValidateOK(t *testing.T) {
	server, _, _ := newConfigEditorServer(t)
	ts := httptest.NewServer(server.httpMux())
	defer ts.Close()

	body := `{"resolvers":[{"type":"forward","name":"ok","url":"8.8.8.8","rule":["example.com"]}]}`
	resp := doJSON(t, ts, http.MethodPost, "/api/config/validate", body, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("validate ok status = %d, want 200", resp.StatusCode)
	}
	m := decodeBody(t, resp)
	if m["valid"] != true {
		t.Fatalf("validate ok body = %v, want valid=true", m)
	}
}

func TestConfigPostWritesBackupSwapsAndUpdatesVersion(t *testing.T) {
	server, ctl, path := newConfigEditorServer(t)
	ts := httptest.NewServer(server.httpMux())
	defer ts.Close()

	version := getVersion(t, ts)
	body := `{"version":"` + version + `","resolvers":[{"type":"forward","name":"cn","ttl":"600s","url":"223.5.5.5","rule":["cn"]}]}`
	resp := doJSON(t, ts, http.MethodPost, "/api/config", body, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("POST status = %d, want 200; body=%s", resp.StatusCode, readAll(t, resp))
	}
	m := decodeBody(t, resp)
	newVersion, _ := m["version"].(string)
	if m["ok"] != true || newVersion == "" || newVersion == version {
		t.Fatalf("POST body = %v, want ok=true and a new version", m)
	}
	if ctl.AppliedHash() != newVersion {
		t.Fatalf("appliedHash = %s, want %s (self-write suppression)", ctl.AppliedHash(), newVersion)
	}

	// File updated with the new upstream, top-level preserved.
	updated, _ := os.ReadFile(path)
	if !bytes.Contains(updated, []byte("223.5.5.5")) {
		t.Fatalf("config file not updated with new url:\n%s", updated)
	}
	if !bytes.Contains(updated, []byte("ttl: 5m")) {
		t.Fatalf("top-level ttl not preserved:\n%s", updated)
	}

	// Backup generated.
	backups, _ := filepath.Glob(path + ".*.bak")
	if len(backups) != 1 {
		t.Fatalf("backup count = %d, want 1", len(backups))
	}

	// Resolver chain was hot-swapped to the new generation (1 forward).
	gen := server.gen.Load()
	if gen == nil || len(gen.resolvers) != 1 {
		t.Fatalf("active generation has %d resolvers, want 1 after swap", genLen(gen))
	}
}

func TestConfigPostTopLevelIsReadOnly(t *testing.T) {
	server, _, path := newConfigEditorServer(t)
	ts := httptest.NewServer(server.httpMux())
	defer ts.Close()

	version := getVersion(t, ts)
	// Body sneaks in addr/http/ttl/nftset_table — they must be ignored.
	body := `{"version":"` + version + `","addr":"6.6.6.6:99","http":":9999","ttl":"99h","nftset_table":"evil","resolvers":[{"type":"forward","name":"cn","url":"8.8.8.8","rule":["cn"]}]}`
	resp := doJSON(t, ts, http.MethodPost, "/api/config", body, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("POST status = %d, want 200; body=%s", resp.StatusCode, readAll(t, resp))
	}
	updated, _ := os.ReadFile(path)
	for _, sneaky := range []string{"6.6.6.6:99", ":9999", "99h", "evil"} {
		if bytes.Contains(updated, []byte(sneaky)) {
			t.Fatalf("top-level field %q leaked into config:\n%s", sneaky, updated)
		}
	}
	if !bytes.Contains(updated, []byte("ttl: 5m")) || !bytes.Contains(updated, []byte("inet fw4")) {
		t.Fatalf("original top-level not preserved:\n%s", updated)
	}
}

func TestConfigPostVersionConflict(t *testing.T) {
	server, _, _ := newConfigEditorServer(t)
	ts := httptest.NewServer(server.httpMux())
	defer ts.Close()

	body := `{"version":"deadbeefdeadbeef","resolvers":[{"type":"forward","name":"cn","url":"8.8.8.8","rule":["cn"]}]}`
	resp := doJSON(t, ts, http.MethodPost, "/api/config", body, nil)
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("POST stale version status = %d, want 409", resp.StatusCode)
	}
	m := decodeBody(t, resp)
	if m["stage"] != "version" {
		t.Fatalf("conflict stage = %v, want version", m["stage"])
	}
}

func TestConfigWriteHardening(t *testing.T) {
	server, _, _ := newConfigEditorServer(t)
	ts := httptest.NewServer(server.httpMux())
	defer ts.Close()

	t.Run("MethodNotAllowed", func(t *testing.T) {
		resp := doJSON(t, ts, http.MethodPut, "/api/config", `{}`, nil)
		if resp.StatusCode != http.StatusMethodNotAllowed {
			t.Fatalf("PUT status = %d, want 405", resp.StatusCode)
		}
	})
	t.Run("WrongContentType", func(t *testing.T) {
		resp := doJSON(t, ts, http.MethodPost, "/api/config", `{}`, map[string]string{"Content-Type": "text/plain"})
		if resp.StatusCode != http.StatusUnsupportedMediaType {
			t.Fatalf("text/plain status = %d, want 415", resp.StatusCode)
		}
	})
	t.Run("CrossOriginRejected", func(t *testing.T) {
		resp := doJSON(t, ts, http.MethodPost, "/api/config", `{}`, map[string]string{
			"Content-Type": "application/json",
			"Origin":       "http://evil.example.com",
		})
		if resp.StatusCode != http.StatusForbidden {
			t.Fatalf("cross-origin status = %d, want 403", resp.StatusCode)
		}
	})
	t.Run("OversizedBody", func(t *testing.T) {
		big := `{"resolvers":[{"type":"forward","name":"x","rule":["` + strings.Repeat("a", maxConfigBodyBytes+1024) + `"]}]}`
		resp := doJSON(t, ts, http.MethodPost, "/api/config", big, nil)
		if resp.StatusCode != http.StatusRequestEntityTooLarge {
			t.Fatalf("oversized status = %d, want 413", resp.StatusCode)
		}
	})
}

// TestConfigPostThroughRunningServerDoesNotDeadlockOrRebind starts a real HTTP
// server (httptest) backed by the same mux and config controller, then calls
// POST /api/config through it. The handler must return normally and the UDP/HTTP
// listeners must NOT be rebound (SwapResolvers must not Shutdown anything).
func TestConfigPostThroughRunningServerDoesNotDeadlock(t *testing.T) {
	server, _, _ := newConfigEditorServer(t)
	ts := httptest.NewServer(server.httpMux())
	defer ts.Close()

	version := getVersion(t, ts)
	body := `{"version":"` + version + `","resolvers":[{"type":"forward","name":"cn","url":"1.0.0.1","rule":["cn"]}]}`
	resp := doJSON(t, ts, http.MethodPost, "/api/config", body, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("POST via running server status = %d, want 200; body=%s", resp.StatusCode, readAll(t, resp))
	}
	// httpServer/udpServer were never set on this test server; SwapResolvers must
	// not have touched them (they remain nil), proving it does not Shutdown.
	if server.httpServer != nil || server.udpServer != nil {
		t.Fatal("SwapResolvers must not create/replace the HTTP/UDP servers")
	}
}

func readAll(t *testing.T, resp *http.Response) string {
	t.Helper()
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return string(b)
}

func genLen(g *resolverGen) int {
	if g == nil {
		return 0
	}
	return len(g.resolvers)
}

func TestHostAllowed(t *testing.T) {
	allowed := []string{"dns.home.arpa", "Router-Custom."}
	cases := []struct {
		name string
		host string
		want bool
	}{
		{"ipv4 bare", "192.168.1.1", true},
		{"ipv4 with port", "127.0.0.1:7070", true},
		{"ipv6 bare", "[::1]", true},
		{"ipv6 with port", "[::1]:7070", true},
		{"ipv6 ula with port", "[fd00::1]:1444", true},
		{"ipv6 unbracketed rejected", "::1", false},
		{"ipv4 in brackets rejected", "[127.0.0.1]:7070", false},
		{"localhost bare", "localhost", true},
		{"localhost upper trailing dot", "LOCALHOST.:7070", true},
		{"sub localhost", "dns.localhost:7070", true},
		{"dot local", "router.local:7070", true},
		{"dot local upper trailing dot", "ROUTER.LOCAL.", true},
		{"dot lan", "openwrt.lan:7070", true},
		{"bare dot local rejected", ".local", false},
		{"bare dot lan rejected", ".lan", false},
		{"double trailing dot rejected", "localhost..", false},
		{"double dot rejected", "a..local", false},
		{"configured allowed_hosts", "dns.home.arpa:7070", true},
		{"configured allowed_hosts case and dot", "DNS.HOME.ARPA.", true},
		{"configured single label", "router-custom:7070", true},
		{"unconfigured single label rejected", "router:7070", false},
		{"external domain rejected", "inert-rebind.invalid:7070", false},
		{"external domain bare rejected", "evil.example", false},
		{"localhost prefix spoof rejected", "localhost.evil.com:7070", false},
		{"local suffix spoof rejected", "router.local.evil.com:7070", false},
		{"embedded userinfo rejected", "localhost@evil.com:7070", false},
		{"embedded userinfo reverse rejected", "evil.com@localhost:7070", false},
		{"empty port rejected", "127.0.0.1:", false},
		{"bad port alpha rejected", "localhost:abc", false},
		{"bad port zero rejected", "localhost:0", false},
		{"bad port overflow rejected", "localhost:65536", false},
		{"path in host rejected", "localhost:7070/api", false},
		{"empty host rejected", "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := hostAllowed(tc.host, allowed); got != tc.want {
				t.Fatalf("hostAllowed(%q) = %v, want %v", tc.host, got, tc.want)
			}
		})
	}
}

func TestOriginHostMatches(t *testing.T) {
	cases := []struct {
		name   string
		origin string
		host   string
		want   bool
	}{
		{"ipv4 match", "http://127.0.0.1:7070", "127.0.0.1:7070", true},
		{"ipv6 canonical match", "http://[0:0:0:0:0:0:0:1]:7070", "[::1]:7070", true},
		{"case and trailing dot match", "http://LOCALHOST.:7070", "localhost:7070", true},
		{"referer with path match", "http://router.local:7070/panel?x=1", "ROUTER.LOCAL.:7070", true},
		{"port mismatch", "http://localhost:8080", "localhost:7070", false},
		{"null origin rejected", "null", "localhost:7070", false},
		{"missing scheme rejected", "localhost:7070", "localhost:7070", false},
		{"non-http scheme rejected", "javascript:alert(1)", "localhost:7070", false},
		{"userinfo rejected", "http://user@localhost:7070", "localhost:7070", false},
		{"malformed host rejected", "http://localhost:7070", "localhost:bad", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := originHostMatches(tc.origin, tc.host); got != tc.want {
				t.Fatalf("originHostMatches(%q, %q) = %v, want %v", tc.origin, tc.host, got, tc.want)
			}
		})
	}
}

func TestAPIHostValidationEnforcedWithoutAPIKey(t *testing.T) {
	server, _, _ := newConfigEditorServer(t)
	server.allowedHosts = []string{"dns.home.arpa"}
	mux := server.httpMux()

	t.Run("rebind rejected on read and write routes", func(t *testing.T) {
		reqs := []struct {
			method, path, body string
		}{
			{http.MethodGet, "/api/config", ""},
			{http.MethodGet, "/api/stats", ""},
			{http.MethodPost, "/api/config/validate", `{"resolvers":[]}`},
			{http.MethodPost, "/api/cache/clear", `{"target":"global"}`},
		}
		for _, tc := range reqs {
			r := httptest.NewRequest(tc.method, "http://127.0.0.1:7070"+tc.path, strings.NewReader(tc.body))
			r.Host = "inert-rebind.invalid:7070"
			r.Header.Set("Origin", "http://inert-rebind.invalid:7070")
			if tc.method == http.MethodPost {
				r.Header.Set("Content-Type", "application/json")
			}
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, r)
			if w.Code != http.StatusForbidden {
				t.Fatalf("%s %s with rebound Host = %d, want 403 (body=%s)", tc.method, tc.path, w.Code, w.Body.String())
			}
		}
	})

	t.Run("allowed local and configured hosts succeed", func(t *testing.T) {
		for _, host := range []string{"127.0.0.1:7070", "[::1]:7070", "localhost:7070", "router.local:7070", "DNS.HOME.ARPA.:7070"} {
			r := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:7070/api/config/validate", strings.NewReader(`{"resolvers":[]}`))
			r.Host = host
			r.Header.Set("Origin", "http://"+host)
			r.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, r)
			if w.Code != http.StatusOK {
				t.Fatalf("Host %q = %d, want 200 (body=%s)", host, w.Code, w.Body.String())
			}
		}
	})

	t.Run("external host allowed when api_key is set and provided", func(t *testing.T) {
		server.apiKey = "secret-key"
		r := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:7070/api/config/validate", strings.NewReader(`{"resolvers":[]}`))
		r.Host = "dns.public.example.com"
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set(apiKeyHeader, "secret-key")
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != http.StatusOK {
			t.Fatalf("with api_key and external Host = %d, want 200 (body=%s)", w.Code, w.Body.String())
		}
	})
}

func TestParseConfigAllowedHosts(t *testing.T) {
	conf, err := config.ParseConfig(strings.NewReader("addr: \":1053\"\nallowed_hosts:\n  - \" DNS.Home.Arpa. \"\n  - router\nresolvers: []\n"))
	if err != nil {
		t.Fatalf("ParseConfig: %v", err)
	}
	if len(conf.AllowedHosts) != 2 || conf.AllowedHosts[0] != "dns.home.arpa" || conf.AllowedHosts[1] != "router" {
		t.Fatalf("AllowedHosts = %v, want [dns.home.arpa router]", conf.AllowedHosts)
	}
	if _, err := config.ParseConfig(strings.NewReader("addr: \":1053\"\nallowed_hosts:\n  - \"bad:7070\"\nresolvers: []\n")); err == nil {
		t.Fatal("expected error for allowed_hosts entry with port")
	}
}
