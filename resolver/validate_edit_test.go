package resolver

import (
	"dns-switchy/config"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestStrictValidateForEditAcceptsValid(t *testing.T) {
	dir := t.TempDir()
	hostsPath := filepath.Join(dir, "hosts")
	if err := os.WriteFile(hostsPath, []byte("127.0.0.1 localhost\n"), 0600); err != nil {
		t.Fatalf("write hosts file fail: %v", err)
	}

	err := StrictValidateForEdit(&config.SwitchyConfig{
		BasePath: dir,
		Resolvers: []config.ResolverConfig{
			&config.FilterConfig{QueryType: []string{"A"}},
			&config.MockConfig{Answer: "1.1.1.1"},
			&config.FileConfig{
				Location:        "hosts",
				RefreshInterval: time.Hour,
				FileType:        "host",
			},
			&config.FileConfig{Location: "system", FileType: "host"},
			&config.ForwardConfig{
				Name:           "ok-forward",
				UpstreamConfig: config.UpstreamConfig{Url: "127.0.0.1:53"},
			},
			&config.ForwardConfig{
				Name: "ok-group",
				Upstreams: []config.UpstreamConfig{
					{Url: "1.1.1.1:53"},
					{Url: "https://dns.google/dns-query"},
				},
			},
			&config.PreloaderConfig{
				ForwardConfig: config.ForwardConfig{
					Name:           "ok-preloader",
					TTL:            time.Hour,
					UpstreamConfig: config.UpstreamConfig{Url: "tls://1.1.1.1"},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("StrictValidateForEdit() error = %v, want nil", err)
	}
}

func TestStrictValidateForEditRejectsMissingFileLocation(t *testing.T) {
	dir := t.TempDir()
	err := StrictValidateForEdit(&config.SwitchyConfig{
		BasePath: dir,
		Resolvers: []config.ResolverConfig{
			&config.FileConfig{
				Location:        "does-not-exist",
				RefreshInterval: time.Hour,
				FileType:        "host",
			},
		},
	})
	if err == nil {
		t.Fatal("StrictValidateForEdit() error = nil, want failure on missing file location")
	}
	if !strings.Contains(err.Error(), "not accessible") {
		t.Fatalf("StrictValidateForEdit() error = %v, want substring %q", err, "not accessible")
	}
}

func TestStrictValidateForEditRejectsBadUpstreamURL(t *testing.T) {
	err := StrictValidateForEdit(&config.SwitchyConfig{
		Resolvers: []config.ResolverConfig{
			&config.ForwardConfig{
				Name:           "bad-forward",
				UpstreamConfig: config.UpstreamConfig{Url: "ht!tp://%%%not-a-url"},
			},
		},
	})
	if err == nil {
		t.Fatal("StrictValidateForEdit() error = nil, want failure on bad upstream URL")
	}
	if !strings.Contains(err.Error(), "invalid") {
		t.Fatalf("StrictValidateForEdit() error = %v, want substring %q", err, "invalid")
	}
}

func TestStrictValidateForEditRejectsForwardWithNoUpstream(t *testing.T) {
	err := StrictValidateForEdit(&config.SwitchyConfig{
		Resolvers: []config.ResolverConfig{
			&config.ForwardConfig{Name: "empty-forward"},
		},
	})
	if err == nil {
		t.Fatal("StrictValidateForEdit() error = nil, want failure on forward with no upstream")
	}
	if !strings.Contains(err.Error(), "no upstream") {
		t.Fatalf("StrictValidateForEdit() error = %v, want substring %q", err, "no upstream")
	}
}

func TestStrictValidateForEditFileConfinement(t *testing.T) {
	parent := t.TempDir()
	confDir := filepath.Join(parent, "conf")
	outsideDir := filepath.Join(parent, "outside")
	if err := os.MkdirAll(filepath.Join(confDir, "subdir"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(outsideDir, 0o755); err != nil {
		t.Fatal(err)
	}

	outsideFile := filepath.Join(outsideDir, "hosts-canary.txt")
	if err := os.WriteFile(outsideFile, []byte("10.88.88.1 canary.example\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outsideFile, filepath.Join(confDir, "escape.txt")); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		if err := syscall.Mkfifo(filepath.Join(confDir, "pipe.fifo"), 0o600); err != nil {
			t.Fatalf("mkfifo: %v", err)
		}
	}

	validate := func(loc, fileType string) error {
		return StrictValidateForEdit(&config.SwitchyConfig{
			BasePath: confDir,
			Resolvers: []config.ResolverConfig{
				&config.FileConfig{
					Location:        loc,
					RefreshInterval: time.Minute,
					FileType:        fileType,
				},
			},
		})
	}

	// Uniform error for existing vs non-existing outside paths (no existence oracle).
	errExisting := validate(outsideFile, "host")
	errMissing := validate(filepath.Join(outsideDir, "does-not-exist.txt"), "host")
	if !errors.Is(errExisting, config.ErrPathOutsideRoot) || !errors.Is(errMissing, config.ErrPathOutsideRoot) {
		t.Fatalf("expected ErrPathOutsideRoot for both, got existing=%v missing=%v", errExisting, errMissing)
	}
	if strings.Contains(errExisting.Error(), "no such file") || strings.Contains(errMissing.Error(), "no such file") {
		t.Fatalf("confinement error leaked OS ENOENT: existing=%v missing=%v", errExisting, errMissing)
	}

	if err := validate("../outside/hosts-canary.txt", "host"); !errors.Is(err, config.ErrPathOutsideRoot) {
		t.Fatalf("parent traversal err = %v, want ErrPathOutsideRoot", err)
	}
	if err := validate("escape.txt", "host"); !errors.Is(err, config.ErrPathOutsideRoot) {
		t.Fatalf("symlink escape err = %v, want ErrPathOutsideRoot", err)
	}
	if err := validate("subdir", "host"); !errors.Is(err, config.ErrNotRegularFile) {
		t.Fatalf("directory err = %v, want ErrNotRegularFile", err)
	}
	if runtime.GOOS != "windows" {
		if err := validate("pipe.fifo", "host"); !errors.Is(err, config.ErrNotRegularFile) {
			t.Fatalf("fifo err = %v, want ErrNotRegularFile", err)
		}
	}
	if err := validate("system", "host"); err != nil {
		t.Fatalf("system host alias err = %v, want nil", err)
	}
	if err := validate("system", "lease"); err == nil {
		t.Fatal("system lease location should be treated as a confined file, not OS hosts alias")
	}
}
