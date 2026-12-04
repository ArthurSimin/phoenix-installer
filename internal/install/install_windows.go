//go:build windows

package install

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/ArthurSimin/phoenix-installer/internal/archive"
	"github.com/ArthurSimin/phoenix-installer/internal/model"
)

func installPlatform(ctx context.Context, opts Options) (Result, error) {
	switch opts.Build.Kind {
	case model.DistroTar:
		filesRoot, err := archive.UnpackDistro(opts.Artifact, opts.WorkDir)
		if err != nil {
			return Result{}, err
		}
		return place(filesRoot, opts)
	case model.WindowsSetup:
		cmd := exec.CommandContext(ctx, opts.Artifact)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return Result{}, fmt.Errorf("Discord's setup failed: %w", err)
		}
		app := appDir(opts)
		exe, err := windowsExecutable(app)
		if err != nil {
			return Result{}, err
		}
		return Result{PhoenixPath: exe, PhoenixVersion: opts.Build.Version}, nil
	default:
		return Result{}, fmt.Errorf("unsupported Windows package kind: %v", opts.Build.Kind)
	}
}

func place(filesRoot string, opts Options) (Result, error) {
	app := appDir(opts)
	if err := copyTree(filesRoot, app); err != nil {
		return Result{}, err
	}
	exe, err := windowsExecutable(app)
	if err != nil {
		return Result{}, err
	}
	return Result{PhoenixPath: exe, PhoenixVersion: opts.Build.Version}, nil
}

func appDir(opts Options) string {
	if opts.InstallDir != "" {
		return opts.InstallDir
	}
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		base = os.Getenv("APPDATA")
	}
	return filepath.Join(base, "DiscordPhoenix", "app")
}

func windowsExecutable(app string) (string, error) {
	body, err := os.ReadFile(filepath.Join(app, "discord-packaging.json"))
	if err == nil {
		var packaging struct {
			RuntimeExecutable string `json:"runtime_executable"`
		}
		if json.Unmarshal(body, &packaging) == nil && packaging.RuntimeExecutable != "" {
			exe := filepath.Join(app, packaging.RuntimeExecutable)
			if info, err := os.Stat(exe); err == nil && !info.IsDir() {
				return exe, nil
			}
		}
	}
	for _, name := range []string{"DiscordDevelopment.exe", "Discord.exe", "Discord Phoenix.exe"} {
		exe := filepath.Join(app, name)
		if info, err := os.Stat(exe); err == nil && !info.IsDir() {
			return exe, nil
		}
	}
	return "", fmt.Errorf("no Phoenix executable in %s", app)
}
