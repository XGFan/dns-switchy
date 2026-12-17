package resolver

import (
	"dns-switchy/config"
	"fmt"
	"github.com/miekg/dns"
	"log"
	"sync"
	"sync/atomic"
	"time"
)

// preloaderIdleTicks：一个名字连续这么多个刷新周期没被查询就淘汰、不再刷新。否则查过的每个
// 名字都会被永久保留并按周期重新解析，内存和上游请求随运行时间单调增长。
const preloaderIdleTicks = 60

// preloaderRefreshWorkers：一轮刷新最多同时在途的上游查询数。
const preloaderRefreshWorkers = 8

// preloaderStaleTTL：条目已过期（上游刷新失败、在返回旧结果）时给客户端的 RR TTL（秒），取 RFC 8767 的建议值。
const preloaderStaleTTL = 30

type Preloader struct {
	*Forward
	dnsCache  sync.Map
	lastHit   sync.Map // dns.Question -> *atomic.Int64（最近一次被查询的 UnixNano）
	ticker    *time.Ticker
	stop      chan struct{}
	done      chan struct{}
	closeOnce sync.Once
}

func (pl *Preloader) TTL() time.Duration {
	return -1
}

// NftSetSpec 显式委托内部 Forward，而非依赖匿名内嵌的方法提升：preloader 是 corp
// 解析器的常用类型，必须确保钩子能拿到它的 nftset 配置，并对 nil Forward 做防御。
func (pl *Preloader) NftSetSpec() (set4 string, ttl time.Duration) {
	if pl.Forward == nil {
		return "", 0
	}
	return pl.Forward.NftSetSpec()
}

func (pl *Preloader) Close() {
	pl.closeOnce.Do(func() {
		if pl.ticker != nil {
			pl.ticker.Stop()
		}
		if pl.stop != nil {
			close(pl.stop)
		}
		if pl.done != nil {
			<-pl.done
		}
		if pl.Forward != nil {
			pl.Forward.Close()
		}
	})
}

func (pl *Preloader) Work() {
	defer close(pl.done)
	for {
		select {
		case <-pl.stop:
			log.Printf("preloader %s exit", pl)
			return
		case <-pl.ticker.C:
			pl.refresh(time.Now())
		}
	}
}

// refresh 每轮重新解析所有条目（最多 preloaderRefreshWorkers 个并行），全部完成才返回；
// 超过 preloaderIdleTicks 个周期没被查询的条目直接淘汰。
//
// 不按 ExpiredAt 跳过：任何条目在下一轮 tick 前都会过期，跳过只会让它过期后被当作旧结果返回。
// 只刷已过期的，本轮刚刷新的条目（ExpiredAt = tick + 解析耗时 + ttl）在下一轮还差一点没过期，
// 实际刷新间隔变成 2×ttl；留 ttl/2 余量，则后半个周期才写入的新条目要到第二轮才刷新。
func (pl *Preloader) refresh(now time.Time) {
	idleBefore := now.Add(-preloaderIdleTicks * pl.ttl).UnixNano()
	sem := make(chan struct{}, preloaderRefreshWorkers)
	var wg sync.WaitGroup
	pl.dnsCache.Range(func(key, _ interface{}) bool {
		oldQ := key.(dns.Question)
		if pl.lastHitOf(oldQ) < idleBefore {
			pl.dnsCache.Delete(oldQ)
			pl.lastHit.Delete(oldQ)
			return true
		}
		newMsg := new(dns.Msg)
		newMsg.Question = append(newMsg.Question, oldQ)
		newMsg.Id = dns.Id()
		newMsg.RecursionDesired = true
		sem <- struct{}{}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			_, _ = pl.PreLoad(newMsg)
		}()
		return true
	})
	wg.Wait()
}

func (pl *Preloader) touch(q dns.Question, now time.Time) {
	v, ok := pl.lastHit.Load(q)
	if !ok {
		v, _ = pl.lastHit.LoadOrStore(q, new(atomic.Int64))
	}
	v.(*atomic.Int64).Store(now.UnixNano())
}

func (pl *Preloader) lastHitOf(q dns.Question) int64 {
	if v, ok := pl.lastHit.Load(q); ok {
		return v.(*atomic.Int64).Load()
	}
	return 0
}

// ClearCache 清空本 preloader 的缓存与查询时间记录，之后的查询重新走上游。
// 正在进行的一轮刷新可能把刚解析完的条目写回：那是新鲜结果，不影响「清空」的语义；
// 它没有查询时间记录，下一轮刷新时若仍没被查询就按闲置淘汰。
func (pl *Preloader) ClearCache() {
	pl.dnsCache.Clear()
	pl.lastHit.Clear()
}

type TimeItem struct {
	ExpiredAt time.Time
	Item      *dns.Msg
}

func (pl *Preloader) PreLoad(msg *dns.Msg) (*dns.Msg, error) {
	resolve, err := pl.Forward.Resolve(msg)
	if err == nil && len(resolve.Answer) > 0 {
		pl.dnsCache.Store(
			msg.Question[0],
			TimeItem{time.Now().Add(pl.ttl), resolve.Copy()},
		)
	}
	return resolve, err
}

// cachedResponse 返回缓存应答的副本，RR TTL 改写为 max(1, min(原 TTL, ttl) − 已缓存时长)：
// 客户端缓存不会超过下一次刷新，后台刷新的结果能及时生效。条目已过期时统一给 preloaderStaleTTL。
func (pl *Preloader) cachedResponse(item TimeItem, now time.Time) *dns.Msg {
	resp := item.Item.Copy()
	remaining := item.ExpiredAt.Sub(now)
	age := pl.ttl - remaining // ExpiredAt = 写入时间 + ttl
	for _, rrs := range [][]dns.RR{resp.Answer, resp.Ns, resp.Extra} {
		for _, rr := range rrs {
			h := rr.Header()
			if h.Rrtype == dns.TypeOPT {
				continue
			}
			if remaining <= 0 {
				h.Ttl = preloaderStaleTTL
				continue
			}
			left := min(time.Duration(h.Ttl)*time.Second, pl.ttl) - age
			h.Ttl = uint32(max((left+time.Second-1)/time.Second, 1))
		}
	}
	return resp
}

func (pl *Preloader) Resolve(msg *dns.Msg) (*dns.Msg, error) {
	q := msg.Question[0]
	if cached, exist := pl.dnsCache.Load(q); exist {
		now := time.Now()
		pl.touch(q, now)
		return pl.cachedResponse(cached.(TimeItem), now), nil
	}
	resp, err := pl.PreLoad(msg)
	// 只为真正进了缓存的名字记录查询时间：lastHit 的条目随缓存条目一起淘汰，
	// 没答案、没进缓存的名字若也记录，就会在 lastHit 里永久残留。
	if cached, stored := pl.dnsCache.Load(q); stored {
		now := time.Now()
		pl.touch(q, now)
		// 首次查询的应答也按同样规则封顶 TTL。
		return pl.cachedResponse(cached.(TimeItem), now), err
	}
	return resp, err
}

func NewPreloader(pc *config.PreloaderConfig) (*Preloader, error) {
	if pc.TTL <= 0 {
		return nil, fmt.Errorf("invalid preloader ttl: %s", pc.TTL)
	}
	forward, err := NewForward(&pc.ForwardConfig)
	if err != nil {
		log.Println("init preloader fail")
		return nil, err
	}
	p := &Preloader{
		Forward:  forward,
		dnsCache: sync.Map{},
		ticker:   time.NewTicker(pc.TTL),
		stop:     make(chan struct{}),
		done:     make(chan struct{}),
	}
	go p.Work()
	return p, nil
}
