package resolver

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/miekg/dns"
)

type testForwardErrUpstream struct {
	err error
}

func (up testForwardErrUpstream) Exchange(context.Context, *dns.Msg) (*dns.Msg, error) {
	return nil, up.err
}

func (up testForwardErrUpstream) Address() string {
	return "test-forward-error"
}

func (up testForwardErrUpstream) Close() error {
	return nil
}

type testForwardSuccessUpstream struct {
}

func (testForwardSuccessUpstream) Exchange(_ context.Context, msg *dns.Msg) (*dns.Msg, error) {
	resp := new(dns.Msg)
	resp.SetReply(msg)
	return resp, nil
}

func (testForwardSuccessUpstream) Address() string {
	return "test-forward-success"
}

func (testForwardSuccessUpstream) Close() error {
	return nil
}

type testForwardProbeUpstream struct {
	entered  chan *dns.Msg
	release  chan struct{}
	observed chan string
}

func (up *testForwardProbeUpstream) Exchange(_ context.Context, msg *dns.Msg) (*dns.Msg, error) {
	up.entered <- msg
	<-up.release
	up.observed <- msg.Question[0].Name

	resp := new(dns.Msg)
	resp.SetReply(msg)
	return resp, nil
}

func (*testForwardProbeUpstream) Address() string {
	return "test-forward-probe"
}

func (*testForwardProbeUpstream) Close() error {
	return nil
}

func newForwardTestMsg(name string) *dns.Msg {
	msg := new(dns.Msg)
	msg.SetQuestion(dns.Fqdn(name), dns.TypeA)
	return msg
}

func waitForForwardStat(t *testing.T, stat *ForwardStat, wantAlive bool, wantFailCount int, wantSuccessCount int) {
	t.Helper()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		alive, failCount, successCount := stat.snapshot()
		if alive == wantAlive && failCount == wantFailCount && successCount == wantSuccessCount {
			return
		}
		time.Sleep(time.Millisecond)
	}

	alive, failCount, successCount := stat.snapshot()
	t.Fatalf("ForwardStat = {alive:%v failCount:%d successCount:%d}, want {alive:%v failCount:%d successCount:%d}", alive, failCount, successCount, wantAlive, wantFailCount, wantSuccessCount)
}

func runConcurrentForwardStatUpdates(stat *ForwardStat, workers int, err error) int {
	start := make(chan struct{})
	changed := make(chan struct{}, workers)
	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			if statusChanged, _ := stat.checkStatus(err); statusChanged {
				changed <- struct{}{}
			}
		}()
	}

	close(start)
	wg.Wait()
	close(changed)

	count := 0
	for range changed {
		count++
	}
	return count
}

func TestForwardStatResolveMarksDeadAfterFiveFailures(t *testing.T) {
	forward := &Forward{
		Name:     "test-forward-dead-threshold",
		Upstream: testForwardErrUpstream{err: errors.New("boom")},
		stat:     ForwardStat{alive: true},
	}

	for i := 1; i <= 4; i++ {
		resp, err := forward.Resolve(newForwardTestMsg("example.com"))
		if err == nil {
			t.Fatal("Resolve() error = nil, want upstream error")
		}
		if resp != nil {
			t.Fatalf("Resolve() resp = %v, want nil", resp)
		}

		alive, failCount, successCount := forward.stat.snapshot()
		if !alive {
			t.Fatalf("after %d failures alive = false, want true", i)
		}
		if failCount != i {
			t.Fatalf("after %d failures failCount = %d, want %d", i, failCount, i)
		}
		if successCount != 0 {
			t.Fatalf("after %d failures successCount = %d, want 0", i, successCount)
		}
	}

	resp, err := forward.Resolve(newForwardTestMsg("example.com"))
	if err == nil {
		t.Fatal("Resolve() error = nil, want upstream error")
	}
	if resp != nil {
		t.Fatalf("Resolve() resp = %v, want nil", resp)
	}

	alive, failCount, successCount := forward.stat.snapshot()
	if alive {
		t.Fatal("alive = true after 5 failures, want false")
	}
	if failCount != 0 {
		t.Fatalf("failCount = %d after death transition, want 0", failCount)
	}
	if successCount != 0 {
		t.Fatalf("successCount = %d after death transition, want 0", successCount)
	}
}

