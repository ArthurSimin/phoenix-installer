package sunbird

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ArthurSimin/phoenix-installer/internal/model"
)

func TestWindowsInstallURL(t *testing.T) {
	if got := windowsURL("arm64"); got != "https://github.com/sunbird-tools/sunbird/releases/latest/download/sunbird-windows-aarch64.exe" {
		t.Fatal(got)
	}
	if got := windowsURL("x64"); got != "https://github.com/sunbird-tools/sunbird/releases/latest/download/sunbird-windows-x86_64.exe" {
		t.Fatal(got)
	}
}

func TestInstalledLinux(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	path := filepath.Join(home, ".local", "share", "sunbird", "sunbird")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	got, ok := Installed(model.Platform{OS: model.Linux})
	if !ok || got != path {
		t.Fatalf("got %q %v", got, ok)
	}
}
