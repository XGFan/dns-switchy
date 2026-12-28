package config

import (
	"bytes"
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func Test_parse(t *testing.T) {
	file, e := os.Open("../config.yaml")
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		_ = file.Close()
	}()
	t.Run("default", func(t *testing.T) {
		basePath := BasePath
		BasePath = ""
		defer func() {
			BasePath = basePath
		}()

		t.Setenv("DNS_SWITCHY_CACHE_DIR", t.TempDir())
		stub := make([]string, 0, 150)
		for i := 0; i < 150; i++ {
			stub = append(stub, "domain:stub"+strconv.Itoa(i)+".cn")
		}
		if err := writeV2flyCache("cn", stub); err != nil {
			t.Fatalf("writeV2flyCache(cn) error = %v", err)
		}

		got, err := ParseConfig(file)
		if err != nil {
			t.Fatal(err)
		}
		target := &SwitchyConfig{
			Addr: ":1053",
			TTL:  5 * time.Minute,
			Resolvers: []ResolverConfig{
				&FilterConfig{QueryType: []string{"TXT"}},
				&FilterConfig{Rule: []string{"ad.google.com"}},
				&FilterConfig{QueryType: []string{"A"}, Rule: []string{"wechat.com"}},
				&FileConfig{
					Location:        "/tmp/dhcp.leases",
					RefreshInterval: 10 * time.Minute,
					FileType:        "lease",
					ExtraConfig: map[string]string{
						"domain": "lan",
					},
				},
				&FileConfig{
					Location:        "system",
					RefreshInterval: 10 * time.Minute,
					FileType:        "host",
					ExtraContent:    "#语法和host一致\n1.1.1.1 a.com b.com\n2.2.2.2 c.com\n::1 d.com\n",
					ExtraConfig:     nil,
				},
				&ForwardConfig{
					Name: "cn-dns",
					TTL:  600 * time.Second,
					UpstreamConfig: UpstreamConfig{
						Url: "114.114.114.114",
					},
				},
				&ForwardConfig{
					Name: "cf-dns",
					TTL:  0,
					UpstreamConfig: UpstreamConfig{
						Url: "https://cloudflare-dns.com/dns-query",
						Config: DnsConfig{
							Timeout: time.Second * 3,
							ServerIP: []net.IP{
								net.ParseIP("104.16.249.249"),
							},
						},
					},
				},
				&ForwardConfig{
					Name: "final-dns",
					TTL:  -1 * time.Second,
					UpstreamConfig: UpstreamConfig{
						Url: "114.114.114.114",
					},
				},
			}}
		if !reflect.DeepEqual(got.Addr, target.Addr) {
			t.Errorf("Addr got %+v, want %+v", got.Addr, target.Addr)
		}
		if !reflect.DeepEqual(got.TTL, target.TTL) {
			t.Errorf("TTL got %+v, want %+v", got.TTL, target.TTL)
		}
		for i := range got.Resolvers {
			if i == 5 {
				cnDNS, ok := got.Resolvers[i].(*ForwardConfig)
				if !ok {
					t.Fatalf("resolver[5] expected *ForwardConfig, got %T", got.Resolvers[i])
				}
				wantPrefix := []string{"cn", "qq.com", "baidu.com"}
				if len(cnDNS.Rule) < len(wantPrefix)+100 {
					t.Fatalf("cn-dns rules too short: got %d, want at least %d", len(cnDNS.Rule), len(wantPrefix)+100)
				}
				for j, want := range wantPrefix {
					if cnDNS.Rule[j] != want {
						t.Errorf("cn-dns rule[%d] = %q, want %q", j, cnDNS.Rule[j], want)
					}
				}
				wantCnDNS := target.Resolvers[i].(*ForwardConfig)
				if cnDNS.Name != wantCnDNS.Name || cnDNS.TTL != wantCnDNS.TTL || cnDNS.Url != wantCnDNS.Url {
					t.Errorf("cn-dns config mismatch: got name=%s ttl=%v url=%s", cnDNS.Name, cnDNS.TTL, cnDNS.Url)
				}
				continue
			}
			if !reflect.DeepEqual(got.Resolvers[i], target.Resolvers[i]) {
				t.Errorf("resolver[%d] got %+v, want %+v", i, got.Resolvers[i], target.Resolvers[i])
			}
		}
	})
}

