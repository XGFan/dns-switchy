package config

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// MaxLocalFileBytes is the default upper bound (10 MiB) on local config,
// include, ruleset, and hosts/lease file reads.
const MaxLocalFileBytes int64 = 10 << 20

var (
	// ErrPathOutsideRoot is returned whenever a local file path is absolute,
	// traverses above the config directory, escapes via symlink, or has no
	// valid config base directory.
	ErrPathOutsideRoot = errors.New("path must be a relative path within the config directory")

	// ErrNotRegularFile is returned when a target is a directory, FIFO,
	// socket, or device node rather than a regular file.
	ErrNotRegularFile = errors.New("path must be a regular file")

	// ErrFileTooLarge is returned when a local file exceeds the read limit.
	ErrFileTooLarge = errors.New("file exceeds maximum allowed size")
)

// ValidateConfinedRelPath validates that target is a non-empty relative path
// lexically confined within a root directory (no absolute paths, no volume
// names, no ".." escape, no NUL bytes). It performs no filesystem syscalls.
func ValidateConfinedRelPath(target string) (string, error) {
	target = strings.TrimSpace(target)
	if target == "" {
		return "", fmt.Errorf("path is empty")
	}
	if strings.ContainsRune(target, 0) {
		return "", ErrPathOutsideRoot
	}
	if filepath.IsAbs(target) || strings.HasPrefix(target, "/") || strings.HasPrefix(target, "\\") || filepath.VolumeName(target) != "" {
		return "", ErrPathOutsideRoot
	}
	if !filepath.IsLocal(target) {
		return "", ErrPathOutsideRoot
	}
	clean := filepath.Clean(target)
	if clean == "" || clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) || filepath.IsAbs(clean) {
		return "", ErrPathOutsideRoot
	}
	return clean, nil
}

func openBaseRoot(basePath string) (*os.Root, string, error) {
	basePath = strings.TrimSpace(basePath)
	if basePath == "" {
		return nil, "", ErrPathOutsideRoot
	}
	absBase, err := filepath.Abs(basePath)
	if err != nil {
		return nil, "", ErrPathOutsideRoot
	}
	root, err := os.OpenRoot(absBase)
	if err != nil {
		return nil, "", ErrPathOutsideRoot
	}
	return root, filepath.Clean(absBase), nil
}

func isRootEscapeErr(err error) bool {
	if err == nil {
		return false
	}
	// Go's os.Root uses "path escapes from parent" (errPathEscapes) when a
	// path or symlink resolves outside the root directory.
	return strings.Contains(err.Error(), "escapes from parent")
}

// StatConfinedRegularFile verifies that target is a regular file strictly
// inside basePath using os.OpenRoot. Out-of-root paths and escaping symlinks
// return ErrPathOutsideRoot without probing the host filesystem outside root.
func StatConfinedRegularFile(basePath, target string) error {
	relPath, err := ValidateConfinedRelPath(target)
	if err != nil {
		return err
	}
	root, _, err := openBaseRoot(basePath)
	if err != nil {
		return err
	}
	defer root.Close()

	info, err := root.Stat(relPath)
	if err != nil {
		if isRootEscapeErr(err) {
			return ErrPathOutsideRoot
		}
		return err
	}
	if !info.Mode().IsRegular() {
		return ErrNotRegularFile
	}
	return nil
}

// CheckConfinedFileOrNotExist validates target against basePath using
// os.OpenRoot. It rejects absolute paths, ".." traversal, symlinks escaping
// basePath (including dangling external symlinks), and existing non-regular
// files. A genuinely missing file inside basePath is allowed so callers such
// as ruleset: or FileResolver startup can handle missing-yet-valid paths.
func CheckConfinedFileOrNotExist(basePath, target string) (relPath string, absPath string, err error) {
	relPath, err = ValidateConfinedRelPath(target)
	if err != nil {
		return "", "", err
	}
	root, absBase, err := openBaseRoot(basePath)
	if err != nil {
		return "", "", err
	}
	defer root.Close()

	info, statErr := root.Stat(relPath)
	if statErr != nil {
		if isRootEscapeErr(statErr) {
			return "", "", ErrPathOutsideRoot
		}
		if !errors.Is(statErr, os.ErrNotExist) {
			return "", "", statErr
		}
		return relPath, filepath.Join(absBase, relPath), nil
	}
	if !info.Mode().IsRegular() {
		return "", "", ErrNotRegularFile
	}
	return relPath, filepath.Join(absBase, relPath), nil
}

// ReadConfinedFile opens target strictly inside basePath via os.OpenRoot,
// verifies it is a regular file (before and after open so FIFOs never block),
// and reads at most maxBytes bytes (defaulting to MaxLocalFileBytes).
func ReadConfinedFile(basePath, target string, maxBytes int64) ([]byte, error) {
	relPath, err := ValidateConfinedRelPath(target)
	if err != nil {
		return nil, err
	}
	root, _, err := openBaseRoot(basePath)
	if err != nil {
		return nil, err
	}
	defer root.Close()

	// Stat via root first so non-regular files (such as FIFOs) are rejected
	// before Open could block, and escaping symlinks fail cleanly.
	info, err := root.Stat(relPath)
	if err != nil {
		if isRootEscapeErr(err) {
			return nil, ErrPathOutsideRoot
		}
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, ErrNotRegularFile
	}

	f, err := root.Open(relPath)
	if err != nil {
		if isRootEscapeErr(err) {
			return nil, ErrPathOutsideRoot
		}
		return nil, err
	}
	defer f.Close()

	return readRegularFileHandleLimited(f, maxBytes)
}

// ReadRegularFileLimited reads a server-controlled path (such as the OS hosts
// file for location: "system"), enforcing that it is a regular file and bounded
// to maxBytes bytes (defaulting to MaxLocalFileBytes).
func ReadRegularFileLimited(path string, maxBytes int64) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, ErrNotRegularFile
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	return readRegularFileHandleLimited(f, maxBytes)
}

func readRegularFileHandleLimited(f *os.File, maxBytes int64) ([]byte, error) {
	if maxBytes <= 0 {
		maxBytes = MaxLocalFileBytes
	}
	finfo, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !finfo.Mode().IsRegular() {
		return nil, ErrNotRegularFile
	}
	data, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxBytes {
		return nil, fmt.Errorf("%w (limit %d bytes)", ErrFileTooLarge, maxBytes)
	}
	return data, nil
}