func TestForwardStatDeadProbeMarksAliveAfterFiveSuccesses(t *testing.T) {
	forward := &Forward{
		Name:     "test-forward-alive-threshold",
		Upstream: testForwardSuccessUpstream{},
		stat:     ForwardStat{alive: false},
	}

	for i := 1; i <= 4; i++ {
		resp, err := forward.Resolve(newForwardTestMsg("example.com"))
		if err == nil {
			t.Fatal("Resolve() error = nil on dead path, want skip error")
		}
		if resp != nil {
			t.Fatalf("Resolve() resp = %v, want nil on dead path", resp)
		}
		waitForForwardStat(t, &forward.stat, false, 0, i)
	}

	resp, err := forward.Resolve(newForwardTestMsg("example.com"))
	if err == nil {
		t.Fatal("Resolve() error = nil on dead path, want skip error")
	}
	if resp != nil {
		t.Fatalf("Resolve() resp = %v, want nil on dead path", resp)
	}
	waitForForwardStat(t, &forward.stat, true, 0, 0)
}

func TestForwardStatDeadProbeUsesCopiedMessage(t *testing.T) {
	upstream := &testForwardProbeUpstream{
		entered:  make(chan *dns.Msg, 1),
		release:  make(chan struct{}),
		observed: make(chan string, 1),
	}
	forward := &Forward{
		Name:     "test-forward-probe-copy",
		Upstream: upstream,
		stat:     ForwardStat{alive: false},
	}
	msg := newForwardTestMsg("example.com")

	resp, err := forward.Resolve(msg)
	if err == nil {
		t.Fatal("Resolve() error = nil on dead path, want skip error")
	}
	if resp != nil {
		t.Fatalf("Resolve() resp = %v, want nil on dead path", resp)
	}

	probeMsg := <-upstream.entered
	msg.Question[0].Name = "mutated.example."
	close(upstream.release)

	seenName := <-upstream.observed
	if probeMsg == msg {
		t.Fatal("dead-path probe received caller-owned message pointer, want copied message")
	}
	if seenName != "example.com." {
		t.Fatalf("dead-path probe question = %q, want %q", seenName, "example.com.")
	}
}

func TestForwardStatConcurrentTransitions(t *testing.T) {
	stat := &ForwardStat{alive: true}

	changedCount := runConcurrentForwardStatUpdates(stat, 10, errors.New("boom"))
	if changedCount != 1 {
		t.Fatalf("failure transition count = %d, want 1", changedCount)
	}
	if alive, failCount, successCount := stat.snapshot(); alive || failCount != 0 || successCount != 0 {
		t.Fatalf("after concurrent failures ForwardStat = {alive:%v failCount:%d successCount:%d}, want {alive:false failCount:0 successCount:0}", alive, failCount, successCount)
	}

	changedCount = runConcurrentForwardStatUpdates(stat, 10, nil)
	if changedCount != 1 {
		t.Fatalf("recovery transition count = %d, want 1", changedCount)
	}
	if alive, failCount, successCount := stat.snapshot(); !alive || failCount != 0 || successCount != 0 {
		t.Fatalf("after concurrent successes ForwardStat = {alive:%v failCount:%d successCount:%d}, want {alive:true failCount:0 successCount:0}", alive, failCount, successCount)
	}
}

// byNameUpstream fails queries for names in fail and answers the rest.
type byNameUpstream struct{ fail map[string]bool }

func (u byNameUpstream) Exchange(_ context.Context, msg *dns.Msg) (*dns.Msg, error) {
	if u.fail[msg.Question[0].Name] {
		return nil, errors.New("i/o timeout")
	}
	resp := new(dns.Msg)
	resp.SetReply(msg)
	return resp, nil
}
func (byNameUpstream) Address() string { return "by-name" }
func (byNameUpstream) Close() error    { return nil }