func TestParseConfigNftSet(t *testing.T) {
	parsed, err := ParseConfig(strings.NewReader(`
addr: ":1053"
ttl: 30s
nftset_table: "inet myfw"
resolvers:
  - type: preloader
    name: corp
    ttl: 30s
    rule:
      - rccad.net
    nftset: corp4
    nftset_ttl: 1h
    upstreams:
      - url: 192.168.168.21
  - type: file
    fileType: host
    location: system
    refreshInterval: 10m
    nftset: corp4
    nftset_ttl: 1h
    extraContent: |
      1.1.1.1 a.example
  - type: forward
    name: public
    url: 114.114.114.114
`))
	if err != nil {
		t.Fatalf("ParseConfig() error = %v", err)
	}

	if parsed.NftSetTable != "inet myfw" {
		t.Errorf("NftSetTable = %q, want %q", parsed.NftSetTable, "inet myfw")
	}

	pre, ok := parsed.Resolvers[0].(*PreloaderConfig)
	if !ok {
		t.Fatalf("resolver[0] expected *PreloaderConfig, got %T", parsed.Resolvers[0])
	}
	if pre.NftSet != "corp4" || pre.NftSetTTL != time.Hour {
		t.Errorf("preloader nftset = %q ttl = %v, want corp4 / 1h", pre.NftSet, pre.NftSetTTL)
	}

	file, ok := parsed.Resolvers[1].(*FileConfig)
	if !ok {
		t.Fatalf("resolver[1] expected *FileConfig, got %T", parsed.Resolvers[1])
	}
	if file.NftSet != "corp4" || file.NftSetTTL != time.Hour {
		t.Errorf("file nftset = %q ttl = %v, want corp4 / 1h", file.NftSet, file.NftSetTTL)
	}

	pub, ok := parsed.Resolvers[2].(*ForwardConfig)
	if !ok {
		t.Fatalf("resolver[2] expected *ForwardConfig, got %T", parsed.Resolvers[2])
	}
	if pub.NftSet != "" || pub.NftSetTTL != 0 {
		t.Errorf("forward without nftset got nftset = %q ttl = %v, want empty", pub.NftSet, pub.NftSetTTL)
	}
}

func TestParseConfigNftSetTableDefaults(t *testing.T) {
	parsed, err := ParseConfig(strings.NewReader(`
addr: ":1053"
resolvers:
  - type: forward
    name: public
    url: 114.114.114.114
`))
	if err != nil {
		t.Fatalf("ParseConfig() error = %v", err)
	}
	if parsed.NftSetTable != DefaultNftSetTable {
		t.Errorf("NftSetTable = %q, want default %q", parsed.NftSetTable, DefaultNftSetTable)
	}
}

func TestParseConfigNftSetTTLWarnsWhenShorterThanCacheTTL(t *testing.T) {
	var buf bytes.Buffer
	restore := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(restore)

	// forward ttl 10m > nftset_ttl 1m → 集合条目可能在缓存命中期内过期 → 告警。
	_, err := ParseConfig(strings.NewReader(`
addr: ":1053"
resolvers:
  - type: forward
    name: corp
    ttl: 10m
    url: 114.114.114.114
    rule:
      - rccad.net
    nftset: corp4
    nftset_ttl: 1m
`))
	if err != nil {
		t.Fatalf("ParseConfig() error = %v (warning must be non-fatal)", err)
	}
	if !strings.Contains(buf.String(), "nftset_ttl") {
		t.Fatalf("expected nftset_ttl warning, got log: %q", buf.String())
	}
}

func TestParseConfigNftSetTTLNoWarnWhenLongerThanCacheTTL(t *testing.T) {
	var buf bytes.Buffer
	restore := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(restore)

	// nftset_ttl 1h ≥ forward ttl 30s → 无告警。
	_, err := ParseConfig(strings.NewReader(`
addr: ":1053"
resolvers:
  - type: forward
    name: corp
    ttl: 30s
    url: 114.114.114.114
    rule:
      - rccad.net
    nftset: corp4
    nftset_ttl: 1h
`))
	if err != nil {
		t.Fatalf("ParseConfig() error = %v", err)
	}
	if strings.Contains(buf.String(), "nftset_ttl") {
		t.Fatalf("did not expect nftset_ttl warning, got log: %q", buf.String())
	}
}

func TestParseHttpAddr(t *testing.T) {
	tests := []struct {
		name    string
		args    string
		want    interface{}
		wantErr bool
	}{
		{name: "ip without port", args: "127.0.0.1", want: "", wantErr: true},
		{name: "ip:port", args: "127.0.0.1:8888", want: "", wantErr: false},
		{name: "only port 1", args: ":8888", want: "", wantErr: false},
		{name: "only port 2", args: "8888", want: "", wantErr: false},
		{name: "file", args: "unix:/tmp/hello.socks", want: "", wantErr: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseHttpAddr(tt.args)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseHttpAddr() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
		})
	}
}

