package manager

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// ensurePathWithinDir verifies that fullPath resolves inside baseDir and is not
// a symlink or directory. Missing leaf files are allowed as long as their
// canonical parent stays inside the canonical base directory.
func ensurePathWithinDir(baseDir, fullPath string) error {
	base := strings.TrimSpace(baseDir)
	if base == "" {
		return fmt.Errorf("target directory is not configured")
	}
	absBase, err := filepath.Abs(base)
	if err != nil {
		return err
	}
	realBase, err := filepath.EvalSymlinks(absBase)
	if err != nil {
		return fmt.Errorf("resolve target directory: %w", err)
	}
	absPath, err := filepath.Abs(fullPath)
	if err != nil {
		return err
	}
	info, err := os.Lstat(absPath)
	if err != nil {
		if !os.IsNotExist(err) {
			return err
		}
		parent := filepath.Dir(absPath)
		realParent, perr := filepath.EvalSymlinks(parent)
		if perr != nil {
			return fmt.Errorf("resolve target directory: %w", perr)
		}
		resolved := filepath.Join(realParent, filepath.Base(absPath))
		if !pathWithinDir(realBase, resolved) {
			return fmt.Errorf("path %q escapes target directory", filepath.Base(absPath))
		}
		return nil
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("refusing to access symlink %q", filepath.Base(absPath))
	}
	if info.IsDir() {
		return fmt.Errorf("%q is a directory, not a file", filepath.Base(absPath))
	}
	realTarget, err := filepath.EvalSymlinks(absPath)
	if err != nil {
		return err
	}
	if !pathWithinDir(realBase, realTarget) {
		return fmt.Errorf("path %q escapes target directory", filepath.Base(absPath))
	}
	return nil
}

func pathWithinDir(base, target string) bool {
	rel, err := filepath.Rel(base, target)
	if err != nil {
		return false
	}
	if rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return false
	}
	return true
}

func readBoundedFile(filePath string, limit int64) ([]byte, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("file exceeds maximum size of %d bytes", limit)
	}
	return data, nil
}