// 线上场景：dnsmasq 上几条 dns-sd / 公网 ip6.arpa 反查持续超时，曾因「连续 5 次失败」被判死，
// 期间 *.lan 全部 SERVFAIL。其他名字近期还在成功，就不能判死；失败仍带出上游原因。
func TestForwardStatDoesNotTripWhileOtherNamesSucceed(t *testing.T) {
	bad := "1.0.0.0.ip6.arpa."
	now := time.Unix(1_000_000, 0)
	forward := &Forward{
		Name:        "dnsmasq",
		Upstream:    byNameUpstream{fail: map[string]bool{bad: true}},
		stat:        ForwardStat{alive: true, now: func() time.Time { return now }},
		breakOnFail: true,
	}
	query := func(name string) (*dns.Msg, error) {
		msg := new(dns.Msg)
		msg.SetQuestion(name, dns.TypePTR)
		return forward.Resolve(msg)
	}
	if _, err := query("host.lan."); err != nil {
		t.Fatalf("good name: %v", err)
	}
	now = now.Add(5 * time.Second)
	for i := 0; i < 10; i++ { // 一批同时超时的失败
		_, err := query(bad)
		if !errors.Is(err, BreakError) || !strings.Contains(err.Error(), "i/o timeout") {
			t.Fatalf("failure %d: err = %v, want BreakError with upstream cause", i, err)
		}
	}
	if !forward.Alive() {
		t.Fatal("forward marked dead although another name succeeded 5s ago")
	}
	if resp, err := query("host.lan."); err != nil || resp == nil {
		t.Fatalf("good name after failures: resp=%v err=%v, want answer", resp, err)
	}
}

// 上游整体不可达（30 秒内没有任何成功）照样判死：之后的查询立即失败，不再每次等满超时。
func TestForwardStatTripsWhenNoSuccessWithinWindow(t *testing.T) {
	now := time.Unix(1_000_000, 0)
	up := &countingUpstream{answer: true}
	forward := &Forward{
		Name:        "ric",
		Upstream:    up,
		stat:        ForwardStat{alive: true, now: func() time.Time { return now }},
		breakOnFail: true,
	}
	if _, err := forward.Resolve(newForwardTestMsg("corp.example")); err != nil {
		t.Fatalf("initial success: %v", err)
	}
	forward.Upstream = testForwardErrUpstream{err: errors.New("i/o timeout")}
	now = now.Add(deadAfterNoSuccess)
	for i := 0; i < 5; i++ {
		_, _ = forward.Resolve(newForwardTestMsg("corp.example"))
	}
	if forward.Alive() {
		t.Fatal("forward still alive after 5 failures and no success for the whole window")
	}
	_, err := forward.Resolve(newForwardTestMsg("corp.example"))
	if !errors.Is(err, BreakError) || !strings.Contains(err.Error(), "is dead") {
		t.Fatalf("err while dead = %v, want fast BreakError naming the dead forward", err)
	}
}

func TestUpstreamLoggerDropsOnlyExchangeResult(t *testing.T) {
	var buf bytes.Buffer
	l := slog.New(dropMsgHandler{Handler: slog.NewTextHandler(&buf, nil), msg: "response received"})
	l.Error("response received", "addr", "127.0.0.1:1053")
	if buf.Len() != 0 {
		t.Fatalf("per-exchange log not dropped: %s", buf.String())
	}
	l.With("k", "v").Warn("bootstrap failed")
	if !strings.Contains(buf.String(), "bootstrap failed") || !strings.Contains(buf.String(), "k=v") {
		t.Fatalf("other logs must pass through, got %q", buf.String())
	}
}

type controlledProbeUpstream struct {
	entered     chan struct{}
	release     chan error
	honorCtx    bool
	calls       atomic.Int32
	inFlight    atomic.Int32
	maxInFlight atomic.Int32
	closed      atomic.Int32
	badClose    atomic.Int32
	ctxCanceled atomic.Int32
}

func (u *controlledProbeUpstream) Exchange(ctx context.Context, msg *dns.Msg) (*dns.Msg, error) {
	u.calls.Add(1)
	cur := u.inFlight.Add(1)
	for {
		prev := u.maxInFlight.Load()
		if cur <= prev || u.maxInFlight.CompareAndSwap(prev, cur) {
			break
		}
	}
	defer u.inFlight.Add(-1)

	select {
	case u.entered <- struct{}{}:
	default:
	}

	var err error
	if u.honorCtx {
		select {
		case err = <-u.release:
		case <-ctx.Done():
			u.ctxCanceled.Store(1)
			return nil, ctx.Err()
		}
	} else {
		err = <-u.release
	}
	if err != nil {
		return nil, err
	}
	resp := new(dns.Msg)
	resp.SetReply(msg)
	return resp, nil
}

