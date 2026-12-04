package archive

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/ArthurSimin/phoenix-installer/internal/model"
	"github.com/andybalholm/brotli"
)

func TestUnpackDistroExtractsFilesAndSkipsTraversal(t *testing.T) {
	var buf bytes.Buffer
	bw := brotli.NewWriter(&buf)
	tw := tar.NewWriter(bw)
	add := func(name, body string) {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(body))}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	add("files/bin/discord-phoenix", "bin")
	add("files/../evil", "no")
	add("delta_manifest.json", "no")
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := bw.Close(); err != nil {
		t.Fatal(err)
	}

	src := filepath.Join(t.TempDir(), "x.distro")
	if err := os.WriteFile(src, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	root, err := UnpackDistro(src, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "bin", "discord-phoenix")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "..", "evil")); err == nil {
		t.Fatal("traversal escaped")
	}
}

func TestUnpackZip(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("Discord Phoenix.app/Contents/Info.plist")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte("plist")); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}

	src := filepath.Join(t.TempDir(), "x.zip")
	if err := os.WriteFile(src, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	dst := t.TempDir()
	if err := UnpackZip(src, dst); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dst, "Discord Phoenix.app", "Contents", "Info.plist")); err != nil {
		t.Fatal(err)
	}
}

func TestVersionFromDesktop(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.desktop")
	if err := os.WriteFile(path, []byte("[Desktop Entry]\nName=X\nX-AppImage-Version=0.1.0.2498\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := VersionFromDesktop(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != "0.1.0.2498" {
		t.Fatalf("got %q", got)
	}
}

func TestSniffDistroVersionLinux(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "share", "applications"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "share", "applications", "x.desktop"), []byte("X-AppImage-Version=0.1.0.2498\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := SniffDistroVersion(root, model.Platform{OS: model.Linux, Arch: "x64"})
	if err != nil {
		t.Fatal(err)
	}
	if got != "0.1.0.2498" {
		t.Fatalf("got %q", got)
	}
}
