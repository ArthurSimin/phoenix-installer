package run

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ArthurSimin/phoenix-installer/internal/launcher"
	"github.com/ArthurSimin/phoenix-installer/internal/model"
	"github.com/ArthurSimin/phoenix-installer/internal/source"
	"github.com/ArthurSimin/phoenix-installer/internal/state"
)

func TestLaunchPathFor(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	real := "/x/phoenix.appimage"
	if got := launchPathFor(state.State{PhoenixPath: real}); got != real {
		t.Fatalf("default = %q", got)
	}
	if err := launcher.Enable(real, launcher.Options{OpenGL: true}); err != nil {
		t.Fatal(err)
	}
	if got := launchPathFor(state.State{PhoenixPath: real, Renderer: "opengl"}); got != launcher.Path() {
		t.Fatalf("opengl = %q", got)
	}
	if got := launchPathFor(state.State{PhoenixPath: real, NoHardwareVideo: true}); got != launcher.Path() {
		t.Fatalf("no-hw-video = %q", got)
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
	if got.Renderer != "opengl" || !launcher.Enabled() {
		t.Fatalf("after on: renderer=%q enabled=%v", got.Renderer, launcher.Enabled())
	}

	if _, err := SetOpenGL(context.Background(), opts, false); err != nil {
		t.Fatal(err)
	}
	got, _ = state.Load()
	if got.Renderer != "" || launcher.Enabled() {
		t.Fatalf("after off: renderer=%q enabled=%v", got.Renderer, launcher.Enabled())
	}
}

func TestSetHardwareVideoTogglesState(t *testing.T) {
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

	if _, err := SetHardwareVideo(context.Background(), opts, false); err != nil {
		t.Fatal(err)
	}
	got, _ := state.Load()
	if !got.NoHardwareVideo || !launcher.Enabled() {
		t.Fatalf("after off: state=%v enabled=%v", got.NoHardwareVideo, launcher.Enabled())
	}
	body, _ := os.ReadFile(launcher.Path())
	if !strings.Contains(string(body), "DISCORD_DESKTOP_VIDEO_FORCE_UNSUPPORTED=1") {
		t.Fatalf("launcher missing the video switch:\n%s", body)
	}

	if _, err := SetHardwareVideo(context.Background(), opts, true); err != nil {
		t.Fatal(err)
	}
	got, _ = state.Load()
	if got.NoHardwareVideo || launcher.Enabled() {
		t.Fatalf("after on: state=%v enabled=%v", got.NoHardwareVideo, launcher.Enabled())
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