func (*controlledProbeUpstream) Address() string { return "controlled-probe" }

func (u *controlledProbeUpstream) Close() error {
	if u.inFlight.Load() > 0 {
		u.badClose.Store(1)
	}
	u.closed.Store(1)
	return nil
}

func waitForProbeIdle(t *testing.T, stat *ForwardStat) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		stat.mu.Lock()
		probing := stat.probing
		stat.mu.Unlock()
		if !probing {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("ForwardStat.probing stayed true after probe completed")
}

func TestForwardDeadProbeBoundedAndCooldown(t *testing.T) {
	var clockMu sync.Mutex
	now := time.Unix(1_000_000, 0)
	readNow := func() time.Time {
		clockMu.Lock()
		defer clockMu.Unlock()
		return now
	}
	advance := func(d time.Duration) {
		clockMu.Lock()
		now = now.Add(d)
		clockMu.Unlock()
	}

	up := &controlledProbeUpstream{
		entered:  make(chan struct{}, 16),
		release:  make(chan error),
		honorCtx: true,
	}
	forward := &Forward{
		Name:     "test-forward-probe-bounded",
		Upstream: up,
		stat:     ForwardStat{alive: false, now: readNow},
	}
	defer forward.Close()

	// A burst of concurrent dead-path queries must spawn at most one probe goroutine.
	const burst = 100
	start := make(chan struct{})
	var wg sync.WaitGroup
	errCh := make(chan error, burst)
	for i := 0; i < burst; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			resp, err := forward.Resolve(newForwardTestMsg("example.com"))
			if resp != nil {
				errCh <- errors.New("expected nil response on dead path")
				return
			}
			if err == nil {
				errCh <- errors.New("expected skip error on dead path")
				return
			}
		}()
	}
	close(start)
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatal(err)
	}

	select {
	case <-up.entered:
	case <-time.After(2 * time.Second):
		t.Fatal("expected first dead-path probe to start")
	}
	if got := up.calls.Load(); got != 1 {
		t.Fatalf("probe calls during burst = %d, want 1", got)
	}
	if got := up.maxInFlight.Load(); got != 1 {
		t.Fatalf("max in-flight probes = %d, want 1", got)
	}

	// Failing the probe triggers the post-failure cooldown.
	up.release <- errors.New("dial timeout")
	waitForProbeIdle(t, &forward.stat)

	_, _ = forward.Resolve(newForwardTestMsg("example.com"))
	if got := up.calls.Load(); got != 1 {
		t.Fatalf("probe calls immediately after failure = %d, want 1 (cooldown active)", got)
	}

	advance(deadProbeCooldown - time.Millisecond)
	_, _ = forward.Resolve(newForwardTestMsg("example.com"))
	if got := up.calls.Load(); got != 1 {
		t.Fatalf("probe calls before cooldown elapsed = %d, want 1", got)
	}

	// Once cooldown elapses, the next dead-path query launches a new probe.
	advance(time.Millisecond)
	_, _ = forward.Resolve(newForwardTestMsg("example.com"))
	select {
	case <-up.entered:
	case <-time.After(2 * time.Second):
		t.Fatal("expected probe after cooldown elapsed")
	}
	if got := up.calls.Load(); got != 2 {
		t.Fatalf("probe calls after cooldown = %d, want 2", got)
	}

	// Successful probes do not trigger cooldown, so 5 consecutive successes recover without advancing the clock.
	up.release <- nil
	waitForForwardStat(t, &forward.stat, false, 0, 1)

	for i := 2; i <= 5; i++ {
		_, _ = forward.Resolve(newForwardTestMsg("example.com"))
		select {
		case <-up.entered:
		case <-time.After(2 * time.Second):
			t.Fatalf("expected recovery probe %d to start immediately", i)
		}
		up.release <- nil
		if i < 5 {
			waitForForwardStat(t, &forward.stat, false, 0, i)
		} else {
			waitForForwardStat(t, &forward.stat, true, 0, 0)
		}
	}
}

