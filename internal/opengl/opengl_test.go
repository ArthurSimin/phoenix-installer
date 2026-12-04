package opengl

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEnableWritesWrapper(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	real := "/opt/Phoenix App/discord_phoenix.appimage"
	if err := Enable(real); err != nil {
		t.Fatal(err)
	}
	p := WrapperPath()
	if p != filepath.Join(home, ".local", "bin", "discord-phoenix-opengl") {
		t.Fatalf("path = %q", p)
	}
	info, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o755 {
		t.Fatalf("mode = %v", info.Mode().Perm())
	}
	body, _ := os.ReadFile(p)
	for _, want := range []string{
		"VK_ICD_FILENAMES=/dev/null",
		"VK_DRIVER_FILES=/dev/null",
		"VK_LOADER_DRIVERS_DISABLE='*'",
		"Phoenix is missing at",
		"exec '/opt/Phoenix App/discord_phoenix.appimage' \"$@\"",
	} {
		if !strings.Contains(string(body), want) {
			t.Fatalf("wrapper missing %q:\n%s", want, body)
		}
	}
}

func TestDisableAndLaunchPath(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	if Enabled() {
		t.Fatal("precondition: not enabled")
	}
	real := "/x/phoenix.appimage"
	if LaunchPath(real) != real {
		t.Fatalf("LaunchPath should return real when off")
	}
	if err := Enable(real); err != nil {
		t.Fatal(err)
	}
	if !Enabled() {
		t.Fatal("Enabled should be true")
	}
	if LaunchPath(real) != WrapperPath() {
		t.Fatalf("LaunchPath should return the wrapper when on")
	}
	if err := Disable(); err != nil {
		t.Fatal(err)
	}
	if Enabled() {
		t.Fatal("Enabled should be false after Disable")
	}
	if err := Disable(); err != nil {
		t.Fatalf("Disable on a missing wrapper should not error: %v", err)
	}
}

func TestQuoteEscapesSingleQuote(t *testing.T) {
	got := Content("/tmp/it's here/appimage")
	if !strings.Contains(got, `'/tmp/it'\''s here/appimage'`) {
		t.Fatalf("not shell-quoted: %s", got)
	}
}
