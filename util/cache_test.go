package util

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/miekg/dns"
)

func TestNewDnsCacheZeroTTLReturnsNoCache(t *testing.T) {
	cache := NewDnsCache(0)

	if _, ok := cache.(*NoCache); !ok {
		t.Fatalf("NewDnsCache(0) type = %T, want *NoCache", cache)
	}
}

func TestNoCacheIgnoresSetAndReturnsMiss(t *testing.T) {
	cache := NoCache{}
	q := dns.Question{Name: "example.com.", Qtype: dns.TypeA, Qclass: dns.ClassINET}
	msg := dns.Msg{}
	msg.SetQuestion(q.Name, q.Qtype)
	rr, err := dns.NewRR("example.com. 60 IN A 203.0.113.10")
	if err != nil {
		t.Fatalf("dns.NewRR() error = %v", err)
	}
	msg.Answer = []dns.RR{rr}

	cache.Set(q, msg, time.Minute)

	got, ok := cache.Get(q)
	if ok || len(got.Question) != 0 || len(got.Answer) != 0 || got.Rcode != 0 {
		t.Fatalf("NoCache.Get() = (%+v, %v), want zero-value miss", got, ok)
	}
}

func TestDnsCacheStoresAndExpiresEntry(t *testing.T) {
	ttl := 25 * time.Millisecond
	cache := NewDnsCache(ttl)
	q := dns.Question{Name: "example.org.", Qtype: dns.TypeA, Qclass: dns.ClassINET}
	msg := dns.Msg{}
	msg.SetQuestion(q.Name, q.Qtype)
	rr, err := dns.NewRR("example.org. 60 IN A 198.51.100.7")
	if err != nil {
		t.Fatalf("dns.NewRR() error = %v", err)
	}
	msg.Answer = []dns.RR{rr}

	cache.Set(q, msg, ttl)

	got, ok := cache.Get(q)
	if !ok {
		t.Fatalf("cache.Get() before expiry ok = false, want true")
	}
	if len(got.Question) != 1 || got.Question[0] != q {
		t.Fatalf("cache.Get() before expiry question = %+v, want %+v", got.Question, msg.Question)
	}
	if len(got.Answer) != 1 || got.Answer[0].Header().Name != rr.Header().Name {
		t.Fatalf("cache.Get() before expiry answer = %+v, want %+v", got.Answer, msg.Answer)
	}

	time.Sleep(50 * time.Millisecond)

	got, ok = cache.Get(q)
	if ok || len(got.Question) != 0 || len(got.Answer) != 0 || got.Rcode != 0 {
		t.Fatalf("cache.Get() after expiry = (%+v, %v), want zero-value miss", got, ok)
	}
}

func TestDnsCacheSetTTLRules(t *testing.T) {
	t.Run("zero ttl uses default ttl", func(t *testing.T) {
		ttl := 40 * time.Millisecond
		cache := NewDnsCache(ttl)
		q := dns.Question{Name: "default-ttl.example.", Qtype: dns.TypeA, Qclass: dns.ClassINET}
		msg := dns.Msg{}
		msg.SetQuestion(q.Name, q.Qtype)

		cache.Set(q, msg, 0)

		if _, ok := cache.Get(q); !ok {
			t.Fatal("cache.Get() with ttl=0 immediately after Set = miss, want hit")
		}
		time.Sleep(ttl + 20*time.Millisecond)
		if _, ok := cache.Get(q); ok {
			t.Fatal("cache.Get() after default ttl = hit, want miss")
		}
	})

	t.Run("negative ttl skips caching", func(t *testing.T) {
		cache := NewDnsCache(time.Minute)
		q := dns.Question{Name: "negative-ttl.example.", Qtype: dns.TypeA, Qclass: dns.ClassINET}
		msg := dns.Msg{}
		msg.SetQuestion(q.Name, q.Qtype)

		cache.Set(q, msg, -1)

		if _, ok := cache.Get(q); ok {
			t.Fatal("cache.Get() after Set with ttl=-1 = hit, want miss")
		}
	})
}

func TestDnsCacheClearInvalidatesHits(t *testing.T) {
	cache := NewDnsCache(time.Minute)
	q := dns.Question{Name: "clear.example.", Qtype: dns.TypeA, Qclass: dns.ClassINET}
	msg := dns.Msg{}
	msg.SetQuestion(q.Name, q.Qtype)

	cache.Set(q, msg, time.Minute)
	if got, ok := cache.Get(q); !ok || len(got.Question) != 1 {
		t.Fatalf("cache.Get() before Clear = (%+v, %v), want a hit", got.Question, ok)
	}

	cache.Clear()

	got, ok := cache.Get(q)
	if ok || len(got.Question) != 0 || len(got.Answer) != 0 || got.Rcode != 0 {
		t.Fatalf("cache.Get() after Clear = (%+v, %v), want zero-value miss", got, ok)
	}
}

func TestNoCacheClearIsNoOp(t *testing.T) {
	// NoCache must satisfy the Cache interface including Clear and not panic.
	cache := NewDnsCache(0)
	cache.Clear()
}

