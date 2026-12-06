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
	if got := launchPathFor(state.State{PhoenixPath: real, SoftwareGL: true}); got != launcher.Path() {
		t.Fatalf("software-gl = %q", got)
	}
	if got := launchPathFor(state.State{PhoenixPath: real, ForceX11: true}); got != launcher.Path() {
		t.Fatalf("force-x11 = %q", got)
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

func TestAncientTogglesAreMutuallyExclusive(t *testing.T) {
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

	if _, err := SetSoftwareGL(context.Background(), opts, true); err != nil {
		t.Fatal(err)
	}
	got, _ := state.Load()
	if !got.SoftwareGL || got.ForceX11 || !launcher.Enabled() {
		t.Fatalf("after software on: %+v enabled=%v", got, launcher.Enabled())
	}
	body, _ := os.ReadFile(launcher.Path())
	if !strings.Contains(string(body), "LIBGL_ALWAYS_SOFTWARE=1") {
		t.Fatalf("launcher missing software rendering:\n%s", body)
	}

	if _, err := SetForceX11(context.Background(), opts, true); err != nil {
		t.Fatal(err)
	}
	got, _ = state.Load()
	if got.SoftwareGL || !got.ForceX11 {
		t.Fatalf("after X11 on: %+v", got)
	}
	body, _ = os.ReadFile(launcher.Path())
	if !strings.Contains(string(body), "WINIT_UNIX_BACKEND=x11") || strings.Contains(string(body), "LIBGL_ALWAYS_SOFTWARE") {
		t.Fatalf("launcher has the wrong switches:\n%s", body)
	}

	if _, err := SetForceX11(context.Background(), opts, false); err != nil {
		t.Fatal(err)
	}
	got, _ = state.Load()
	if got.ForceX11 || launcher.Enabled() {
		t.Fatalf("after X11 off: %+v enabled=%v", got, launcher.Enabled())
	}
}

func TestAncientOptionsOnOtherPlatforms(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	ctx := context.Background()

	windows := Options{Platform: model.Platform{OS: model.Windows, Arch: "x64"}, Out: io.Discard}
	if _, err := SetSoftwareGL(ctx, windows, true); err != nil {
		t.Fatalf("Windows software rendering should be automatic, not an error: %v", err)
	}
	s, _ := state.Load()
	if s.SoftwareGL {
		t.Fatal("Windows automatic rendering should not set the Linux launcher switch")
	}
	if _, err := SetOpenGL(ctx, windows, true); err == nil {
		t.Fatal("OpenGL mode should be rejected on Windows")
	}
	if _, err := SetForceX11(ctx, windows, true); err == nil {
		t.Fatal("X11 should be rejected on Windows")
	}

	mac := Options{Platform: model.Platform{OS: model.Darwin, Arch: "arm64"}, Out: io.Discard}
	if _, err := SetSoftwareGL(ctx, mac, true); err == nil {
		t.Fatal("software rendering should be rejected on macOS")
	}
	if _, err := SetForceX11(ctx, mac, true); err == nil {
		t.Fatal("X11 should be rejected on macOS")
	}
}

func TestInstallExplainsAutomaticWindowsRendering(t *testing.T) {
	var out strings.Builder
	st := state.State{}
	err := applyCompatOptions(
		model.Platform{OS: model.Windows, Arch: "x64"},
		Options{SoftwareGL: true},
		&out,
		&st,
	)
	if err != nil {
		t.Fatal(err)
	}
	if st.SoftwareGL {
		t.Fatal("Windows automatic rendering must not turn on the Linux launcher switch")
	}
	if !strings.Contains(out.String(), "WARP") {
		t.Fatalf("no explanation printed: %q", out.String())
	}
}

func TestInstallRejectsBothAncientModes(t *testing.T) {
	err := applyCompatOptions(
		model.Platform{OS: model.Linux, Arch: "x64"},
		Options{SoftwareGL: true, ForceX11: true},
		io.Discard,
		&state.State{},
	)
	if err == nil {
		t.Fatal("both software rendering and X11 should be rejected")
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
