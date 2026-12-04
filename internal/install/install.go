// Package install places a verified Phoenix package on the current platform.
package install

import (
	"context"
	"errors"
	"os"

	"github.com/ArthurSimin/phoenix-installer/internal/model"
	"github.com/ArthurSimin/phoenix-installer/internal/tmpdir"
)

// Options describes one install.
type Options struct {
	Platform      model.Platform
	Build         model.Build
	Artifact      string // local, already verified
	WorkDir       string
	InstallDir    string
	AppImagePath  string
	AllowOutdated bool
}

// Result is where Phoenix ended up and which version it claims to be.
type Result struct {
	PhoenixPath    string
	PhoenixVersion string
}

// Install dispatches to the platform implementation.
func Install(ctx context.Context, opts Options) (Result, error) {
	if opts.Artifact == "" {
		return Result{}, errors.New("no artifact to install")
	}
	if info, err := os.Stat(opts.Artifact); err != nil {
		return Result{}, err
	} else if info.IsDir() {
		return Result{}, errors.New("artifact is a directory")
	}
	if opts.WorkDir == "" {
		dir, err := tmpdir.New("phoenix-install-")
		if err != nil {
			return Result{}, err
		}
		opts.WorkDir = dir
	}
	if err := os.MkdirAll(opts.WorkDir, 0o755); err != nil {
		return Result{}, err
	}
	return installPlatform(ctx, opts)
}
