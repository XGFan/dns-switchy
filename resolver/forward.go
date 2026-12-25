package resolver

import (
	"context"
	"crypto/x509"
	"dns-switchy/config"
	"dns-switchy/util"
	"errors"
	"fmt"
	"github.com/AdguardTeam/dnsproxy/upstream"
	"github.com/miekg/dns"
	"log"
	"log/slog"
	"net/netip"
	"strings"
	"sync"
	"time"
)

var BreakError = errors.New("stop on fail")

// upstreamLogger 丢掉 dnsproxy 每次交换失败都打的 "response received"：失败原因已随查询错误
// 进入 dns-switchy 自己的查询日志，保留它只会让每次失败在 syslog 里出现两遍。其余日志照常输出。
var upstreamLogger = slog.New(dropMsgHandler{Handler: slog.Default().Handler(), msg: "response received"})

type dropMsgHandler struct {
	slog.Handler
	msg string
}

func (h dropMsgHandler) Handle(ctx context.Context, r slog.Record) error {
	if r.Message == h.msg {
		return nil
	}
	return h.Handler.Handle(ctx, r)
}

func (h dropMsgHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return dropMsgHandler{Handler: h.Handler.WithAttrs(attrs), msg: h.msg}
}

func (h dropMsgHandler) WithGroup(name string) slog.Handler {
	return dropMsgHandler{Handler: h.Handler.WithGroup(name), msg: h.msg}
}

type Forward struct {
	Name string
	upstream.Upstream
	util.DomainMatcher
	ttl         time.Duration
	stat        ForwardStat
	breakOnFail bool
	nftSet      string
	nftSetTTL   time.Duration

	probeWg     sync.WaitGroup
	probeCtx    context.Context
	probeCancel context.CancelFunc
}

// Alive 报告健康追踪状态（判死后查询直接跳过，见 ForwardStat）。
func (forward *Forward) Alive() bool {
	return forward.stat.isAlive()
}

func (forward *Forward) TTL() time.Duration {
	return forward.ttl
}

func (forward *Forward) NftSetSpec() (set4 string, ttl time.Duration) {
	return forward.nftSet, forward.nftSetTTL
}

func (forward *Forward) Close() {
	forward.stat.mu.Lock()
	forward.stat.closed = true
	cancel := forward.probeCancel
	forward.stat.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	forward.probeWg.Wait()
	if forward.Upstream != nil {
		_ = forward.Upstream.Close()
	}
	log.Printf("%s closed", forward)
}

func (forward *Forward) String() string {
	return forward.Name
}

func (forward *Forward) Accept(msg *dns.Msg) bool {
	question := msg.Question[0]
	domain := strings.TrimRight(question.Name, ".")
	return forward.MatchDomain(domain)
}

func (forward *Forward) Resolve(msg *dns.Msg) (*dns.Msg, error) {
	if forward.stat.isAlive() {
		resp, err := forward.Exchange(context.Background(), msg)
		if changed, alive := forward.stat.checkStatus(err); changed && !alive {
			log.Printf("%s is dead, will skip", forward.String())
		}
		if err != nil && forward.breakOnFail {
			return resp, fmt.Errorf("%w: %v", BreakError, err)
		}
		return resp, err
	} else {
		if ctx, ok := forward.tryStartProbe(); ok {
			probe := msg.Copy()
			go func(probe *dns.Msg) {
				defer forward.probeWg.Done()
				_, err := forward.Exchange(ctx, probe)
				if changed, alive := forward.stat.finishProbe(err); changed && alive {
					log.Printf("%s is alive, will cusome", forward.String())
				}
			}(probe)
		}
		if forward.breakOnFail {
			return nil, fmt.Errorf("%w: %s is dead, skipped", BreakError, forward)
		}
		return nil, errors.New(forward.String() + ": too many fail, just skip")
	}
}

func (forward *Forward) tryStartProbe() (context.Context, bool) {
	forward.stat.mu.Lock()
	defer forward.stat.mu.Unlock()
	if !forward.stat.tryStartProbeLocked() {
		return nil, false
	}
	if forward.probeCtx == nil {
		forward.probeCtx, forward.probeCancel = context.WithCancel(context.Background())
	}
	forward.probeWg.Add(1)
	return forward.probeCtx, true
}