func TestForwardCloseCancelsAndDrainsDeadProbe(t *testing.T) {
	t.Run("cancels_probe_ctx_and_blocks_new_probes", func(t *testing.T) {
		up := &controlledProbeUpstream{
			entered:  make(chan struct{}, 4),
			release:  make(chan error),
			honorCtx: true,
		}
		forward := &Forward{
			Name:     "test-forward-close-cancel",
			Upstream: up,
			stat:     ForwardStat{alive: false},
		}

		_, err := forward.Resolve(newForwardTestMsg("example.com"))
		if err == nil {
			t.Fatal("Resolve() error = nil on dead path, want skip error")
		}
		select {
		case <-up.entered:
		case <-time.After(2 * time.Second):
			t.Fatal("probe did not enter Exchange")
		}

		forward.Close()

		if up.ctxCanceled.Load() != 1 {
			t.Fatal("Forward.Close() did not cancel in-flight probe context")
		}
		if up.badClose.Load() != 0 {
			t.Fatal("Upstream.Close() ran while probe Exchange was still in flight")
		}
		if up.closed.Load() != 1 {
			t.Fatal("Upstream.Close() was not called")
		}

		// Post-close dead-path queries must not launch new probes.
		_, _ = forward.Resolve(newForwardTestMsg("example.com"))
		if got := up.calls.Load(); got != 1 {
			t.Fatalf("probe calls after Close = %d, want 1", got)
		}
	})

	t.Run("waits_for_in_flight_probe_before_closing_upstream", func(t *testing.T) {
		up := &controlledProbeUpstream{
			entered:  make(chan struct{}, 4),
			release:  make(chan error),
			honorCtx: false,
		}
		forward := &Forward{
			Name:     "test-forward-close-drain",
			Upstream: up,
			stat:     ForwardStat{alive: false},
		}

		_, _ = forward.Resolve(newForwardTestMsg("example.com"))
		select {
		case <-up.entered:
		case <-time.After(2 * time.Second):
			t.Fatal("probe did not enter Exchange")
		}

		closeDone := make(chan struct{})
		go func() {
			forward.Close()
			close(closeDone)
		}()

		select {
		case <-closeDone:
			t.Fatal("Forward.Close() returned before in-flight probe exited")
		case <-time.After(50 * time.Millisecond):
		}
		if up.closed.Load() != 0 {
			t.Fatal("Upstream.Close() called while probe was still blocked")
		}

		up.release <- errors.New("probe done")
		select {
		case <-closeDone:
		case <-time.After(2 * time.Second):
			t.Fatal("Forward.Close() did not return after probe finished")
		}
		if up.badClose.Load() != 0 {
			t.Fatal("Upstream.Close() ran while probe Exchange was still in flight")
		}
		if up.closed.Load() != 1 {
			t.Fatal("Upstream.Close() was not called")
		}
	})

	t.Run("concurrent_resolve_and_close_no_race", func(t *testing.T) {
		for iter := 0; iter < 20; iter++ {
			up := &controlledProbeUpstream{
				entered:  make(chan struct{}, 4),
				release:  make(chan error),
				honorCtx: true,
			}
			forward := &Forward{
				Name:     "test-forward-close-race",
				Upstream: up,
				stat:     ForwardStat{alive: false},
			}

			start := make(chan struct{})
			var wg sync.WaitGroup
			for i := 0; i < 16; i++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					<-start
					_, _ = forward.Resolve(newForwardTestMsg("example.com"))
				}()
			}
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				forward.Close()
			}()
			close(start)
			wg.Wait()

			if up.badClose.Load() != 0 {
				t.Fatalf("iter %d: Upstream.Close() ran while probe Exchange was still in flight", iter)
			}
			if up.closed.Load() != 1 {
				t.Fatalf("iter %d: Upstream.Close() was not called", iter)
			}
		}
	})
}

func BenchmarkDeadUpstreamResolve(b *testing.B) {
	forward := &Forward{
		Name:     "bench-dead-forward",
		Upstream: testForwardErrUpstream{err: errors.New("boom")},
		stat:     ForwardStat{alive: false},
	}
	defer forward.Close()

	msg := newForwardTestMsg("example.com")
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = forward.Resolve(msg)
	}
}
