package main

import (
	"context"
	"crypto/sha256"
	"dns-switchy/config"
	"encoding/hex"
	"log"
	"path/filepath"
	"sync"
	"time"
)

const rulesetWatchInterval = 60 * time.Second

// rulesetWatcher periodically checks referenced ruleset: files by content hash
// (never mtime) and invokes onChange when any watched file's content changes.
type rulesetWatcher struct {
	baseDir  string
	getPaths func() []string
	onChange func() error

	mu     sync.Mutex
	hashes map[string]string
}

func newRulesetWatcher(getPaths func() []string, onChange func() error) *rulesetWatcher {
	return newRulesetWatcherWithBase("", getPaths, onChange)
}

func newRulesetWatcherWithBase(baseDir string, getPaths func() []string, onChange func() error) *rulesetWatcher {
	return &rulesetWatcher{
		baseDir:  baseDir,
		getPaths: getPaths,
		onChange: onChange,
		hashes:   make(map[string]string),
	}
}

// Seed records the current content hash of each active ruleset path without
// triggering onChange.
func (w *rulesetWatcher) Seed() {
	paths := w.getPaths()
	next := make(map[string]string, len(paths))
	for _, p := range paths {
		next[p] = w.hashFile(p)
	}
	w.mu.Lock()
	w.hashes = next
	w.mu.Unlock()
}

// Check compares the current content hashes of active ruleset paths against the
// last observed baseline. Paths removed from getPaths are dropped. A hash change
// on a tracked path invokes onChange, and so does a path seen for the first
// time: the file may have changed between the config load that added it and this
// poll, so its first hash cannot be taken as what the resolvers loaded.
func (w *rulesetWatcher) Check() bool {
	paths := w.getPaths()
	next := make(map[string]string, len(paths))
	for _, p := range paths {
		next[p] = w.hashFile(p)
	}

	w.mu.Lock()
	changed := false
	for p, h := range next {
		if prev, seen := w.hashes[p]; !seen || prev != h {
			changed = true
		}
	}
	if !changed {
		w.hashes = next
		w.mu.Unlock()
		return false
	}
	w.mu.Unlock()

	if w.onChange != nil {
		if err := w.onChange(); err != nil {
			log.Printf("ruleset reload fail: %v", err)
			return false
		}
	}

	w.mu.Lock()
	w.hashes = next
	w.mu.Unlock()
	return true
}

// Start seeds the initial baseline synchronously and then polls every interval
// until ctx is cancelled.
func (w *rulesetWatcher) Start(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = rulesetWatchInterval
	}
	w.Seed()
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				w.Check()
			}
		}
	}()
}

// hashFile returns the hex SHA-256 of the file's bytes, or "" if the file
// cannot be read (or escapes baseDir / exceeds size limit / is non-regular).
// An empty (0-byte) file yields the SHA-256 of empty data, so missing and empty
// files have distinct hashes.
func (w *rulesetWatcher) hashFile(path string) string {
	var (
		data []byte
		err  error
	)
	if w.baseDir != "" {
		rel, relErr := filepath.Rel(w.baseDir, path)
		if relErr != nil {
			return ""
		}
		data, err = config.ReadConfinedFile(w.baseDir, rel, config.MaxLocalFileBytes)
	} else {
		data, err = config.ReadRegularFileLimited(path, config.MaxLocalFileBytes)
	}
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
