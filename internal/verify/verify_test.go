package verify

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckRejectsWrongSizeAndHash(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.bin")
	if err := os.WriteFile(path, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Check(path, 5, ""); err != nil {
		t.Fatal(err)
	}
	if err := Check(path, 4, ""); err == nil {
		t.Fatal("wrong size accepted")
	}
	sum, err := SHA256(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := Check(path, 5, sum); err != nil {
		t.Fatal(err)
	}
	if err := Check(path, 5, strings.Repeat("0", 64)); err == nil {
		t.Fatal("wrong hash accepted")
	}
}