// deadAfterNoSuccess：判死除了连续失败次数，还要求这段时间内没有任何成功。
//
// 只看「连续失败」会把个别名字的失败误判成上游整体不可用：一批同时发出、同时超时的查询
// 在计数上就是「连续」的（线上 dnsmasq 因几条 dns-sd / 公网 ip6.arpa 反查超时被反复判死，
// 期间其余名字都在正常应答，*.lan 却全部 SERVFAIL）。上游真挂时没有任何成功，照样会判死、
// 快速失败，不必让每个查询都等满超时（ric 配 10s 超时，单次失败要 20s）。
const deadAfterNoSuccess = 30 * time.Second

// deadProbeCooldown：上游判死后单次探活失败的冷却间隔，避免上游不可达时持续高频探活。
const deadProbeCooldown = 5 * time.Second

type ForwardStat struct {
	mu           sync.Mutex
	alive        bool
	failCount    int
	successCount int
	lastSuccess  time.Time
	probing      bool
	nextProbeAt  time.Time
	closed       bool
	now          func() time.Time // 单测注入；nil 用 time.Now
}

func (stat *ForwardStat) clock() time.Time {
	if stat.now != nil {
		return stat.now()
	}
	return time.Now()
}

func (stat *ForwardStat) isAlive() bool {
	stat.mu.Lock()
	defer stat.mu.Unlock()
	return stat.alive
}

func (stat *ForwardStat) snapshot() (alive bool, failCount int, successCount int) {
	stat.mu.Lock()
	defer stat.mu.Unlock()
	return stat.alive, stat.failCount, stat.successCount
}

func (stat *ForwardStat) tryStartProbeLocked() bool {
	if stat.alive || stat.closed || stat.probing {
		return false
	}
	if !stat.nextProbeAt.IsZero() && stat.clock().Before(stat.nextProbeAt) {
		return false
	}
	stat.probing = true
	return true
}

func (stat *ForwardStat) checkStatus(e error) (changed bool, alive bool) {
	stat.mu.Lock()
	defer stat.mu.Unlock()
	return stat.checkStatusLocked(e, stat.clock())
}

func (stat *ForwardStat) finishProbe(e error) (changed bool, alive bool) {
	stat.mu.Lock()
	defer stat.mu.Unlock()
	now := stat.clock()
	stat.probing = false
	if e != nil {
		stat.nextProbeAt = now.Add(deadProbeCooldown)
	} else {
		stat.nextProbeAt = time.Time{}
	}
	return stat.checkStatusLocked(e, now)
}

func (stat *ForwardStat) checkStatusLocked(e error, now time.Time) (changed bool, alive bool) {
	if e == nil {
		stat.lastSuccess = now
	}
	if stat.alive {
		if e != nil {
			stat.failCount += 1
			if stat.failCount >= 5 && now.Sub(stat.lastSuccess) >= deadAfterNoSuccess {
				stat.failCount = 0
				stat.successCount = 0
				stat.alive = false
				stat.nextProbeAt = time.Time{}
				changed = true
			}
		} else {
			stat.failCount = 0
		}
	} else {
		if e != nil {
			stat.successCount = 0
		} else {
			stat.successCount += 1
			if stat.successCount >= 5 {
				stat.failCount = 0
				stat.successCount = 0
				stat.alive = true
				stat.nextProbeAt = time.Time{}
				changed = true
			}
		}
	}
	return changed, stat.alive
}

// MultiUpstream races several upstreams concurrently (first success wins) and
// tracks in-flight Exchange goroutines so Close() can wait for losers to exit
// before tearing down the upstream connections (avoids Exchange-after-close).
type MultiUpstream struct {
	upstreams []upstream.Upstream
	wg        sync.WaitGroup
}

func NewMultiUpstream(upstreams []upstream.Upstream) *MultiUpstream {
	return &MultiUpstream{upstreams: upstreams}
}

func (mu *MultiUpstream) Close() error {
	// Wait for all in-flight racing Exchange goroutines (the losers that are
	// still blocked inside up.Exchange) to return before closing upstreams.
	mu.wg.Wait()
	for _, u := range mu.upstreams {
		_ = u.Close()
	}
	return nil
}

