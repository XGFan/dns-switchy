package resolver

import (
	"dns-switchy/config"
	"errors"
	"fmt"
	"github.com/miekg/dns"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
	"testing"
	"time"
)

func newFileResolverForCloseTest(t *testing.T) *FileResolver {
	t.Helper()
	dir := t.TempDir()
	hostsFile := filepath.Join(dir, "hosts")
	if err := os.WriteFile(hostsFile, []byte("127.0.0.1 localhost\n"), 0600); err != nil {
		t.Fatalf("write hosts file fail: %v", err)
	}
	origBase := config.BasePath
	config.BasePath = dir
	t.Cleanup(func() { config.BasePath = origBase })
	resolver, err := NewFile(&config.FileConfig{
		Location:        "hosts",
		RefreshInterval: time.Hour,
		FileType:        "host",
	})
	if err != nil {
		t.Fatalf("NewFile fail: %v", err)
	}
	return resolver
}

func waitForResolverTest(t *testing.T, done <-chan struct{}, message string) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal(message)
	}
}

func writeFileResolverTestContent(t *testing.T, path string, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatalf("write resolver content fail: %v", err)
	}
}

func TestFileResolverConcurrentRefreshAndLookup(t *testing.T) {
	dir := t.TempDir()
	hostsFile := filepath.Join(dir, "hosts")
	const domain = "dynamic.example.com"
	const ip1 = "127.0.0.1"
	const ip2 = "127.0.0.2"
	writeFileResolverTestContent(t, hostsFile, ip1+" "+domain+"\n")

	resolver := &FileResolver{
		basePath:   dir,
		location:   "hosts",
		inConfig:   make(QueryMap),
		fileParser: Hosts{},
	}
	resolver.update()

	msg := &dns.Msg{Question: []dns.Question{{Name: dns.Fqdn(domain), Qtype: dns.TypeA, Qclass: dns.ClassINET}}}
	start := make(chan struct{})
	var wg sync.WaitGroup
	lookupErr := make(chan error, 1)
	reportErr := func(err error) {
		select {
		case lookupErr <- err:
		default:
		}
	}

	writer := func() {
		defer wg.Done()
		<-start
		for i := 0; i < 200; i++ {
			if i%2 == 0 {
				writeFileResolverTestContent(t, hostsFile, ip1+" "+domain+"\n")
			} else {
				writeFileResolverTestContent(t, hostsFile, ip2+" "+domain+"\n")
			}
			resolver.update()
			time.Sleep(time.Millisecond)
		}
	}

	reader := func() {
		defer wg.Done()
		<-start
		for i := 0; i < 500; i++ {
			if !resolver.Accept(msg) {
				reportErr(fmt.Errorf("Accept() returned false during concurrent refresh"))
				return
			}
			resp, err := resolver.Resolve(msg)
			if err != nil {
				reportErr(err)
				return
			}
			if len(resp.Answer) != 1 {
				reportErr(fmt.Errorf("Resolve() answer count = %d, want 1", len(resp.Answer)))
				return
			}
			answer, ok := resp.Answer[0].(*dns.A)
			if !ok {
				reportErr(fmt.Errorf("Resolve() answer type = %T, want *dns.A", resp.Answer[0]))
				return
			}
			ip := answer.A.String()
			if ip != ip1 && ip != ip2 {
				reportErr(fmt.Errorf("Resolve() answer IP = %s, want %s or %s", ip, ip1, ip2))
				return
			}
		}
	}

	wg.Add(1)
	go writer()
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go reader()
	}

	close(start)
	wg.Wait()

	select {
	case err := <-lookupErr:
		t.Fatalf("concurrent lookup failed: %v", err)
	default:
	}

	writeFileResolverTestContent(t, hostsFile, ip2+" "+domain+"\n")
	resolver.update()
	resp, err := resolver.Resolve(msg)
	if err != nil {
		t.Fatalf("Resolve fail after refresh: %v", err)
	}
	if got := resp.Answer[0].(*dns.A).A.String(); got != ip2 {
		t.Fatalf("Resolve() = %s, want %s", got, ip2)
	}
}