func TestParseConfigIncludeCycleFailsConstruction(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
		entry string
	}{
		{
			name: "direct cycle",
			files: map[string]string{
				"self.rules": "include:self.rules\n",
			},
			entry: "self.rules",
		},
		{
			name: "indirect cycle",
			files: map[string]string{
				"a.rules": "include:b.rules\n",
				"b.rules": "include:a.rules\n",
			},
			entry: "a.rules",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			for name, content := range tt.files {
				err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0600)
				if err != nil {
					t.Fatalf("write include file %s fail: %v", name, err)
				}
			}

			basePath := BasePath
			BasePath = dir
			defer func() {
				BasePath = basePath
			}()

			_, err := ParseConfig(strings.NewReader(`
addr: ":1053"
resolvers:
  - type: forward
    name: cycle-dns
    url: 8.8.8.8
    rule:
      - include:` + tt.entry + `
`))
			if err == nil {
				t.Fatalf("expected include cycle to fail config construction")
			}
			if !strings.Contains(err.Error(), "include cycle detected") {
				t.Fatalf("expected include cycle error, got %v", err)
			}
		})
	}
}

func TestParseConfigInvalidResolverTypeFailsConstruction(t *testing.T) {
	tests := []struct {
		name       string
		yaml       string
		wantErrMsg string
	}{
		{
			name: "missing type",
			yaml: `
addr: ":1053"
resolvers:
  - name: missing-type
`,
			wantErrMsg: "resolver[0] missing type",
		},
		{
			name: "non string type",
			yaml: `
addr: ":1053"
resolvers:
  - type: 123
`,
			wantErrMsg: "resolver[0] type must be string",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseConfig(strings.NewReader(tt.yaml))
			if err == nil {
				t.Fatalf("expected invalid resolver type to fail config construction")
			}
			if !strings.Contains(err.Error(), tt.wantErrMsg) {
				t.Fatalf("expected error containing %q, got %v", tt.wantErrMsg, err)
			}
		})
	}
}

func TestParseConfigIncludeTrimsAndResolvesRelativePath(t *testing.T) {
	dir := t.TempDir()
	rulesDir := filepath.Join(dir, "rules")
	err := os.MkdirAll(rulesDir, 0700)
	if err != nil {
		t.Fatalf("create rules dir fail: %v", err)
	}
	err = os.WriteFile(filepath.Join(rulesDir, "extra.rules"), []byte("\n  # skip me\n qq.com \n\n !ads.qq.com\n"), 0600)
	if err != nil {
		t.Fatalf("write include file fail: %v", err)
	}

	basePath := BasePath
	BasePath = dir
	defer func() {
		BasePath = basePath
	}()

	parsed, err := ParseConfig(strings.NewReader(`
addr: ":1053"
resolvers:
  - type: forward
    name: include-dns
    url: 8.8.8.8
    rule:
      - include:rules/extra.rules
      - baidu.com
`))
	if err != nil {
		t.Fatalf("ParseConfig() error = %v", err)
	}

	forward, ok := parsed.Resolvers[0].(*ForwardConfig)
	if !ok {
		t.Fatalf("expected forward config, got %T", parsed.Resolvers[0])
	}

	wantRules := []string{"qq.com", "!ads.qq.com", "baidu.com"}
	if !reflect.DeepEqual(forward.Rule, wantRules) {
		t.Fatalf("forward.Rule = %#v, want %#v", forward.Rule, wantRules)
	}
}

