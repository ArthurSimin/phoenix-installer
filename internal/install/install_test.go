package install

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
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
