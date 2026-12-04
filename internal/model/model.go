// Package model holds the platform and build types shared by every layer.
package model

import (
	"fmt"
	"runtime"
	"strconv"
	"strings"
)

// OS is a desktop operating system, named the way Phoenix names it.
type OS string

const (
	Linux   OS = "linux"
	Windows OS = "windows"
	Darwin  OS = "darwin"
)

// Kind is how a build is packaged.
type Kind int

const (
	DistroTar Kind = iota
	AppImage
	WindowsSetup
	MacZip
)

// Platform is one computer we can install onto.
type Platform struct {
	OS   OS
	Arch string // "x64" or "arm64"
}

// Key is the six-target key for this platform, e.g. "linux-x64".
func (p Platform) Key() string {
	return Build{OS: p.OS, Arch: p.Arch}.Key()
}

// Detect returns the current platform, or an error on unsupported targets.
func Detect() (Platform, error) {
	var os OS
	switch runtime.GOOS {
	case "linux":
		os = Linux
	case "windows":
		os = Windows
	case "darwin":
		os = Darwin
	default:
		return Platform{}, fmt.Errorf("unsupported operating system: %s", runtime.GOOS)
	}

	arch := runtime.GOARCH
	switch arch {
	case "amd64":
		arch = "x64"
	case "arm64":
		// already arm64
	default:
		return Platform{}, fmt.Errorf("unsupported architecture: %s", runtime.GOARCH)
	}

	return Platform{OS: os, Arch: arch}, nil
}

// Build is one downloadable Phoenix package.
type Build struct {
	OS      OS
	Arch    string
	Version string
	URL     string
	SHA256  string
	Size    int64
	Kind    Kind
	Origin  string
}

// Key is the six-target key Phoenix and Sunbird use, e.g. "linux-x64".
func (b Build) Key() string {
	os := string(b.OS)
	switch b.OS {
	case Darwin:
		os = "osx"
	case Windows:
		os = "win"
	}
	return os + "-" + b.Arch
}

// Label is a short human-readable description, e.g. "0.1.0.2498 (pin-2498)".
func (b Build) Label() string {
	version := b.Version
	if version == "" {
		version = "unknown version"
	}
	if b.Origin == "" {
		return version
	}
	return version + " (" + b.Origin + ")"
}

// CompareVersions orders dotted numeric versions. Incomparable values sort
// equal instead of panicking, because a mirror can serve anything.
func CompareVersions(a, b string) int {
	pa, oka := versionParts(a)
	pb, okb := versionParts(b)
	if !oka || !okb {
		return 0
	}

	n := len(pa)
	if len(pb) > n {
		n = len(pb)
	}
	for i := 0; i < n; i++ {
		var va, vb int
		if i < len(pa) {
			va = pa[i]
		}
		if i < len(pb) {
			vb = pb[i]
		}
		if va < vb {
			return -1
		}
		if va > vb {
			return 1
		}
	}
	return 0
}

func versionParts(v string) ([]int, bool) {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(v, "v")
	if v == "" {
		return nil, false
	}
	raw := strings.Split(v, ".")
	parts := make([]int, 0, len(raw))
	for _, part := range raw {
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 {
			return nil, false
		}
		parts = append(parts, n)
	}
	return parts, true
}