func TestParseV2flyRules(t *testing.T) {
	tests := []struct {
		name  string
		lines []string
		want  []string
	}{
		{
			name:  "domain entries only",
			lines: []string{"domain:example.com", "domain:foo.bar.com"},
			want:  []string{"example.com", "foo.bar.com"},
		},
		{
			name:  "strips attr tags",
			lines: []string{"domain:a.alimama.cn:@ads", "domain:track.example.com:@tracking"},
			want:  []string{"a.alimama.cn", "track.example.com"},
		},
		{
			name:  "passes through full keyword regexp with prefix",
			lines: []string{"full:exact.com", "keyword:partial", "regexp:^.+\\.test\\.com$", "domain:keep.me"},
			want:  []string{"full:exact.com", "keyword:partial", "regexp:^.+\\.test\\.com$", "keep.me"},
		},
		{
			name:  "skips comments and blank lines",
			lines: []string{"", "  ", "# comment", "domain:valid.com", "  # indented comment"},
			want:  []string{"valid.com"},
		},
		{
			name:  "bare domain without prefix",
			lines: []string{"bare.example.com", "domain:prefixed.com"},
			want:  []string{"bare.example.com", "prefixed.com"},
		},
		{
			name:  "skips include directives",
			lines: []string{"include:other-list", "domain:keep.com"},
			want:  []string{"keep.com"},
		},
		{
			name:  "empty input",
			lines: []string{},
			want:  []string{},
		},
		{
			name:  "bare domain with colon is treated as unknown prefix and skipped",
			lines: []string{"bare.example.com:@ads"},
			want:  []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseV2flyRules(tt.lines)
			if len(got) == 0 && len(tt.want) == 0 {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("parseV2flyRules() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestStripV2flyAttrs(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"example.com", "example.com"},
		{"a.alimama.cn:@ads", "a.alimama.cn"},
		{"track.com:@ads:@tracking", "track.com"},
		{"  spaced.com  ", "spaced.com"},
		{"", ""},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := stripV2flyAttrs(tt.input)
			if got != tt.want {
				t.Errorf("stripV2flyAttrs(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestReadWriteV2flyCache(t *testing.T) {
	dir := t.TempDir()
	origHome := os.Getenv("HOME")
	os.Setenv("HOME", dir)
	defer os.Setenv("HOME", origHome)

	lines := []string{"domain:example.com", "full:exact.com", "# comment"}

	if err := writeV2flyCache("test-list", lines); err != nil {
		t.Fatalf("writeV2flyCache() error = %v", err)
	}

	got, fresh, err := readV2flyCache("test-list")
	if err != nil {
		t.Fatalf("readV2flyCache() error = %v", err)
	}
	if !fresh {
		t.Fatal("readV2flyCache() fresh = false, want true (just written)")
	}
	if !reflect.DeepEqual(got, lines) {
		t.Fatalf("readV2flyCache() = %v, want %v", got, lines)
	}
}

func TestReadV2flyCacheStale(t *testing.T) {
	dir := t.TempDir()
	origHome := os.Getenv("HOME")
	os.Setenv("HOME", dir)
	defer os.Setenv("HOME", origHome)

	origTTL := v2flyCacheTTL
	v2flyCacheTTL = 1 * time.Millisecond
	defer func() { v2flyCacheTTL = origTTL }()

	lines := []string{"domain:stale.com"}
	if err := writeV2flyCache("stale-list", lines); err != nil {
		t.Fatalf("writeV2flyCache() error = %v", err)
	}
	time.Sleep(5 * time.Millisecond)

	got, fresh, err := readV2flyCache("stale-list")
	if err != nil {
		t.Fatalf("readV2flyCache() error = %v", err)
	}
	if fresh {
		t.Fatal("readV2flyCache() fresh = true, want false (TTL expired)")
	}
	if !reflect.DeepEqual(got, lines) {
		t.Fatalf("readV2flyCache() = %v, want %v", got, lines)
	}
}

func TestReadV2flyCacheMissing(t *testing.T) {
	dir := t.TempDir()
	origHome := os.Getenv("HOME")
	os.Setenv("HOME", dir)
	defer os.Setenv("HOME", origHome)

	_, _, err := readV2flyCache("nonexistent")
	if err == nil {
		t.Fatal("readV2flyCache() error = nil, want file-not-found error")
	}
}

func TestFetchV2flyListFreshCache(t *testing.T) {
	dir := t.TempDir()
	origHome := os.Getenv("HOME")
	os.Setenv("HOME", dir)
	defer os.Setenv("HOME", origHome)

	origTTL := v2flyCacheTTL
	v2flyCacheTTL = 1 * time.Hour
	defer func() { v2flyCacheTTL = origTTL }()

	cached := []string{"domain:cached.com", "full:exact.cached.com"}
	if err := writeV2flyCache("fresh-test", cached); err != nil {
		t.Fatalf("writeV2flyCache() error = %v", err)
	}

	got, err := fetchV2flyList("fresh-test")
	if err != nil {
		t.Fatalf("fetchV2flyList() error = %v", err)
	}
	if !reflect.DeepEqual(got, cached) {
		t.Fatalf("fetchV2flyList() = %v, want %v (from cache)", got, cached)
	}
}

func TestFetchV2flyListStaleWithDownloadFailure(t *testing.T) {
	dir := t.TempDir()
	origHome := os.Getenv("HOME")
	os.Setenv("HOME", dir)
	defer os.Setenv("HOME", origHome)

	origTTL := v2flyCacheTTL
	v2flyCacheTTL = 1 * time.Millisecond
	defer func() { v2flyCacheTTL = origTTL }()

	origClient := includeHTTPClient
	includeHTTPClient = &http.Client{Timeout: 1 * time.Millisecond}
	defer func() { includeHTTPClient = origClient }()

	stale := []string{"domain:stale-fallback.com"}
	if err := writeV2flyCache("stale-dl-fail", stale); err != nil {
		t.Fatalf("writeV2flyCache() error = %v", err)
	}
	time.Sleep(5 * time.Millisecond)

	got, err := fetchV2flyList("stale-dl-fail")
	if err != nil {
		t.Fatalf("fetchV2flyList() error = %v", err)
	}
	if !reflect.DeepEqual(got, stale) {
		t.Fatalf("fetchV2flyList() = %v, want %v (stale fallback)", got, stale)
	}
}

func TestV2flyCacheDirPrefersEnvOverHome(t *testing.T) {
	custom := t.TempDir()
	home := t.TempDir()
	t.Setenv("DNS_SWITCHY_CACHE_DIR", custom)
	t.Setenv("HOME", home)

	got, err := v2flyCacheDir()
	if err != nil {
		t.Fatalf("v2flyCacheDir() error = %v", err)
	}
	if got != custom {
		t.Fatalf("v2flyCacheDir() = %q, want %q (env-var override)", got, custom)
	}
}

func TestV2flyCacheDirSkipsRootHomeAndUnwritableEnv(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root: read-only directory still allows writes, can't simulate failure")
	}
	unwritable := t.TempDir()
	if err := os.Chmod(unwritable, 0o555); err != nil {
		t.Fatalf("chmod unwritable dir: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(unwritable, 0o755) })

	t.Setenv("DNS_SWITCHY_CACHE_DIR", filepath.Join(unwritable, "blocked"))
	t.Setenv("HOME", "/") // mimic procd-spawned services on OpenWrt

	got, err := v2flyCacheDir()
	if err != nil {
		t.Fatalf("v2flyCacheDir() error = %v", err)
	}
	wantPrefix := filepath.Join(os.TempDir(), "dns-switchy")
	if !strings.HasPrefix(got, wantPrefix) {
		t.Fatalf("v2flyCacheDir() = %q, want path under %q (TempDir fallback)", got, wantPrefix)
	}
}

func TestFetchV2flyListPrefersInMemoryFallback(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("DNS_SWITCHY_CACHE_DIR", "")

	// Disk cache miss + in-memory copy populated by a previous failed write.
	clearV2flyPending("mem-fallback")
	clearV2flyMem("mem-fallback")
	defer clearV2flyPending("mem-fallback")
	defer clearV2flyMem("mem-fallback")

	want := []string{"domain:from-memory.example", "full:exact.example"}
	storeV2flyMem("mem-fallback", want)

	got, err := fetchV2flyList("mem-fallback")
	if err != nil {
		t.Fatalf("fetchV2flyList() error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("fetchV2flyList() = %v, want %v (in-memory rules)", got, want)
	}
	for _, name := range snapshotPendingV2fly() {
		if name == "mem-fallback" {
			t.Fatalf("pending v2fly contains %q after in-memory hit; should have been cleared", name)
		}
	}
}

func TestFetchV2flyListNoCacheReturnsSentinel(t *testing.T) {
	dir := t.TempDir()
	origHome := os.Getenv("HOME")
	os.Setenv("HOME", dir)
	defer os.Setenv("HOME", origHome)

	clearV2flyPending("no-cache-sentinel")
	defer clearV2flyPending("no-cache-sentinel")

	got, err := fetchV2flyList("no-cache-sentinel")
	if err != nil {
		t.Fatalf("fetchV2flyList() error = %v, want nil (non-blocking)", err)
	}
	want := []string{v2flyPendingSentinel}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("fetchV2flyList() = %v, want %v", got, want)
	}
	pending := snapshotPendingV2fly()
	found := false
	for _, name := range pending {
		if name == "no-cache-sentinel" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("pending v2fly = %v, want it to contain %q", pending, "no-cache-sentinel")
	}
}

func pendingInvalidQueryTypeFailsConstruction(t *testing.T) {
	tests := []struct {
		name string
		yaml string
	}{
		{
			name: "FilterInvalidQueryType",
			yaml: `
addr: ":1053"
resolvers:
  - type: filter
    queryType:
      - NOT_A_DNS_TYPE
`,
		},
		{
			name: "MockInvalidQueryType",
			yaml: `
addr: ":1053"
resolvers:
  - type: mock
    answer: 1.1.1.1
    queryType:
      - INVALID_TYPE
`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseConfig(strings.NewReader(tt.yaml))
			if err == nil {
				t.Fatalf("expected unknown query type to fail config construction")
			}
		})
	}
}

func TestParseConfigQueryLog(t *testing.T) {
	cases := []struct {
		line    string
		want    QueryLog
		wantErr bool
	}{
		{"", QueryLogErrors, false},
		{"query_log: all", QueryLogAll, false},
		{"query_log: Errors", QueryLogErrors, false},
		{"query_log: off", QueryLogOff, false},
		{"query_log: verbose", "", true},
	}
	for _, c := range cases {
		t.Run(c.line, func(t *testing.T) {
			parsed, err := ParseConfig(strings.NewReader("addr: \":1053\"\n" + c.line + "\n"))
			if c.wantErr {
				if err == nil {
					t.Fatalf("ParseConfig(%q) error = nil, want invalid query_log", c.line)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseConfig(%q) error = %v", c.line, err)
			}
			if parsed.QueryLog != c.want {
				t.Fatalf("QueryLog = %q, want %q", parsed.QueryLog, c.want)
			}
		})
	}
}

// 写集合有去重窗口，nftset_ttl 与缓存 TTL 相等也会漏标：要求多留一个窗口。
func TestParseConfigNftSetTTLWarnsWithoutDedupMargin(t *testing.T) {
	var buf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(prev) })

	_, err := ParseConfig(strings.NewReader(`
addr: ":1053"
resolvers:
  - type: forward
    name: corp
    ttl: 10m
    url: 114.114.114.114
    nftset: corp4
    nftset_ttl: 10m
`))
	if err != nil {
		t.Fatalf("ParseConfig() error = %v", err)
	}
	if !strings.Contains(buf.String(), "dedup window") {
		t.Fatalf("expected nftset_ttl warning mentioning the dedup window, got log: %q", buf.String())
	}
}

func TestIsBlockedIncludeIP(t *testing.T) {
	tests := []struct {
		name    string
		ip      string
		blocked bool
	}{
		{"invalid", "", true},
		{"ipv4 loopback", "127.0.0.1", true},
		{"ipv4 loopback high", "127.255.255.254", true},
		{"ipv6 loopback", "::1", true},
		{"rfc1918 10/8", "10.0.0.1", true},
		{"rfc1918 172.16/12", "172.16.0.1", true},
		{"rfc1918 192.168/16", "192.168.1.1", true},
		{"ipv6 ula fc00", "fc00::1", true},
		{"ipv6 ula fd00", "fd12:3456::1", true},
		{"ipv4 link-local metadata", "169.254.169.254", true},
		{"ipv6 link-local", "fe80::1", true},
		{"ipv6 link-local with zone", "fe80::1%eth0", true},
		{"ipv4 link-local multicast", "224.0.0.1", true},
		{"ipv6 link-local multicast", "ff02::1", true},
		{"ipv6 interface-local multicast", "ff01::1", true},
		{"ipv4 multicast", "239.255.255.250", true},
		{"ipv6 multicast", "ff0e::1", true},
		{"ipv4 unspecified", "0.0.0.0", true},
		{"ipv4 this network", "0.1.2.3", true},
		{"ipv6 unspecified", "::", true},
		{"ipv4 broadcast", "255.255.255.255", true},
		{"cgnat low", "100.64.0.1", true},
		{"cgnat high", "100.127.255.254", true},
		{"ipv4-mapped loopback", "::ffff:127.0.0.1", true},
		{"ipv4-mapped private", "::ffff:10.0.0.1", true},
		{"ipv4-mapped link-local", "::ffff:169.254.169.254", true},
		{"ipv4-mapped cgnat", "::ffff:100.64.0.1", true},
		{"ipv4-mapped unspecified", "::ffff:0.0.0.0", true},
		{"public cloudflare", "1.1.1.1", false},
		{"public google", "8.8.8.8", false},
		{"public example", "93.184.216.34", false},
		{"public below cgnat", "100.63.255.255", false},
		{"public above cgnat", "100.128.0.1", false},
		{"public ipv6", "2606:2800:220:1:248:1893:25c8:1946", false},
		{"public ipv4-mapped", "::ffff:93.184.216.34", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var addr netip.Addr
			if tt.ip != "" {
				var err error
				addr, err = netip.ParseAddr(tt.ip)
				if err != nil {
					t.Fatalf("ParseAddr(%q) error = %v", tt.ip, err)
				}
			}
			if got := isBlockedIncludeIP(addr); got != tt.blocked {
				t.Errorf("isBlockedIncludeIP(%q) = %v, want %v", tt.ip, got, tt.blocked)
			}
		})
	}
}

func TestIncludeHTTPBlocksLoopbackAndPrivateIPs(t *testing.T) {
	var canaryHits atomic.Int32
	canary := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		canaryHits.Add(1)
		_, _ = w.Write([]byte("canary.example\n"))
	}))
	defer canary.Close()

	_, err := ParseConfig(strings.NewReader(`
addr: ":1053"
resolvers:
  - type: filter
    rule:
      - include:` + canary.URL + `/ssrf-canary
`))
	if err == nil {
		t.Fatal("ParseConfig() error = nil, want loopback include to be rejected")
	}
	var fetchErr *IncludeFetchError
	if !errors.As(err, &fetchErr) {
		t.Fatalf("ParseConfig() error = %T (%v), want *IncludeFetchError", err, err)
	}
	if canaryHits.Load() != 0 {
		t.Fatalf("loopback canary received %d requests, want 0", canaryHits.Load())
	}

	// Verify private, link-local, CGNAT, and IPv6/IPv4-mapped targets are rejected
	// before any dial attempt is made.
	var dialCalls atomic.Int32
	origClient := includeHTTPClient
	includeHTTPClient = newIncludeHTTPClient(nil, func(ctx context.Context, network, address string) (net.Conn, error) {
		dialCalls.Add(1)
		return nil, errors.New("unexpected dial attempt to " + address)
	})
	t.Cleanup(func() { includeHTTPClient = origClient })

	blockedURLs := []string{
		"http://127.0.0.1:8080/rules.txt",
		"http://10.0.0.1/rules.txt",
		"http://172.16.0.1/rules.txt",
		"http://192.168.1.1/rules.txt",
		"http://169.254.169.254/latest/meta-data/",
		"http://100.64.0.1/rules.txt",
		"http://[::1]:8080/rules.txt",
		"http://[::ffff:127.0.0.1]:8080/rules.txt",
	}
	for _, u := range blockedURLs {
		t.Run(u, func(t *testing.T) {
			_, err := readIncludeRules(u, true)
			if err == nil {
				t.Fatalf("readIncludeRules(%q) error = nil, want blocked IP error", u)
			}
			var fe *IncludeFetchError
			if !errors.As(err, &fe) {
				t.Fatalf("readIncludeRules(%q) error = %T (%v), want *IncludeFetchError", u, err, err)
			}
		})
	}
	if dialCalls.Load() != 0 {
		t.Fatalf("dialFn called %d times for blocked IPs, want 0", dialCalls.Load())
	}
}

func TestIncludeHTTPBlocksHostnameResolvingToNonPublicIP(t *testing.T) {
	cases := []struct {
		name  string
		addrs []netip.Addr
	}{
		{"loopback", []netip.Addr{netip.MustParseAddr("127.0.0.1")}},
		{"mixed public and private", []netip.Addr{netip.MustParseAddr("93.184.216.34"), netip.MustParseAddr("10.0.0.5")}},
		{"cgnat", []netip.Addr{netip.MustParseAddr("100.64.1.2")}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var dialCalls atomic.Int32
			origClient := includeHTTPClient
			includeHTTPClient = newIncludeHTTPClient(
				func(ctx context.Context, network, host string) ([]netip.Addr, error) {
					return tc.addrs, nil
				},
				func(ctx context.Context, network, address string) (net.Conn, error) {
					dialCalls.Add(1)
					return nil, errors.New("unexpected dial attempt")
				},
			)
			t.Cleanup(func() { includeHTTPClient = origClient })

			_, err := readIncludeRules("http://rebind.example/rules.txt", true)
			if err == nil {
				t.Fatal("readIncludeRules() error = nil, want blocked IP error")
			}
			if dialCalls.Load() != 0 {
				t.Fatalf("dialFn called %d times, want 0", dialCalls.Load())
			}
		})
	}
}

