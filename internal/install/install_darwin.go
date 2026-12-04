//go:build darwin

package install

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/ArthurSimin/phoenix-installer/internal/archive"
	"github.com/ArthurSimin/phoenix-installer/internal/model"
)

func installPlatform(_ context.Context, opts Options) (Result, error) {
	var root string
	switch opts.Build.Kind {
	case model.DistroTar:
		filesRoot, err := archive.UnpackDistro(opts.Artifact, opts.WorkDir)
		if err != nil {
			return Result{}, err
		}
		root = filesRoot
	case model.MacZip:
		if err := archive.UnpackZip(opts.Artifact, opts.WorkDir); err != nil {
			return Result{}, err
		}
		root = opts.WorkDir
	default:
		return Result{}, fmt.Errorf("unsupported macOS package kind: %v", opts.Build.Kind)
	}

	app, err := findApp(root)
	if err != nil {
		return Result{}, err
	}
	version := opts.Build.Version
	if v, err := archive.SniffDistroVersion(root, opts.Platform); err == nil {
		version = v
	}

	base := "/Applications"
	if info, err := os.Stat(base); err != nil || info.Mode().Perm()&0o200 == 0 {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, "Applications")
	}
	if opts.InstallDir != "" {
		base = opts.InstallDir
	}
	dest := filepath.Join(base, filepath.Base(app))
	if err := copyTree(app, dest); err != nil {
		return Result{}, err
	}
	_ = exec.Command("xattr", "-dr", "com.apple.quarantine", dest).Run()
	return Result{PhoenixPath: dest, PhoenixVersion: version}, nil
}

func findApp(root string) (string, error) {
	matches, _ := filepath.Glob(filepath.Join(root, "*.app"))
	if len(matches) == 0 {
		// Distro extraction puts the bundle under files/ directly.
		matches, _ = filepath.Glob(filepath.Join(root, "files", "*.app"))
	}
	if len(matches) == 0 {
		return "", fmt.Errorf("no .app bundle under %s", root)
	}
	return matches[0], nil
}
