package nftset

import (
	"context"
	"errors"
	"net"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type recordWriter struct {
	calls [][]string
	err   error
}

func (r *recordWriter) Add(_ context.Context, _ string, ips []net.IP, _ time.Duration) error {
	got := make([]string, 0, len(ips))
	for _, ip := range ips {
		got = append(got, ip.String())
	}
	r.calls = append(r.calls, got)
	return r.err
}

func newTestDedup(inner Writer, now *time.Time) *dedupWriter {
	d := NewDedupWriter(inner).(*dedupWriter)
	d.now = func() time.Time { return *now }
	return d
}

func TestDedupWriterSkipsWithinWindowAndRewritesAfter(t *testing.T) {
	now := time.Unix(1_000_000, 0)
	inner := &recordWriter{}
	d := newTestDedup(inner, &now)
	ip := []net.IP{net.ParseIP("10.0.0.1")}
	ctx := context.Background()

	_ = d.Add(ctx, "corp4", ip, time.Hour) // 窗口 = min(30m, 1m) = 1m
	now = now.Add(59 * time.Second)
	_ = d.Add(ctx, "corp4", ip, time.Hour)
	if len(inner.calls) != 1 {
		t.Fatalf("writes within window = %d, want 1", len(inner.calls))
	}
	now = now.Add(2 * time.Second)
	_ = d.Add(ctx, "corp4", ip, time.Hour)
	if len(inner.calls) != 2 {
		t.Fatalf("writes after window = %d, want 2 (firewall reload may have flushed the set)", len(inner.calls))
	}
	// 短 ttl：窗口取 ttl/2。
	_ = d.Add(ctx, "short", ip, 10*time.Second)
	now = now.Add(6 * time.Second)
	_ = d.Add(ctx, "short", ip, 10*time.Second)
	if len(inner.calls) != 4 {
		t.Fatalf("writes with 10s ttl after 6s = %d, want 4", len(inner.calls))
	}
}

func TestDedupWriterOnlyWritesNewIPsAndRetriesFailures(t *testing.T) {
	now := time.Unix(1_000_000, 0)
	inner := &recordWriter{}
	d := newTestDedup(inner, &now)
	ctx := context.Background()
	a, b := net.ParseIP("10.0.0.1"), net.ParseIP("10.0.0.2")

	_ = d.Add(ctx, "corp4", []net.IP{a}, time.Hour)
	_ = d.Add(ctx, "corp4", []net.IP{a, b}, time.Hour)
	if want := [][]string{{"10.0.0.1"}, {"10.0.0.2"}}; !reflect.DeepEqual(inner.calls, want) {
		t.Fatalf("calls = %v, want %v", inner.calls, want)
	}

	inner.err = errors.New("nft failed")
	c := []net.IP{net.ParseIP("10.0.0.3")}
	if err := d.Add(ctx, "corp4", c, time.Hour); err == nil {
		t.Fatal("Add error = nil, want inner failure")
	}
	inner.err = nil
	_ = d.Add(ctx, "corp4", c, time.Hour)
	if got := inner.calls[len(inner.calls)-1]; !reflect.DeepEqual(got, []string{"10.0.0.3"}) || len(inner.calls) != 4 {
		t.Fatalf("calls = %v, want failed IP retried", inner.calls)
	}
}

// 不同 nftset_ttl 的 resolver 写同一集合：短 timeout 的写入不能挡住长 timeout 的写入，
// 否则长 TTL 一侧缓存的应答会比集合条目活得久。永久条目则总能顶替。
func TestDedupWriterShortTimeoutDoesNotSuppressLongerOne(t *testing.T) {
	now := time.Unix(1_000_000, 0)
	inner := &recordWriter{}
	d := newTestDedup(inner, &now)
	ctx := context.Background()
	ip := []net.IP{net.ParseIP("10.1.2.3")}

	_ = d.Add(ctx, "corp4", ip, time.Minute)
	now = now.Add(5 * time.Second)
	_ = d.Add(ctx, "corp4", ip, time.Hour)
	if len(inner.calls) != 2 {
		t.Fatalf("writes = %d, want 2 (1h write must not be suppressed by a 1m entry)", len(inner.calls))
	}

	_ = d.Add(ctx, "perm", ip, 0)
	now = now.Add(5 * time.Second)
	_ = d.Add(ctx, "perm", ip, time.Hour)
	if len(inner.calls) != 3 {
		t.Fatalf("writes = %d, want 3 (permanent entry covers any timeout within the window)", len(inner.calls))
	}
}

type blockingWriter struct {
	mu      sync.Mutex
	calls   int
	entered chan struct{}
	release chan struct{}
	failOn  func(call int) error
}

func (b *blockingWriter) Add(_ context.Context, _ string, _ []net.IP, _ time.Duration) error {
	b.mu.Lock()
	b.calls++
	call := b.calls
	b.mu.Unlock()

	if b.entered != nil {
		select {
		case b.entered <- struct{}{}:
		default:
		}
	}
	if b.release != nil {
		<-b.release
	}
	if b.failOn != nil {
		return b.failOn(call)
	}
	return nil
}

func (b *blockingWriter) callCount() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.calls
}