func TestIncludeHTTPBlocksRedirectsToLoopbackAndUnsupportedSchemes(t *testing.T) {
	var canaryHits atomic.Int32
	canary := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		canaryHits.Add(1)
		_, _ = w.Write([]byte("secret.internal\n"))
	}))
	defer canary.Close()

	redirector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/to-loopback":
			http.Redirect(w, r, canary.URL+"/ssrf-canary", http.StatusFound)
		case "/to-private-host":
			http.Redirect(w, r, "http://internal.example/rules.txt", http.StatusFound)
		case "/to-file":
			http.Redirect(w, r, "file:///etc/passwd", http.StatusFound)
		default:
			http.NotFound(w, r)
		}
	}))
	defer redirector.Close()

	publicIP := netip.MustParseAddr("93.184.216.34")
	var dialer net.Dialer
	origClient := includeHTTPClient
	includeHTTPClient = newIncludeHTTPClient(
		func(ctx context.Context, network, host string) ([]netip.Addr, error) {
			switch host {
			case "public.example":
				return []netip.Addr{publicIP}, nil
			case "internal.example":
				return []netip.Addr{netip.MustParseAddr("127.0.0.1")}, nil
			default:
				return nil, errors.New("unexpected lookup for " + host)
			}
		},
		func(ctx context.Context, network, address string) (net.Conn, error) {
			host, _, err := net.SplitHostPort(address)
			if err != nil || host != publicIP.String() {
				t.Errorf("unexpected dial to %s", address)
				return nil, errors.New("blocked unexpected dial to " + address)
			}
			return dialer.DialContext(ctx, "tcp", redirector.Listener.Addr().String())
		},
	)
	t.Cleanup(func() { includeHTTPClient = origClient })

	for _, path := range []string{"/to-loopback", "/to-private-host", "/to-file"} {
		t.Run(path, func(t *testing.T) {
			_, err := readIncludeRules("http://public.example"+path, true)
			if err == nil {
				t.Fatalf("readIncludeRules(%s) error = nil, want redirect rejection", path)
			}
			var fe *IncludeFetchError
			if !errors.As(err, &fe) {
				t.Fatalf("readIncludeRules(%s) error = %T (%v), want *IncludeFetchError", path, err, err)
			}
		})
	}
	if canaryHits.Load() != 0 {
		t.Fatalf("loopback canary received %d requests via redirect, want 0", canaryHits.Load())
	}
}

