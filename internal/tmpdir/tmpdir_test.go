package tmpdir

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCandidatesOrder(t *testing.T) {
	root := t.TempDir()
	override := filepath.Join(root, "override")
	cache := filepath.Join(root, "cache")
	home := filepath.Join(root, "home")
	realTmp := filepath.Join(root, "tmp")

	t.Setenv("PHOENIX_INSTALLER_TMP", override)
	t.Setenv("TMPDIR", realTmp)
	t.Setenv("XDG_CACHE_HOME", cache)
	t.Setenv("HOME", home)

	got := Candidates()
	want := []string{
		override,
		realTmp,
		filepath.Join(cache, "phoenix-installer"),
		filepath.Join(home, ".cache", "phoenix-installer"),
		filepath.Join(home, ".phoenix-installer"),
	}
	if len(got) != len(want) {
		t.Fatalf("Candidates() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Candidates()[%d] = %q, want %q (all: %v)", i, got[i], want[i], got)
		}
	}
}

func TestBaseWithPrefersRoom(t *testing.T) {
	root := t.TempDir()
	t.Setenv("PHOENIX_INSTALLER_TMP", "")
	t.Setenv("TMPDIR", filepath.Join(root, "tmp"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(root, "cache"))
	t.Setenv("HOME", filepath.Join(root, "home"))

	// With no space requirement the first candidate wins, as long as it is
	// writable (this is the "tmp first" behaviour).
	if got := BaseWith(0); got != filepath.Join(root, "tmp") {
		t.Fatalf("BaseWith(0) = %q, want the temp directory", got)
	}
}

func TestBaseWithFallbackWhenNothingFits(t *testing.T) {
	root := t.TempDir()
	t.Setenv("PHOENIX_INSTALLER_TMP", "")
	t.Setenv("TMPDIR", filepath.Join(root, "tmp"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(root, "cache"))
	t.Setenv("HOME", filepath.Join(root, "home"))

	got := BaseWith(1 << 62)
	if got == "" {
		t.Fatal("BaseWith returned an empty directory")
	}
	if _, err := os.Stat(got); err != nil {
		if !os.IsNotExist(err) {
			t.Fatalf("BaseWith returned %q: %v", got, err)
		}
	}
	if err := os.MkdirAll(got, 0o755); err != nil {
		t.Fatalf("fallback %q is not usable: %v", got, err)
	}
}

func TestNewCreatesUnderBase(t *testing.T) {
	root := t.TempDir()
	t.Setenv("PHOENIX_INSTALLER_TMP", "")
	t.Setenv("TMPDIR", filepath.Join(root, "tmp"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(root, "cache"))
	t.Setenv("HOME", filepath.Join(root, "home"))

	dir, err := New("phoenix-test-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	if filepath.Dir(dir) != Base() {
		t.Fatalf("New created %q outside Base() %q", dir, Base())
	}
	if _, err := os.Stat(dir); err != nil {
		t.Fatal(err)
	}
}
