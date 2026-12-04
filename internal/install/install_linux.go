//go:build linux

package install

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/ArthurSimin/phoenix-installer/internal/archive"
	"github.com/ArthurSimin/phoenix-installer/internal/model"
)

func installPlatform(ctx context.Context, opts Options) (Result, error) {
	switch opts.Build.Kind {
	case model.AppImage:
		return installAppImage(opts)
	case model.DistroTar:
		return installDistro(ctx, opts)
	default:
		return Result{}, fmt.Errorf("unsupported Linux package kind: %v", opts.Build.Kind)
	}
}

func installAppImage(opts Options) (Result, error) {
	dest := appImagePath(opts)
	if opts.Artifact != dest {
		if err := copyFile(opts.Artifact, dest, 0o755); err != nil {
			return Result{}, err
		}
	}
	if err := os.Chmod(dest, 0o755); err != nil {
		return Result{}, err
	}
	version := opts.Build.Version
	if v, err := archive.SniffAppImageVersion(dest); err == nil {
		version = v
	}
	return Result{PhoenixPath: dest, PhoenixVersion: version}, nil
}

func installDistro(ctx context.Context, opts Options) (Result, error) {
	filesRoot, err := archive.UnpackDistro(opts.Artifact, opts.WorkDir)
	if err != nil {
		return Result{}, err
	}
	version := opts.Build.Version
	if v, err := archive.SniffDistroVersion(filesRoot, opts.Platform); err == nil {
		version = v
	}

	appDir := filepath.Join(opts.WorkDir, "AppDir")
	if _, err := AssembleAppDir(filesRoot, version, archName(opts.Platform.Arch), appDir); err != nil {
		return Result{}, err
	}

	appImage := appImagePath(opts)
	if err := buildAppImage(ctx, opts.WorkDir, appDir, appImage, version, archName(opts.Platform.Arch)); err == nil {
		return Result{PhoenixPath: appImage, PhoenixVersion: version}, nil
	}

	// appimagetool can fail offline. A plain directory plus a wrapper is
	// still a working Phoenix, and Sunbird accepts the wrapper path.
	dest := portableDir(opts, version)
	if err := copyTree(filesRoot, dest); err != nil {
		return Result{}, err
	}
	wrapper := wrapperPath()
	exe := executableName(filesRoot)
	exePath := filepath.Join(dest, "bin", exe)
	if _, err := os.Stat(exePath); err != nil {
		exePath = filepath.Join(dest, exe)
	}
	body := "#!/bin/sh\nexec \"" + exePath + "\" \"$@\"\n"
	if err := writeExecutable(wrapper, body); err != nil {
		return Result{}, err
	}
	return Result{PhoenixPath: wrapper, PhoenixVersion: version}, nil
}

func executableName(filesRoot string) string {
	if name, err := linuxExecutable(filesRoot); err == nil {
		return name
	}
	return "discord-phoenix"
}

func archName(arch string) string {
	if arch == "arm64" {
		return "aarch64"
	}
	return "x86_64"
}

func appImagePath(opts Options) string {
	if opts.AppImagePath != "" {
		return opts.AppImagePath
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "AppImages", "discord_phoenix.appimage")
}

func portableDir(opts Options, version string) string {
	if opts.InstallDir != "" {
		return opts.InstallDir
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share", "discord-phoenix", version)
}

func wrapperPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "bin", "discord-phoenix")
}

func buildAppImage(ctx context.Context, workDir, appDir, out, version, arch string) error {
	tool := filepath.Join(workDir, "appimagetool.AppImage")
	if _, err := os.Stat(tool); err != nil {
		url := "https://github.com/AppImage/appimagetool/releases/download/continuous/appimagetool-" + arch + ".AppImage"
		if err := download(ctx, url, tool); err != nil {
			return err
		}
	}
	if err := os.Chmod(tool, 0o755); err != nil {
		return err
	}

	extract := filepath.Join(workDir, "appimagetool-extract")
	runner := filepath.Join(extract, "squashfs-root", "AppRun")
	if _, err := os.Stat(runner); err != nil {
		if err := os.MkdirAll(extract, 0o755); err != nil {
			return err
		}
		cmd := exec.CommandContext(ctx, tool, "--appimage-extract")
		cmd.Dir = extract
		if output, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("extract appimagetool: %v: %s", err, output)
		}
	}

	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	_ = os.Remove(out)
	cmd := exec.CommandContext(ctx, runner, appDir, out)
	cmd.Env = append(os.Environ(), "ARCH="+arch, "VERSION="+version)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("appimagetool: %v: %s", err, output)
	}
	info, err := os.Stat(out)
	if err != nil || info.Size() == 0 {
		return fmt.Errorf("appimagetool produced no file")
	}
	return os.Chmod(out, 0o755)
}

func download(ctx context.Context, url, dest string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 phoenix-installer")
	client := &http.Client{Timeout: 2 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s returned HTTP %d", url, resp.StatusCode)
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	f, err := os.Create(dest + ".part")
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, resp.Body); err != nil {
		f.Close()
		os.Remove(dest + ".part")
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(dest+".part", dest)
}