func (mu *MultiUpstream) Exchange(ctx context.Context, m *dns.Msg) (*dns.Msg, error) {
	if len(mu.upstreams) == 1 {
		// Single upstream: synchronous, no goroutine, already covered by the
		// caller's lifecycle (outer RCU). No WaitGroup tracking needed.
		return mu.upstreams[0].Exchange(ctx, m)
	}
	result := make(chan interface{})
	// done 只用于通知输家放弃回传结果，必须独立于调用方 ctx：若派生自 ctx，
	// ctx 取消时 done 与 result 同时就绪，goroutine 可能随机丢弃结果，下面的收集循环会永久阻塞。
	done, cancelFunc := context.WithCancel(context.Background())
	defer cancelFunc()
	for _, u := range mu.upstreams {
		mu.wg.Add(1)
		go func(up upstream.Upstream, q *dns.Msg) {
			defer mu.wg.Done()
			resp, err := up.Exchange(ctx, q.Copy())
			var r interface{}
			if err != nil {
				r = err
			} else {
				if resp.Rcode == dns.RcodeRefused {
					r = errors.New(up.Address() + " refused request: " + q.Question[0].String())
				} else {
					r = resp
				}
			}
			select {
			case <-done.Done():
				return
			case result <- r:
				return
			}
		}(u, m)
	}
	for range mu.upstreams {
		ret := <-result
		if r, ok := ret.(*dns.Msg); ok {
			return r, nil
		}
	}
	return nil, errors.New("all upstreams fail")
}

func (mu *MultiUpstream) Address() string {
	addresses := make([]string, 0)
	for _, u := range mu.upstreams {
		addresses = append(addresses, u.Address())
	}
	return strings.Join(addresses, ",")
}

func NewForward(config *config.ForwardConfig) (*Forward, error) {
	var err error
	domainMatcher, err := util.NewDomainMatcher(config.Rule)
	if err != nil {
		return nil, fmt.Errorf("init domain matcher fail: %w", err)
	}
	upstreams := make([]upstream.Upstream, 0)
	if config.UpstreamConfig.Url != "" {
		firstLevel, err := createUpStream(config.UpstreamConfig)
		if err == nil {
			upstreams = append(upstreams, firstLevel)
		} else {
			log.Printf("init first class upstream with %v fail: %v ", config.UpstreamConfig, err)
		}
	}
	for _, upConfig := range config.Upstreams {
		one, err := createUpStream(upConfig)
		if err == nil {
			upstreams = append(upstreams, one)
		} else {
			log.Printf("init upstream with %v fail: %v ", upConfig, err)
		}
	}
	if len(upstreams) == 0 {
		err = fmt.Errorf("all url fails")
	}
	up := NewMultiUpstream(upstreams)

	if err != nil {
		return nil, fmt.Errorf("init upstream with %v fail: %w ", config, err)
	}
	return &Forward{
		Name:          config.Name,
		Upstream:      up,
		DomainMatcher: domainMatcher,
		ttl:           config.TTL,
		stat:          ForwardStat{alive: true},
		breakOnFail:   config.BreakOnFail,
		nftSet:        config.NftSet,
		nftSetTTL:     config.NftSetTTL,
	}, nil
}

// upstreamRootCAs 是 DoT/DoH/DoH3/DoQ 上游校验证书用的根证书池，nil 即系统根证书。
// 只有测试会改它，好让上游信任本地测试服务器的自签证书。
var upstreamRootCAs *x509.CertPool

func createUpStream(upConfig config.UpstreamConfig) (upstream.Upstream, error) {
	var sr = upstream.StaticResolver{}
	if upConfig.Config.ServerIP != nil {
		for _, ipa := range upConfig.Config.ServerIP {
			sr = append(sr, netip.MustParseAddr(ipa.String()))
		}
	}
	one, e := upstream.AddressToUpstream(upConfig.Url, &upstream.Options{
		Bootstrap: sr,
		Timeout:   upConfig.Config.Timeout,
		Logger:    upstreamLogger,
		RootCAs:   upstreamRootCAs,
	})
	return one, e
}
