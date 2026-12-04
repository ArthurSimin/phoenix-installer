package sunbird

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfiguredPhoenix(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	phoenix := filepath.Join(home, "AppImages", "discord_phoenix.appimage")
	if err := os.MkdirAll(filepath.Dir(phoenix), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(phoenix, []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}

	dir := filepath.Join(home, ".local", "share", "sunbird")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	script := "#!/bin/sh\ndiscord='" + phoenix + "'\nexec \"$discord\" \"$@\"\n"
	if err := os.WriteFile(filepath.Join(dir, "sunbird"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	got, ok := ConfiguredPhoenix()
	if !ok || got != phoenix {
		t.Fatalf("got %q ok=%v, want %q", got, ok, phoenix)
	}
}

func TestConfiguredPhoenixMissing(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	if _, ok := ConfiguredPhoenix(); ok {
		t.Fatal("reported a Phoenix path with no launcher")
	}
}

func TestConfiguredPhoenixIgnoresMissingTarget(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir := filepath.Join(home, ".local", "share", "sunbird")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	script := "discord='/definitely/missing'\n"
	if err := os.WriteFile(filepath.Join(dir, "sunbird"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, ok := ConfiguredPhoenix(); ok {
		t.Fatal("reported a path whose target is gone")
	}
}
