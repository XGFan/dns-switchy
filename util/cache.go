package util

import (
	"log"
	"sync"
	"sync/atomic"
	"time"

	"github.com/miekg/dns"
)

type Cache interface {
	Set(q dns.Question, msg dns.Msg, ttl time.Duration)
	Get(q dns.Question) (dns.Msg, bool)
	// Clear drops all cached entries. Used after a resolver swap so stale
	// routing decisions are not masked by previously cached answers.
	Clear()
}

type NoCache struct {
}

func (n NoCache) Close() {
}

func (n NoCache) Set(_ dns.Question, _ dns.Msg, _ time.Duration) {
}

func (n NoCache) Get(_ dns.Question) (dns.Msg, bool) {
	return dns.Msg{}, false
}

func (n NoCache) Clear() {
}

type cacheEntry struct {
	msg       dns.Msg
	expiresAt int64
}

// dnsCache is a lock-free TTL cache backed by sync.Map behind an atomic.Pointer
// so Clear() swaps maps without locking. Expired entries are lazily removed on
// Get via CompareAndDelete and periodically swept asynchronously off the query
// goroutine.
type dnsCache struct {
	ttl       time.Duration
	epoch     time.Time
	store     atomic.Pointer[sync.Map]
	nextClean atomic.Int64
	cleaning  atomic.Bool
}

func (c *dnsCache) nowNano() int64 {
	return int64(time.Since(c.epoch))
}

func (c *dnsCache) Set(q dns.Question, msg dns.Msg, ttl time.Duration) {
	if ttl == 0 {
		ttl = c.ttl
	}
	if ttl <= 0 {
		return
	}
	c.store.Load().Store(q, &cacheEntry{
		msg:       msg,
		expiresAt: c.nowNano() + int64(ttl),
	})
}

func (c *dnsCache) Get(q dns.Question) (dns.Msg, bool) {
	m := c.store.Load()
	now := c.nowNano()
	if v, ok := m.Load(q); ok {
		entry := v.(*cacheEntry)
		if entry.expiresAt > now {
			return entry.msg, true
		}
		m.CompareAndDelete(q, entry)
	}
	c.maybeSweep(m, now)
	return dns.Msg{}, false
}

func (c *dnsCache) maybeSweep(m *sync.Map, now int64) {
	if now < c.nextClean.Load() {
		return
	}
	if !c.cleaning.CompareAndSwap(false, true) {
		return
	}
	if now < c.nextClean.Load() {
		c.cleaning.Store(false)
		return
	}
	go func() {
		defer c.cleaning.Store(false)
		c.sweep(m, now)
		c.nextClean.Store(c.nowNano() + int64(c.ttl))
	}()
}

func (c *dnsCache) sweep(m *sync.Map, now int64) {
	m.Range(func(k, v any) bool {
		entry := v.(*cacheEntry)
		if entry.expiresAt <= now {
			m.CompareAndDelete(k, entry)
		}
		return true
	})
}

func (c *dnsCache) Clear() {
	c.store.Store(new(sync.Map))
	c.nextClean.Store(c.nowNano() + int64(c.ttl))
}

func NewDnsCache(ttl time.Duration) Cache {
	if ttl <= 0 {
		log.Println("cache is disabled")
		return &NoCache{}
	}
	c := &dnsCache{
		ttl:   ttl,
		epoch: time.Now(),
	}
	c.store.Store(new(sync.Map))
	c.nextClean.Store(int64(ttl))
	return c
}
