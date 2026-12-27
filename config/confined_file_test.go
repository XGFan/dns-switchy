package config

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
)

func TestValidateConfinedRelPath(t *testing.T) {
	tests := []struct {
		name    string
		target  string
		want    string
		wantErr error
	}{
		{name: "simple file", target: "rules.txt", want: "rules.txt"},
		{name: "nested file", target: "rules/corp.txt", want: filepath.Join("rules", "corp.txt")},
		{name: "dot slash prefix", target: "./rules/corp.txt", want: filepath.Join("rules", "corp.txt")},
		{name: "internal dotdot stays local", target: "a/b/../c.txt", want: filepath.Join("a", "c.txt")},
		{name: "trimmed spaces", target: "  rules/corp.txt  ", want: filepath.Join("rules", "corp.txt")},
		{name: "empty", target: "   ", wantErr: errors.New("empty")},
		{name: "dot only", target: ".", wantErr: ErrPathOutsideRoot},
		{name: "dot slash only", target: "./", wantErr: ErrPathOutsideRoot},
		{name: "parent dir", target: "..", wantErr: ErrPathOutsideRoot},
		{name: "parent traversal", target: "../outside/secret.txt", wantErr: ErrPathOutsideRoot},
		{name: "nested escape", target: "a/../../outside.txt", wantErr: ErrPathOutsideRoot},
		{name: "unix absolute path", target: "/etc/passwd", wantErr: ErrPathOutsideRoot},
		{name: "backslash leading", target: `\etc\passwd`, wantErr: ErrPathOutsideRoot},
		{name: "nul byte", target: "rules\x00.txt", wantErr: ErrPathOutsideRoot},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ValidateConfinedRelPath(tt.target)
			if tt.wantErr != nil {
				if err == nil {
					t.Fatalf("ValidateConfinedRelPath(%q) = %q, nil; want error", tt.target, got)
				}
				if errors.Is(tt.wantErr, ErrPathOutsideRoot) && !errors.Is(err, ErrPathOutsideRoot) {
					t.Fatalf("ValidateConfinedRelPath(%q) err = %v, want ErrPathOutsideRoot", tt.target, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("ValidateConfinedRelPath(%q) unexpected err = %v", tt.target, err)
			}
			if got != tt.want {
				t.Fatalf("ValidateConfinedRelPath(%q) = %q, want %q", tt.target, got, tt.want)
			}
		})
	}
}

