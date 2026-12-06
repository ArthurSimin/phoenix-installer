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

func TestEnableWritesLauncherAndRemovesLegacy(t *testing.T) {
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
	if _, err := os.Stat(legacy); !os.IsNotExist(err) {
		t.Fatalf("legacy launcher not removed: %v", err)
	}
	if !Enabled() {
		t.Fatal("Enabled should be true")
	}
}

func TestDisableRemovesEverything(t *testing.T) {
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

func TestLaunchPathFallsBackToLegacy(t *testing.T) {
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
