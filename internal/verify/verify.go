// Package verify checks downloaded artifacts before they are used.
package verify

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"strings"
)

// SHA256 returns the lowercase hex digest of a file.
func SHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// Check verifies a file's size and SHA-256. A zero size or empty digest skips
// that check; anything present must match exactly.
func Check(path string, size int64, digest string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if info.IsDir() {
		return fmt.Errorf("%s is a directory", path)
	}
	if size > 0 && info.Size() != size {
		return fmt.Errorf("size mismatch: got %d bytes, expected %d", info.Size(), size)
	}
	if digest == "" {
		return nil
	}

	got, err := SHA256(path)
	if err != nil {
		return err
	}
	if !strings.EqualFold(got, digest) {
		return fmt.Errorf("SHA-256 mismatch: got %s, expected %s", got, strings.ToLower(digest))
	}
	return nil
}