func TestFileResolverCloseStopsWorker(t *testing.T) {
	resolver := newFileResolverForCloseTest(t)

	closeDone := make(chan struct{})
	go func() {
		resolver.Close()
		close(closeDone)
	}()

	waitForResolverTest(t, closeDone, "FileResolver.Close blocked")
	waitForResolverTest(t, resolver.done, "FileResolver worker did not exit")

	secondCloseDone := make(chan struct{})
	go func() {
		resolver.Close()
		close(secondCloseDone)
	}()

	waitForResolverTest(t, secondCloseDone, "second FileResolver.Close blocked")
}

func TestFileResolverCloseRepeatedCreateCycles(t *testing.T) {
	for i := 0; i < 10; i++ {
		resolver := newFileResolverForCloseTest(t)

		closeDone := make(chan struct{})
		go func() {
			resolver.Close()
			close(closeDone)
		}()

		waitForResolverTest(t, closeDone, "FileResolver.Close blocked during repeated create/close cycle")
	}
}

func TestFileResolverConfinement(t *testing.T) {
	parent := t.TempDir()
	confDir := filepath.Join(parent, "conf")
	outsideDir := filepath.Join(parent, "outside")
	if err := os.MkdirAll(filepath.Join(confDir, "subdir"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(outsideDir, 0o755); err != nil {
		t.Fatal(err)
	}

	outsideHosts := filepath.Join(outsideDir, "hosts.txt")
	if err := os.WriteFile(outsideHosts, []byte("10.99.99.1 canary.example\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outsideHosts, filepath.Join(confDir, "escape-hosts.txt")); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		if err := syscall.Mkfifo(filepath.Join(confDir, "pipe.fifo"), 0o600); err != nil {
			t.Fatalf("mkfifo: %v", err)
		}
	}

	cases := []struct {
		name     string
		location string
		wantErr  error
	}{
		{"absolute path", outsideHosts, config.ErrPathOutsideRoot},
		{"parent traversal", "../outside/hosts.txt", config.ErrPathOutsideRoot},
		{"symlink escaping root", "escape-hosts.txt", config.ErrPathOutsideRoot},
		{"directory non-regular", "subdir", config.ErrNotRegularFile},
	}
	if runtime.GOOS != "windows" {
		cases = append(cases, struct {
			name     string
			location string
			wantErr  error
		}{"fifo non-regular", "pipe.fifo", config.ErrNotRegularFile})
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r, err := newFileWithBasePath(&config.FileConfig{
				Location:        tc.location,
				RefreshInterval: time.Hour,
				FileType:        "host",
			}, confDir)
			if r != nil {
				r.Close()
			}
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("newFileWithBasePath(%q) err = %v, want %v", tc.location, err, tc.wantErr)
			}
		})
	}

	t.Run("system alias allowed for host fileType", func(t *testing.T) {
		r, err := newFileWithBasePath(&config.FileConfig{
			Location:        "system",
			RefreshInterval: time.Hour,
			FileType:        "host",
		}, confDir)
		if err != nil {
			t.Fatalf("newFileWithBasePath(system) err = %v, want nil", err)
		}
		defer r.Close()
		if !r.isSystem {
			t.Fatal("expected isSystem=true for host location: system")
		}
	})

	t.Run("update refuses post-startup symlink escape", func(t *testing.T) {
		inRootHosts := filepath.Join(confDir, "local.hosts")
		if err := os.WriteFile(inRootHosts, []byte("10.1.1.1 safe.example\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		r, err := newFileWithBasePath(&config.FileConfig{
			Location:        "local.hosts",
			RefreshInterval: time.Hour,
			FileType:        "host",
		}, confDir)
		if err != nil {
			t.Fatalf("newFileWithBasePath(local.hosts) err = %v", err)
		}
		defer r.Close()

		// Swap local.hosts with a symlink pointing outside confDir.
		if err := os.Remove(inRootHosts); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outsideHosts, inRootHosts); err != nil {
			t.Fatal(err)
		}
		r.update()

		msg := &dns.Msg{Question: []dns.Question{{Name: dns.Fqdn("canary.example"), Qtype: dns.TypeA, Qclass: dns.ClassINET}}}
		if r.Accept(msg) {
			t.Fatal("FileResolver.update() followed symlink outside config directory")
		}
	})
}