func TestDedupWriterCoalescesConcurrentInflightWrites(t *testing.T) {
	now := time.Unix(1_000_000, 0)
	inner := &blockingWriter{
		entered: make(chan struct{}, 1),
		release: make(chan struct{}),
	}
	d := newTestDedup(inner, &now)
	ips := []net.IP{net.ParseIP("10.10.0.1")}

	const callers = 10
	var returned atomic.Int32
	errs := make(chan error, callers)
	var wg sync.WaitGroup
	for i := 0; i < callers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := d.Add(context.Background(), "corp4", ips, time.Hour)
			returned.Add(1)
			errs <- err
		}()
	}

	// Wait for the leader to enter inner.Add.
	<-inner.entered
	// Give waiters a moment to queue on the in-flight channel.
	time.Sleep(20 * time.Millisecond)

	if got := returned.Load(); got != 0 {
		t.Fatalf("%d caller(s) returned before inner.Add finished, want 0", got)
	}
	if got := inner.callCount(); got != 1 {
		t.Fatalf("inner.Add calls while in flight = %d, want 1", got)
	}

	close(inner.release)
	wg.Wait()
	close(errs)

	for err := range errs {
		if err != nil {
			t.Fatalf("unexpected Add error: %v", err)
		}
	}
	if got := inner.callCount(); got != 1 {
		t.Fatalf("total inner.Add calls = %d, want 1", got)
	}
}

func TestDedupWriterInflightFailureNotCachedAndRetriesCleanly(t *testing.T) {
	now := time.Unix(1_000_000, 0)
	entered1 := make(chan struct{}, 1)
	release1 := make(chan struct{})
	var calls atomic.Int32

	inner := &funcWriter{fn: func(_ context.Context, _ string, _ []net.IP, _ time.Duration) error {
		n := calls.Add(1)
		if n == 1 {
			entered1 <- struct{}{}
			<-release1
			return errors.New("nft transient error")
		}
		return nil
	}}
	d := newTestDedup(inner, &now)
	ips := []net.IP{net.ParseIP("10.10.0.2")}

	errCh := make(chan error, 2)
	// Leader (will fail on call 1)
	go func() {
		errCh <- d.Add(context.Background(), "corp4", ips, time.Hour)
	}()
	<-entered1

	// Waiter (waits on leader, then retries cleanly after leader fails)
	waiterErr := make(chan error, 1)
	go func() {
		waiterErr <- d.Add(context.Background(), "corp4", ips, time.Hour)
	}()
	time.Sleep(20 * time.Millisecond)

	close(release1)

	if err := <-errCh; err == nil {
		t.Fatal("leader error = nil, want transient error")
	}
	if err := <-waiterErr; err != nil {
		t.Fatalf("waiter retry error = %v, want nil", err)
	}
	if got := calls.Load(); got != 2 {
		t.Fatalf("inner.Add calls = %d, want 2 (1 failed + 1 retry)", got)
	}

	// Now the IP should be recorded in d.seen so a third call is skipped.
	if err := d.Add(context.Background(), "corp4", ips, time.Hour); err != nil {
		t.Fatalf("third Add error = %v, want nil", err)
	}
	if got := calls.Load(); got != 2 {
		t.Fatalf("inner.Add calls after cached write = %d, want 2", got)
	}
}

func TestDedupWriterWaitRespectsContextCancellation(t *testing.T) {
	now := time.Unix(1_000_000, 0)
	inner := &blockingWriter{
		entered: make(chan struct{}, 1),
		release: make(chan struct{}),
	}
	d := newTestDedup(inner, &now)
	ips := []net.IP{net.ParseIP("10.10.0.3")}

	leaderDone := make(chan error, 1)
	go func() {
		leaderDone <- d.Add(context.Background(), "corp4", ips, time.Hour)
	}()
	<-inner.entered

	ctx, cancel := context.WithCancel(context.Background())
	waiterDone := make(chan error, 1)
	go func() {
		waiterDone <- d.Add(ctx, "corp4", ips, time.Hour)
	}()
	time.Sleep(15 * time.Millisecond)
	cancel()

	select {
	case err := <-waiterDone:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("waiter error = %v, want context.Canceled", err)
		}
	case <-time.After(time.Second):
		t.Fatal("waiter did not unblock on ctx cancellation")
	}

	close(inner.release)
	if err := <-leaderDone; err != nil {
		t.Fatalf("leader error = %v, want nil", err)
	}
}

func TestDedupWriterUnrelatedKeysRunConcurrently(t *testing.T) {
	now := time.Unix(1_000_000, 0)
	enteredA := make(chan struct{}, 1)
	releaseA := make(chan struct{})
	inner := &funcWriter{fn: func(_ context.Context, _ string, ips []net.IP, _ time.Duration) error {
		if ips[0].String() == "10.10.0.10" {
			enteredA <- struct{}{}
			<-releaseA
		}
		return nil
	}}
	d := newTestDedup(inner, &now)

	doneA := make(chan error, 1)
	go func() {
		doneA <- d.Add(context.Background(), "corp4", []net.IP{net.ParseIP("10.10.0.10")}, time.Hour)
	}()
	<-enteredA

	doneB := make(chan error, 1)
	go func() {
		doneB <- d.Add(context.Background(), "corp4", []net.IP{net.ParseIP("10.10.0.11")}, time.Hour)
	}()

	select {
	case err := <-doneB:
		if err != nil {
			t.Fatalf("unrelated IP Add error = %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("unrelated IP blocked while another IP was in flight")
	}

	close(releaseA)
	if err := <-doneA; err != nil {
		t.Fatalf("first IP Add error = %v", err)
	}
}

type funcWriter struct {
	fn func(ctx context.Context, set string, ips []net.IP, ttl time.Duration) error
}

func (f *funcWriter) Add(ctx context.Context, set string, ips []net.IP, ttl time.Duration) error {
	return f.fn(ctx, set, ips, ttl)
}