func TestDnsCacheAsyncSweepReclaimsExpiredAndPreservesFresh(t *testing.T) {
	ttl := 25 * time.Millisecond
	cache := NewDnsCache(ttl).(*dnsCache)
	msg := dns.Msg{}
	msg.SetQuestion("expired.example.", dns.TypeA)

	for i := 0; i < 50; i++ {
		q := dns.Question{Name: fmt.Sprintf("expired-%d.example.", i), Qtype: dns.TypeA, Qclass: dns.ClassINET}
		cache.Set(q, msg, ttl)
	}
	freshQ := dns.Question{Name: "fresh.example.", Qtype: dns.TypeA, Qclass: dns.ClassINET}
	cache.Set(freshQ, msg, time.Minute)

	time.Sleep(ttl + 15*time.Millisecond)

	// Trigger async sweep on a miss.
	missQ := dns.Question{Name: "missing.example.", Qtype: dns.TypeA, Qclass: dns.ClassINET}
	if _, ok := cache.Get(missQ); ok {
		t.Fatal("cache.Get(missQ) = hit, want miss")
	}

	// Wait for the async sweep to finish and reclaim expired entries.
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		count := 0
		cache.store.Load().Range(func(_, _ any) bool {
			count++
			return true
		})
		if count == 1 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}

	count := 0
	cache.store.Load().Range(func(_, _ any) bool {
		count++
		return true
	})
	if count != 1 {
		t.Fatalf("remaining entries after async sweep = %d, want 1", count)
	}
	if _, ok := cache.Get(freshQ); !ok {
		t.Fatal("fresh entry was evicted by async sweep")
	}
}

func TestDnsCacheConcurrentGetSetClearAndSweep(t *testing.T) {
	cache := NewDnsCache(5 * time.Millisecond)
	var wg sync.WaitGroup
	stop := make(chan struct{})

	worker := func(fn func()) {
		defer wg.Done()
		for {
			select {
			case <-stop:
				return
			default:
				fn()
			}
		}
	}

	mkQ := func(i int) dns.Question {
		return dns.Question{Name: fmt.Sprintf("race-%d.example.", i%64), Qtype: dns.TypeA, Qclass: dns.ClassINET}
	}

	wg.Add(4)
	go worker(func() {
		for i := 0; i < 64; i++ {
			q := mkQ(i)
			msg := dns.Msg{}
			msg.SetQuestion(q.Name, dns.TypeA)
			cache.Set(q, msg, 5*time.Millisecond)
		}
	})
	go worker(func() {
		for i := 0; i < 64; i++ {
			_, _ = cache.Get(mkQ(i))
		}
	})
	go worker(func() {
		_, _ = cache.Get(dns.Question{Name: "always-miss.example.", Qtype: dns.TypeA, Qclass: dns.ClassINET})
	})
	go worker(func() {
		cache.Clear()
		time.Sleep(2 * time.Millisecond)
	})

	time.Sleep(150 * time.Millisecond)
	close(stop)
	wg.Wait()
}

func TestDnsCacheSweepDoesNotEvictReplacedEntry(t *testing.T) {
	ttl := 25 * time.Millisecond
	cache := NewDnsCache(ttl).(*dnsCache)
	q := dns.Question{Name: "replaced.example.", Qtype: dns.TypeA, Qclass: dns.ClassINET}
	oldMsg := dns.Msg{}
	oldMsg.SetQuestion(q.Name, q.Qtype)
	oldMsg.Id = 1

	newMsg := dns.Msg{}
	newMsg.SetQuestion(q.Name, q.Qtype)
	newMsg.Id = 2

	m := cache.store.Load()
	expiredEntry := &cacheEntry{msg: oldMsg, expiresAt: cache.nowNano() - int64(time.Second)}
	m.Store(q, expiredEntry)

	// Simulate a concurrent Set replacing the expired entry before CompareAndDelete runs.
	cache.Set(q, newMsg, time.Minute)
	if m.CompareAndDelete(q, expiredEntry) {
		t.Fatal("CompareAndDelete evicted a newly replaced entry")
	}
	cache.sweep(m, cache.nowNano())

	got, ok := cache.Get(q)
	if !ok || got.Id != newMsg.Id {
		t.Fatalf("cache.Get(q) = (id=%d, ok=%v), want (id=%d, ok=true)", got.Id, ok, newMsg.Id)
	}
}

func BenchmarkDnsCacheGetHit(b *testing.B) {
	c := NewDnsCache(time.Minute)
	q := dns.Question{Name: "hit.example.com.", Qtype: dns.TypeA, Qclass: dns.ClassINET}
	msg := dns.Msg{}
	msg.SetQuestion(q.Name, q.Qtype)
	c.Set(q, msg, time.Minute)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, ok := c.Get(q); !ok {
			b.Fatal("expected hit")
		}
	}
}

func BenchmarkDnsCacheGetMiss(b *testing.B) {
	c := NewDnsCache(time.Minute)
	q := dns.Question{Name: "miss.example.com.", Qtype: dns.TypeA, Qclass: dns.ClassINET}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, ok := c.Get(q); ok {
			b.Fatal("expected miss")
		}
	}
}

func BenchmarkDnsCacheGetMissAfterTTL50k(b *testing.B) {
	ttl := 20 * time.Millisecond
	missQ := dns.Question{Name: "missing.example.com.", Qtype: dns.TypeA, Qclass: dns.ClassINET}
	msg := dns.Msg{}
	msg.SetQuestion("entry.example.com.", dns.TypeA)
	c := NewDnsCache(ttl)
	for j := 0; j < 50000; j++ {
		q := dns.Question{Name: fmt.Sprintf("host-%d.example.com.", j), Qtype: dns.TypeA, Qclass: dns.ClassINET}
		c.Set(q, msg, ttl)
	}
	time.Sleep(ttl + 5*time.Millisecond)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = c.Get(missQ)
	}
}
