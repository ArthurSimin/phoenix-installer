package install

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ArthurSimin/phoenix-installer/internal/assets"
)

func TestAssembleAppDir(t *testing.T) {
	src := t.TempDir()
	if err := os.MkdirAll(filepath.Join(src, "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "bin", "discord-phoenix"), []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
	iconDir := filepath.Join(src, "share", "icons", "hicolor", "256x256", "apps")
	if err := os.MkdirAll(iconDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(iconDir, "com.discord.libdiscord.png"), []byte("png"), 0o644); err != nil {
		t.Fatal(err)
	}

	dir, err := AssembleAppDir(src, "0.1.0.2498", "x86_64", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "usr", "bin", "discord-phoenix")); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(filepath.Join(dir, "com.discord.libdiscord.desktop"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), "X-AppImage-Version=0.1.0.2498") {
		t.Fatal(string(body))
	}
	if !strings.Contains(string(body), "Exec=discord-phoenix") {
		t.Fatal(string(body))
	}
}

func TestAssembleAppDirFallsBackToEmbeddedIcon(t *testing.T) {
	// Phoenix 2.0.101321+ ships no share/icons or .desktop files.
	src := t.TempDir()
	if err := os.MkdirAll(filepath.Join(src, "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(src, "lib", "discord-phoenix", "modules"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "Discord"), []byte("#!/bin/sh\nexec \"$(dirname \"$0\")/bin/discord-phoenix\" \"$@\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "bin", "discord-phoenix"), []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}

	dir, err := AssembleAppDir(src, "2.0.101321", "x86_64", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	icon, err := os.ReadFile(filepath.Join(dir, "com.discord.libdiscord.png"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(icon, assets.IconPNG) {
		t.Fatal("fallback icon was not used")
	}
	if link, err := os.Readlink(filepath.Join(dir, ".DirIcon")); err != nil || link != "com.discord.libdiscord.png" {
		t.Fatalf(".DirIcon = %q, %v", link, err)
	}
	body, err := os.ReadFile(filepath.Join(dir, "com.discord.libdiscord.desktop"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), "Exec=discord-phoenix %u") {
		t.Fatal(string(body))
	}
	if !strings.Contains(string(body), "X-AppImage-Version=2.0.101321") {
		t.Fatal(string(body))
	}
	if _, err := os.Stat(filepath.Join(dir, "usr", "lib", "discord-phoenix", "modules")); err != nil {
		t.Fatal(err)
	}
}

func TestLinuxExecutableFindsRenamedBinary(t *testing.T) {
	src := t.TempDir()
	if err := os.MkdirAll(filepath.Join(src, "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "bin", "DiscordDevelopment"), []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := linuxExecutable(src)
	if err != nil {
		t.Fatal(err)
	}
	if got != "DiscordDevelopment" {
		t.Fatalf("got %q", got)
	}
}
