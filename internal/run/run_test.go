package run

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/ArthurSimin/phoenix-installer/internal/model"
	"github.com/ArthurSimin/phoenix-installer/internal/opengl"
	"github.com/ArthurSimin/phoenix-installer/internal/source"
	"github.com/ArthurSimin/phoenix-installer/internal/state"
)

func TestLaunchPathFor(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	real := "/x/phoenix.appimage"
	if got := launchPathFor(state.State{PhoenixPath: real}); got != real {
		t.Fatalf("default = %q", got)
	}
	if err := opengl.Enable(real); err != nil {
		t.Fatal(err)
	}
	if got := launchPathFor(state.State{PhoenixPath: real, Renderer: "opengl"}); got != opengl.WrapperPath() {
		t.Fatalf("opengl = %q", got)
	}
}

func resolverWithDeadManifest() *source.Resolver {
	r := source.New()
	r.Fetch = func(context.Context, string) ([]byte, error) { return nil, errors.New("dead") }
	return r
}

func TestDiscoverPhoenix(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	standard := filepath.Join(home, "AppImages", "discord_phoenix.appimage")
	if err := os.MkdirAll(filepath.Dir(standard), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(standard, []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := discoverPhoenix(Options{}); got != standard {
		t.Fatalf("default discovery = %q, want %q", got, standard)
	}

	explicit := filepath.Join(home, "custom.AppImage")
	if err := os.WriteFile(explicit, []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := discoverPhoenix(Options{AppImagePath: explicit}); got != explicit {
		t.Fatalf("explicit = %q, want %q", got, explicit)
	}
}

func TestDiscoverPhoenixFromSunbird(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	phoenix := filepath.Join(home, "elsewhere", "phoenix.appimage")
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
	script := "discord='" + phoenix + "'\n"
	if err := os.WriteFile(filepath.Join(dir, "sunbird"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	if got := discoverPhoenix(Options{}); got != phoenix {
		t.Fatalf("sunbird discovery = %q, want %q", got, phoenix)
	}
}

func TestSetOpenGLTogglesState(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	real := filepath.Join(t.TempDir(), "phoenix.appimage")
	if err := os.WriteFile(real, []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := state.Save(state.State{PhoenixPath: real, PhoenixVersion: "0.1.0.2498"}); err != nil {
		t.Fatal(err)
	}
	opts := Options{
		Platform: model.Platform{OS: model.Linux, Arch: "x64"},
		Out:      io.Discard,
	}

	if _, err := SetOpenGL(context.Background(), opts, true); err != nil {
		t.Fatal(err)
	}
	got, _ := state.Load()
	if got.Renderer != "opengl" || !opengl.Enabled() {
		t.Fatalf("after on: renderer=%q enabled=%v", got.Renderer, opengl.Enabled())
	}

	if _, err := SetOpenGL(context.Background(), opts, false); err != nil {
		t.Fatal(err)
	}
	got, _ = state.Load()
	if got.Renderer != "" || opengl.Enabled() {
		t.Fatalf("after off: renderer=%q enabled=%v", got.Renderer, opengl.Enabled())
	}
}

func TestChooseFallsBackToPin(t *testing.T) {
	opts := Options{
		Platform: model.Platform{OS: model.Linux, Arch: "x64"},
		Resolver: resolverWithDeadManifest(),
		Source:   "pin-2498",
	}
	got, err := choose(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	if got.Origin != "pin-2498" || got.Version != "0.1.0.2498" {
		t.Fatalf("got %+v", got)
	}
}

func TestManualRequiresHashUnlessInsecure(t *testing.T) {
	opts := Options{ManualURL: "https://example.test/phoenix.distro"}
	if _, err := manualBuild(opts); err == nil {
		t.Fatal("unverified manual URL accepted")
	}
	opts.Insecure = true
	got, err := manualBuild(opts)
	if err != nil {
		t.Fatal(err)
	}
	if got.Origin != "manual" || got.Kind != model.DistroTar {
		t.Fatalf("got %+v", got)
	}
}

func TestManualKindFromExtension(t *testing.T) {
	cases := []struct {
		url  string
		kind model.Kind
	}{
		{"https://x/linux.AppImage", model.AppImage},
		{"https://x/macos.zip", model.MacZip},
		{"https://x/windows-setup.exe", model.WindowsSetup},
		{"https://x/full.distro", model.DistroTar},
	}
	for _, c := range cases {
		got, err := manualBuild(Options{ManualURL: c.url, Insecure: true})
		if err != nil {
			t.Fatal(err)
		}
		if got.Kind != c.kind {
			t.Fatalf("%s: got %v want %v", c.url, got.Kind, c.kind)
		}
	}
}
