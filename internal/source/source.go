// Package source resolves which Phoenix build to download and from where.
package source

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/ArthurSimin/phoenix-installer/internal/model"
)

const (
	sunbirdManifest = "https://update.sunbird.tools/discord.json"
	sunbirdRaw      = "https://raw.githubusercontent.com/sunbird-tools/sunbird/main/web/discord.json"
	defaultArchive  = "https://github.com/ArthurSimin/phoenix-installer/releases/download"
)

// Fetcher gets a URL's body. Tests replace it.
type Fetcher func(ctx context.Context, url string) ([]byte, error)

// Resolver produces candidates in preference order.
type Resolver struct {
	Fetch       Fetcher
	ArchiveBase string
	AllowNewer  bool
}

// New returns a resolver backed by the real network.
func New() *Resolver {
	return &Resolver{
		Fetch:       HTTPFetch,
		ArchiveBase: defaultArchive,
	}
}

// HTTPFetch is the production fetcher.
func HTTPFetch(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 phoenix-installer")
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s returned HTTP %d", url, resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 8<<20))
}

type manifest struct {
	Desktop map[string]string `json:"desktop"`
	Distros map[string]struct {
		Version string `json:"version"`
		URL     string `json:"url"`
		SHA256  string `json:"sha256"`
		Size    int64  `json:"size"`
	} `json:"distros"`
}

// Candidates returns every usable build for p, best first, plus the errors
// from sources that were tried and failed.
func (r *Resolver) Candidates(ctx context.Context, p model.Platform) ([]model.Build, []error) {
	var out []model.Build
	var errs []error
	seen := map[string]bool{}

	add := func(b model.Build) {
		if b.URL == "" || seen[b.URL] {
			return
		}
		seen[b.URL] = true
		out = append(out, b)
	}

	for _, url := range []string{sunbirdManifest, sunbirdRaw} {
		body, err := r.Fetch(ctx, url)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", url, err))
			continue
		}
		b, err := parseSunbird(body, p)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", url, err))
			continue
		}
		add(b)
		break
	}

	if b, ok := Pinned2498()[p.Key()]; ok {
		add(b)
	}
	if b, ok := r.archive(Pinned2498(), p.Key(), "archive-2498"); ok {
		add(b)
	}
	if r.AllowNewer {
		if b, ok := Pinned202()[p.Key()]; ok {
			add(b)
		}
		if b, ok := r.archive(Pinned202(), p.Key(), "archive-2.0.2"); ok {
			add(b)
		}
	}
	if b, ok := Mirrors()[p.Key()]; ok {
		add(b)
	}

	return out, errs
}

// SupportedVersion is the version Sunbird pins for this OS, or the frozen
// fallback when the manifest cannot be read.
func (r *Resolver) SupportedVersion(ctx context.Context, os model.OS) string {
	body, err := r.Fetch(ctx, sunbirdManifest)
	if err != nil {
		return supportedVersion
	}
	var m manifest
	if json.Unmarshal(body, &m) != nil {
		return supportedVersion
	}
	key := "linux"
	if os == model.Windows {
		key = "windows"
	} else if os == model.Darwin {
		key = "macos"
	}
	if v := m.Desktop[key]; v != "" {
		return v
	}
	return supportedVersion
}

func (r *Resolver) archive(builds map[string]model.Build, key, origin string) (model.Build, bool) {
	b, ok := builds[key]
	if !ok {
		return model.Build{}, false
	}
	base := r.ArchiveBase
	if base == "" {
		base = defaultArchive
	}
	tag := "phoenix-2498"
	if origin == "archive-2.0.2" {
		tag = "phoenix-2.0.2"
	}
	b.URL = strings.TrimRight(base, "/") + "/" + tag + "/" + key + ".distro"
	b.Origin = origin
	return b, true
}

func parseSunbird(body []byte, p model.Platform) (model.Build, error) {
	var m manifest
	if err := json.Unmarshal(body, &m); err != nil {
		return model.Build{}, err
	}
	want := p.Key()
	for rawKey, d := range m.Distros {
		if normalizeKey(rawKey) != want {
			continue
		}
		if d.URL == "" || d.SHA256 == "" || d.Size <= 0 {
			return model.Build{}, fmt.Errorf("incomplete distro for %s", rawKey)
		}
		return model.Build{
			OS:      p.OS,
			Arch:    p.Arch,
			Version: d.Version,
			URL:     d.URL,
			SHA256:  d.SHA256,
			Size:    d.Size,
			Kind:    model.DistroTar,
			Origin:  "sunbird-pinned",
		}, nil
	}
	return model.Build{}, fmt.Errorf("no distro for %s", want)
}

func normalizeKey(key string) string {
	key = strings.ReplaceAll(key, "linux-x86_64", "linux-x64")
	key = strings.ReplaceAll(key, "linux-aarch64", "linux-arm64")
	key = strings.ReplaceAll(key, "windows-x86_64", "win-x64")
	key = strings.ReplaceAll(key, "windows-aarch64", "win-arm64")
	key = strings.ReplaceAll(key, "macos-x86_64", "osx-x64")
	key = strings.ReplaceAll(key, "macos-aarch64", "osx-arm64")
	return key
}
