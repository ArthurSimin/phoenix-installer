// Package tmpdir picks a location for large, short-lived installer work.
//
// A Phoenix .distro expands to a few gigabytes. /tmp is often a small
// RAM-backed tmpfs, so a naive os.MkdirTemp there fills the disk mid-copy.
// Base tries the platform temp directory first, then the user cache, then a
// home fallback, and skips any candidate without enough free space.
package tmpdir

import (
	"os"
	"path/filepath"
	"strconv"
)

// DefaultMinFree is how much room a candidate should have before we use it.
// Peak usage is roughly the download plus two unpacked copies of Phoenix
// (~3 GB for 0.1.0.2498).
const DefaultMinFree int64 = 4 << 30

// Candidates returns the work directories to try, in order:
//
//  1. PHOENIX_INSTALLER_TMP
//  2. the platform temp directory (/tmp)
//  3. the user cache directory
//  4. a directory in the user's home
func Candidates() []string {
	var dirs []string
	add := func(dir string) {
		if dir == "" {
			return
		}
		for _, seen := range dirs {
			if seen == dir {
				return
			}
		}
		dirs = append(dirs, dir)
	}

	add(os.Getenv("PHOENIX_INSTALLER_TMP"))
	add(os.TempDir())
	if v := os.Getenv("XDG_CACHE_HOME"); v != "" {
		add(filepath.Join(v, "phoenix-installer"))
	}
	if home, err := os.UserHomeDir(); err == nil {
		add(filepath.Join(home, ".cache", "phoenix-installer"))
		add(filepath.Join(home, ".phoenix-installer"))
	}
	return dirs
}

// MinFree is the space threshold, overridable with PHOENIX_INSTALLER_MIN_FREE
// (bytes).
func MinFree() int64 {
	if v := os.Getenv("PHOENIX_INSTALLER_MIN_FREE"); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil && n > 0 {
			return n
		}
	}
	return DefaultMinFree
}

// Base returns the first candidate that is writable and has enough free
// space. When none qualifies, it returns the writable candidate with the most
// free space so the caller still gets the best chance.
func Base() string {
	return BaseWith(MinFree())
}

// BaseWith is Base with an explicit space threshold.
func BaseWith(minFree int64) string {
	dirs := Candidates()
	if len(dirs) == 0 {
		return os.TempDir()
	}

	best := ""
	var bestFree int64 = -1
	for _, dir := range dirs {
		if !usable(dir) {
			continue
		}
		free, known := freeBytes(dir)
		if !known {
			// Cannot measure; treat as a weak fallback.
			if best == "" {
				best = dir
			}
			continue
		}
		if free >= minFree {
			return dir
		}
		if free > bestFree {
			bestFree = free
			best = dir
		}
	}
	if best != "" {
		return best
	}
	return dirs[0]
}

// New creates a unique subdirectory under Base.
func New(prefix string) (string, error) {
	return NewIn(Base(), prefix)
}

// NewIn creates a unique subdirectory under base, creating base if needed.
func NewIn(base, prefix string) (string, error) {
	if err := os.MkdirAll(base, 0o755); err != nil {
		return "", err
	}
	return os.MkdirTemp(base, prefix)
}

func usable(dir string) bool {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return false
	}
	f, err := os.CreateTemp(dir, ".phoenix-probe-")
	if err != nil {
		return false
	}
	name := f.Name()
	_ = f.Close()
	_ = os.Remove(name)
	return true
}