func TestReadAndStatConfinedFile(t *testing.T) {
	parent := t.TempDir()
	confDir := filepath.Join(parent, "conf")
	outsideDir := filepath.Join(parent, "outside")
	if err := os.MkdirAll(filepath.Join(confDir, "rules"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(outsideDir, 0o755); err != nil {
		t.Fatal(err)
	}

	inRootFile := filepath.Join(confDir, "rules", "corp.txt")
	if err := os.WriteFile(inRootFile, []byte("corp.example\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	outsideFile := filepath.Join(outsideDir, "secret.txt")
	if err := os.WriteFile(outsideFile, []byte("secret.example\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	// Symlink staying inside confDir
	inRootLink := filepath.Join(confDir, "link-inside.txt")
	if err := os.Symlink(filepath.Join("rules", "corp.txt"), inRootLink); err != nil {
		t.Fatal(err)
	}
	// Symlink escaping to existing outside file
	escapeLink := filepath.Join(confDir, "link-escape.txt")
	if err := os.Symlink(outsideFile, escapeLink); err != nil {
		t.Fatal(err)
	}
	// Dangling symlink escaping to non-existent outside file
	danglingEscapeLink := filepath.Join(confDir, "link-dangling-escape.txt")
	if err := os.Symlink(filepath.Join(outsideDir, "does-not-exist.txt"), danglingEscapeLink); err != nil {
		t.Fatal(err)
	}

	t.Run("valid relative file", func(t *testing.T) {
		data, err := ReadConfinedFile(confDir, "rules/corp.txt", MaxLocalFileBytes)
		if err != nil {
			t.Fatalf("ReadConfinedFile error = %v", err)
		}
		if string(data) != "corp.example\n" {
			t.Fatalf("data = %q, want corp.example\\n", string(data))
		}
		if err := StatConfinedRegularFile(confDir, "rules/corp.txt"); err != nil {
			t.Fatalf("StatConfinedRegularFile error = %v", err)
		}
	})

	t.Run("symlink inside root is allowed", func(t *testing.T) {
		data, err := ReadConfinedFile(confDir, "link-inside.txt", MaxLocalFileBytes)
		if err != nil {
			t.Fatalf("ReadConfinedFile(in-root symlink) error = %v", err)
		}
		if string(data) != "corp.example\n" {
			t.Fatalf("data = %q, want corp.example\\n", string(data))
		}
	})

	t.Run("escape paths and symlinks return uniform ErrPathOutsideRoot", func(t *testing.T) {
		cases := []string{
			outsideFile,
			filepath.Join(outsideDir, "nonexistent.txt"),
			"../outside/secret.txt",
			"../outside/nonexistent.txt",
			"link-escape.txt",
			"link-dangling-escape.txt",
		}
		for _, target := range cases {
			if _, err := ReadConfinedFile(confDir, target, MaxLocalFileBytes); !errors.Is(err, ErrPathOutsideRoot) {
				t.Errorf("ReadConfinedFile(%q) err = %v, want ErrPathOutsideRoot", target, err)
			}
			if err := StatConfinedRegularFile(confDir, target); !errors.Is(err, ErrPathOutsideRoot) {
				t.Errorf("StatConfinedRegularFile(%q) err = %v, want ErrPathOutsideRoot", target, err)
			}
			if _, _, err := CheckConfinedFileOrNotExist(confDir, target); !errors.Is(err, ErrPathOutsideRoot) {
				t.Errorf("CheckConfinedFileOrNotExist(%q) err = %v, want ErrPathOutsideRoot", target, err)
			}
		}
	})

	t.Run("directory rejected as non-regular", func(t *testing.T) {
		if _, err := ReadConfinedFile(confDir, "rules", MaxLocalFileBytes); !errors.Is(err, ErrNotRegularFile) {
			t.Fatalf("ReadConfinedFile(dir) err = %v, want ErrNotRegularFile", err)
		}
		if err := StatConfinedRegularFile(confDir, "rules"); !errors.Is(err, ErrNotRegularFile) {
			t.Fatalf("StatConfinedRegularFile(dir) err = %v, want ErrNotRegularFile", err)
		}
		if _, _, err := CheckConfinedFileOrNotExist(confDir, "rules"); !errors.Is(err, ErrNotRegularFile) {
			t.Fatalf("CheckConfinedFileOrNotExist(dir) err = %v, want ErrNotRegularFile", err)
		}
	})

	t.Run("fifo rejected without blocking", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("mkfifo not supported on windows")
		}
		fifoPath := filepath.Join(confDir, "pipe.fifo")
		if err := syscall.Mkfifo(fifoPath, 0o600); err != nil {
			t.Fatalf("mkfifo: %v", err)
		}
		if _, err := ReadConfinedFile(confDir, "pipe.fifo", MaxLocalFileBytes); !errors.Is(err, ErrNotRegularFile) {
			t.Fatalf("ReadConfinedFile(fifo) err = %v, want ErrNotRegularFile", err)
		}
		if err := StatConfinedRegularFile(confDir, "pipe.fifo"); !errors.Is(err, ErrNotRegularFile) {
			t.Fatalf("StatConfinedRegularFile(fifo) err = %v, want ErrNotRegularFile", err)
		}
		if _, _, err := CheckConfinedFileOrNotExist(confDir, "pipe.fifo"); !errors.Is(err, ErrNotRegularFile) {
			t.Fatalf("CheckConfinedFileOrNotExist(fifo) err = %v, want ErrNotRegularFile", err)
		}
	})

	t.Run("file exceeding maxBytes rejected", func(t *testing.T) {
		bigFile := filepath.Join(confDir, "big.txt")
		if err := os.WriteFile(bigFile, bytes.Repeat([]byte("a"), 128), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := ReadConfinedFile(confDir, "big.txt", 64); !errors.Is(err, ErrFileTooLarge) {
			t.Fatalf("ReadConfinedFile(big) err = %v, want ErrFileTooLarge", err)
		}
		// Exact limit succeeds.
		data, err := ReadConfinedFile(confDir, "big.txt", 128)
		if err != nil {
			t.Fatalf("ReadConfinedFile(exact limit) err = %v", err)
		}
		if len(data) != 128 {
			t.Fatalf("len(data) = %d, want 128", len(data))
		}
	})

	t.Run("missing file inside root", func(t *testing.T) {
		rel, abs, err := CheckConfinedFileOrNotExist(confDir, "missing.txt")
		if err != nil {
			t.Fatalf("CheckConfinedFileOrNotExist(missing) err = %v, want nil", err)
		}
		if rel != "missing.txt" || abs != filepath.Join(confDir, "missing.txt") {
			t.Fatalf("got (%q, %q), want (missing.txt, %q)", rel, abs, filepath.Join(confDir, "missing.txt"))
		}
		if err := StatConfinedRegularFile(confDir, "missing.txt"); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("StatConfinedRegularFile(missing) err = %v, want os.ErrNotExist", err)
		}
	})

	t.Run("empty basePath rejected", func(t *testing.T) {
		if _, err := ReadConfinedFile("", "rules/corp.txt", MaxLocalFileBytes); !errors.Is(err, ErrPathOutsideRoot) {
			t.Fatalf("ReadConfinedFile(empty basePath) err = %v, want ErrPathOutsideRoot", err)
		}
	})
}
