package launcher

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestContentSwitches(t *testing.T) {
	real := "/opt/Phoenix App/discord_phoenix.appimage"
	execLine := `exec '/opt/Phoenix App/discord_phoenix.appimage' "$@"`

	cases := []struct {
		name    string
		opts    Options
		want    []string
		notWant []string
	}{
		{
			name:    "opengl",
			opts:    Options{OpenGL: true},
			want:    []string{"VK_ICD_FILENAMES=/dev/null", "VK_LOADER_DRIVERS_DISABLE='*'", execLine},
			notWant: []string{"DISCORD_DESKTOP_VIDEO"},
		},
		{
			name:    "no hardware video",
			opts:    Options{NoHardwareVideo: true},
			want:    []string{"DISCORD_DESKTOP_VIDEO_FORCE_UNSUPPORTED=1", "DISCORD_DESKTOP_VIDEO_READBACK=1", execLine},
			notWant: []string{"VK_ICD_FILENAMES"},
		},
		{
			name: "both",
			opts: Options{OpenGL: true, NoHardwareVideo: true},
			want: []string{"VK_ICD_FILENAMES=/dev/null", "DISCORD_DESKTOP_VIDEO_FORCE_UNSUPPORTED=1", execLine},
		},
		{
			name:    "software rendering",
			opts:    Options{SoftwareGL: true},
			want:    []string{"VK_ICD_FILENAMES=/dev/null", "LIBGL_ALWAYS_SOFTWARE=1", execLine},
			notWant: []string{"WINIT_UNIX_BACKEND", "DISCORD_DESKTOP_VIDEO"},
		},
		{
			name:    "force x11",
			opts:    Options{ForceX11: true},
			want:    []string{"VK_ICD_FILENAMES=/dev/null", "unset WAYLAND_DISPLAY", "WINIT_UNIX_BACKEND=x11", "GDK_BACKEND=x11", execLine},
			notWant: []string{"LIBGL_ALWAYS_SOFTWARE", "DISCORD_DESKTOP_VIDEO"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body := Content(real, tc.opts)
			for _, want := range tc.want {
				if !strings.Contains(body, want) {
					t.Fatalf("missing %q:\n%s", want, body)
				}
			}
			for _, notWant := range tc.notWant {
				if strings.Contains(body, notWant) {
					t.Fatalf("unexpected %q:\n%s", notWant, body)
				}
			}
			if !strings.Contains(body, "Phoenix is missing at") {
				t.Fatalf("missing guard:\n%s", body)
			}
		})
	}
}

func TestEnableWritesLauncherAndForwardsLegacy(t *testing.T) {
	if !Applies() {
		t.Skip("Linux launcher layout")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	bin := filepath.Join(home, ".local", "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	legacy := filepath.Join(bin, "discord-phoenix-opengl")
	if err := os.WriteFile(legacy, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := Enable("/x/phoenix.appimage", Options{NoHardwareVideo: true}); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(Path())
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o755 {
		t.Fatalf("mode = %v", info.Mode().Perm())
	}
	forward, err := os.ReadFile(legacy)
	if err != nil {
		t.Fatalf("legacy launcher was removed: %v", err)
	}
	if !strings.Contains(string(forward), "exec '"+Path()+"'") {
		t.Fatalf("legacy launcher does not forward to the new one:\n%s", forward)
	}
	if !Enabled() {
		t.Fatal("Enabled should be true")
	}
}

func TestEnableRequiresHome(t *testing.T) {
	if !Applies() {
		t.Skip("Linux launcher layout")
	}
	t.Setenv("HOME", "")
	if err := Enable("/x/phoenix.appimage", Options{OpenGL: true}); err == nil {
		t.Fatal("Enable should fail when the home directory is unknown")
	}
}

func TestDisableRemovesEverything(t *testing.T) {
	if !Applies() {
		t.Skip("Linux launcher layout")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	if err := Enable("/x/phoenix.appimage", Options{OpenGL: true}); err != nil {
		t.Fatal(err)
	}
	if err := Disable(); err != nil {
		t.Fatal(err)
	}
	if Enabled() {
		t.Fatal("Enabled should be false after Disable")
	}
	if err := Disable(); err != nil {
		t.Fatalf("Disable on a missing launcher should not error: %v", err)
	}
}

func TestLaunchPath(t *testing.T) {
	if !Applies() {
		t.Skip("Linux launcher layout")
	}
	t.Setenv("HOME", t.TempDir())
	real := "/x/phoenix.appimage"
	if LaunchPath(real) != real {
		t.Fatal("LaunchPath should return real when disabled")
	}
	if err := Enable(real, Options{OpenGL: true}); err != nil {
		t.Fatal(err)
	}
	if LaunchPath(real) != Path() {
		t.Fatal("LaunchPath should return the launcher when enabled")
	}
}

func TestIsLauncher(t *testing.T) {
	if !Applies() {
		t.Skip("Linux launcher layout")
	}
	t.Setenv("HOME", t.TempDir())
	if !IsLauncher(Path()) {
		t.Fatal("Path is not reported as a launcher")
	}
	if !IsLauncher(LegacyPaths()[0]) {
		t.Fatal("legacy path is not reported as a launcher")
	}
	if IsLauncher("/x/phoenix.appimage") {
		t.Fatal("a real artifact is reported as a launcher")
	}
}

func TestLaunchPathFallsBackToLegacy(t *testing.T) {
	if !Applies() {
		t.Skip("Linux launcher layout")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	real := "/x/phoenix.appimage"
	bin := filepath.Join(home, ".local", "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	legacy := filepath.Join(bin, "discord-phoenix-opengl")
	if err := os.WriteFile(legacy, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := LaunchPath(real); got != legacy {
		t.Fatalf("LaunchPath = %q, want the legacy launcher %q", got, legacy)
	}
}

func TestQuoteEscapesSingleQuote(t *testing.T) {
	got := Content("/tmp/it's here/appimage", Options{})
	if !strings.Contains(got, `'/tmp/it'\''s here/appimage'`) {
		t.Fatalf("not shell-quoted: %s", got)
	}
}
