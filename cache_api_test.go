package main

import (
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"dns-switchy/config"
	"dns-switchy/resolver"
	"dns-switchy/util"

	"github.com/miekg/dns"
)

func postCacheClear(t *testing.T, srv *DnsSwitchyServer, method, body string) (int, map[string]interface{}) {
	t.Helper()
	r := httptest.NewRequest(method, "http://127.0.0.1/api/cache/clear", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	srv.httpMux().ServeHTTP(w, r)
	var resp map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	return w.Code, resp
}

// startCountingDNS 起一个本地 UDP DNS 服务器：任何查询都应答一条 A 记录，并计数。
func startCountingDNS(t *testing.T) (string, *atomic.Int32) {
	t.Helper()
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	calls := new(atomic.Int32)
	srv := &dns.Server{PacketConn: pc, Handler: dns.HandlerFunc(func(w dns.ResponseWriter, req *dns.Msg) {
		calls.Add(1)
		_ = w.WriteMsg(makeAResponse(req, "10.0.0.1"))
	})}
	go func() { _ = srv.ActivateAndServe() }()
	t.Cleanup(func() { _ = srv.Shutdown() })
	return pc.LocalAddr().String(), calls
}

func TestApiCacheClearGlobal(t *testing.T) {
	srv := newServerForTest(nil)
	srv.dnsCache = util.NewDnsCache(time.Minute)
	q := makeQuery("cached.example.", dns.TypeA)
	srv.dnsCache.Set(q.Question[0], *makeAResponse(q, "1.1.1.1"), 0)

	code, resp := postCacheClear(t, srv, http.MethodPost, `{"target":"global"}`)
	if code != http.StatusOK || resp["ok"] != true {
		t.Fatalf("got %d %v, want 200 ok", code, resp)
	}
	if got := srv.dnsCache.Get(q.Question[0]); !reflect.DeepEqual(got, util.None) {
		t.Fatalf("global cache still holds %v", got)
	}
}

func newTestPreloader(t *testing.T, name, upstreamAddr string) *resolver.Preloader {
	t.Helper()
	pl, err := resolver.NewPreloader(&config.PreloaderConfig{ForwardConfig: config.ForwardConfig{
		Name:           name,
		TTL:            time.Minute,
		UpstreamConfig: config.UpstreamConfig{Url: upstreamAddr},
	}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pl.Close)
	return pl
}

// preloader 目标按名字只清那一个：它清完再查要重新走上游，另一个 preloader 和全局缓存都不受影响。
func TestApiCacheClearPreloader(t *testing.T) {
	addr, calls := startCountingDNS(t)
	warm := newTestPreloader(t, "warm", addr)
	other := newTestPreloader(t, "other", addr)
	srv := newServerForTest([]resolver.DnsResolver{&namedResolver{}, warm, other})
	srv.dnsCache = util.NewDnsCache(time.Minute)
	global := makeQuery("global.example.", dns.TypeA)
	srv.dnsCache.Set(global.Question[0], *makeAResponse(global, "1.1.1.1"), 0)

	queryBoth := func() {
		t.Helper()
		for _, pl := range []*resolver.Preloader{warm, other} {
			if _, err := pl.Resolve(makeQuery(pl.Name+".example.", dns.TypeA)); err != nil {
				t.Fatalf("Resolve via %s: %v", pl.Name, err)
			}
		}
	}
	queryBoth()
	queryBoth()
	if got := calls.Load(); got != 2 {
		t.Fatalf("upstream calls before clear = %d, want 2 (one per preloader)", got)
	}

	code, resp := postCacheClear(t, srv, http.MethodPost, `{"target":"preloader","name":"warm"}`)
	if code != http.StatusOK || resp["ok"] != true {
		t.Fatalf("got %d %v, want 200 ok", code, resp)
	}
	queryBoth()
	if got := calls.Load(); got != 3 {
		t.Fatalf("upstream calls after clear = %d, want 3 (only warm re-resolves)", got)
	}
	if got := srv.dnsCache.Get(global.Question[0]); reflect.DeepEqual(got, util.None) {
		t.Fatal("clearing a preloader cache also dropped the global cache entry")
	}
}

func TestApiCacheClearRejects(t *testing.T) {
	cases := []struct {
		name, method, body string
		want               int
	}{
		{"unknown target", http.MethodPost, `{"target":"mdns"}`, http.StatusBadRequest},
		{"missing target", http.MethodPost, `{}`, http.StatusBadRequest},
		{"preloader without name", http.MethodPost, `{"target":"preloader"}`, http.StatusBadRequest},
		{"no such preloader", http.MethodPost, `{"target":"preloader","name":"nope"}`, http.StatusNotFound},
		{"bad json", http.MethodPost, `{`, http.StatusBadRequest},
		{"GET", http.MethodGet, "", http.StatusMethodNotAllowed},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if code, resp := postCacheClear(t, newServerForTest(nil), c.method, c.body); code != c.want {
				t.Fatalf("got %d %v, want %d", code, resp, c.want)
			}
		})
	}
}
