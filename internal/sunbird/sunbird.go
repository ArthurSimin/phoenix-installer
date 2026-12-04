// Package sunbird installs and controls the Sunbird launcher.
package sunbird

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/ArthurSimin/phoenix-installer/internal/model"
	"github.com/ArthurSimin/phoenix-installer/internal/state"
)

const site = "https://assets.sunbird.tools/plugins"

// Install runs Sunbird's official installer and points it at phoenixPath.
func Install(ctx context.Context, p model.Platform, phoenixPath string) error {
	switch p.OS {
	case model.Linux:
		script, err := scriptFile(ctx, "sunbird-linux.sh")
		if err != nil {
			return err
		}
		return run(ctx, "sh", script, phoenixPath)
	case model.Darwin:
		script, err := scriptFile(ctx, "sunbird-macos.sh")
		if err != nil {
			return err
		}
		return run(ctx, "sh", script, phoenixPath)
	case model.Windows:
		exe, err := download(ctx, windowsURL(p.Arch), filepath.Join(os.TempDir(), "sunbird-setup-"+p.Arch+".exe"))
		if err != nil {
			return err
		}
		return run(ctx, exe)
	default:
		return fmt.Errorf("unsupported platform: %s", p.OS)
	}
}

// Uninstall runs Sunbird's own uninstaller.
func Uninstall(ctx context.Context, p model.Platform) error {
	switch p.OS {
	case model.Linux, model.Darwin:
		name := "sunbird-linux.sh"
		if p.OS == model.Darwin {
			name = "sunbird-macos.sh"
		}
		script, err := scriptFile(ctx, name)
		if err != nil {
			return err
		}
		return run(ctx, "sh", script, "--uninstall")
	case model.Windows:
		exe, ok := Installed(p)
		if !ok {
			return fmt.Errorf("Sunbird is not installed")
		}
		return run(ctx, exe, "--uninstall")
	default:
		return fmt.Errorf("unsupported platform: %s", p.OS)
	}
}

// Launch opens Phoenix through Sunbird.
func Launch(ctx context.Context, p model.Platform) error {
	switch p.OS {
	case model.Linux:
		home, _ := os.UserHomeDir()
		return run(ctx, filepath.Join(home, ".local", "share", "sunbird", "sunbird"))
	case model.Darwin:
		return run(ctx, "open", "-a", "Sunbird")
	case model.Windows:
		exe, ok := Installed(p)
		if !ok {
			return fmt.Errorf("Sunbird is not installed")
		}
		return run(ctx, exe)
	default:
		return fmt.Errorf("unsupported platform: %s", p.OS)
	}
}

// Installed returns Sunbird's launcher path when it exists.
func Installed(p model.Platform) (string, bool) {
	switch p.OS {
	case model.Linux:
		home, _ := os.UserHomeDir()
		path := filepath.Join(home, ".local", "share", "sunbird", "sunbird")
		return path, exists(path)
	case model.Darwin:
		for _, path := range []string{"/Applications/Sunbird.app", filepath.Join(homeDir(), "Applications", "Sunbird.app")} {
			if pathExists(path) {
				return path, true
			}
		}
	case model.Windows:
		path := filepath.Join(os.Getenv("LOCALAPPDATA"), "Sunbird", "sunbird.exe")
		return path, exists(path)
	}
	return "", false
}

func scriptFile(ctx context.Context, name string) (string, error) {
	dir, err := state.Dir()
	if err != nil {
		return "", err
	}
	return download(ctx, site+"/"+name, filepath.Join(dir, "scripts", name))
}

func windowsURL(arch string) string {
	if arch == "arm64" {
		return "https://github.com/sunbird-tools/sunbird/releases/latest/download/sunbird-windows-aarch64.exe"
	}
	return "https://github.com/sunbird-tools/sunbird/releases/latest/download/sunbird-windows-x86_64.exe"
}

func download(ctx context.Context, url, dest string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 phoenix-installer")
	client := &http.Client{Timeout: 2 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%s returned HTTP %d", url, resp.StatusCode)
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return "", err
	}
	f, err := os.Create(dest + ".part")
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(f, resp.Body); err != nil {
		f.Close()
		os.Remove(dest + ".part")
		return "", err
	}
	if err := f.Close(); err != nil {
		return "", err
	}
	if err := os.Rename(dest+".part", dest); err != nil {
		return "", err
	}
	return dest, nil
}

func run(ctx context.Context, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func exists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func pathExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func homeDir() string {
	home, _ := os.UserHomeDir()
	return home
}