func TestIncludeHTTPResponseSizeLimit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			_, _ = w.Write([]byte("example.com\nfoo.bar"))
		case "/exact":
			_, _ = w.Write(bytes.Repeat([]byte("a"), maxIncludeHTTPBytes))
		case "/oversized":
			_, _ = w.Write(bytes.Repeat([]byte("a"), maxIncludeHTTPBytes+1))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	publicIP := netip.MustParseAddr("93.184.216.34")
	var dialer net.Dialer
	origClient := includeHTTPClient
	includeHTTPClient = newIncludeHTTPClient(
		func(ctx context.Context, network, host string) ([]netip.Addr, error) {
			return []netip.Addr{publicIP}, nil
		},
		func(ctx context.Context, network, address string) (net.Conn, error) {
			return dialer.DialContext(ctx, "tcp", srv.Listener.Addr().String())
		},
	)
	t.Cleanup(func() { includeHTTPClient = origClient })

	t.Run("within limit", func(t *testing.T) {
		got, err := readIncludeRules("http://public.example/ok", true)
		if err != nil {
			t.Fatalf("readIncludeRules(/ok) error = %v", err)
		}
		want := []string{"example.com", "foo.bar"}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("readIncludeRules(/ok) = %v, want %v", got, want)
		}
	})

	t.Run("exact limit", func(t *testing.T) {
		got, err := readIncludeRules("http://public.example/exact", true)
		if err != nil {
			t.Fatalf("readIncludeRules(/exact) error = %v", err)
		}
		if len(got) != 1 || len(got[0]) != maxIncludeHTTPBytes {
			t.Fatalf("readIncludeRules(/exact) returned unexpected length %d", len(got[0]))
		}
	})

	t.Run("exceeds limit", func(t *testing.T) {
		_, err := readIncludeRules("http://public.example/oversized", true)
		if err == nil {
			t.Fatal("readIncludeRules(/oversized) error = nil, want max size error")
		}
		var fe *IncludeFetchError
		if !errors.As(err, &fe) {
			t.Fatalf("readIncludeRules(/oversized) error = %T (%v), want *IncludeFetchError", err, err)
		}
		if !strings.Contains(err.Error(), "exceeds max size") {
			t.Fatalf("readIncludeRules(/oversized) error = %v, want message mentioning exceeds max size", err)
		}
	})
}
