package source

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/ArthurSimin/phoenix-installer/internal/model"
)

// Progress reports bytes downloaded and the expected total (0 if unknown).
type Progress func(done, total int64)

// Download fetches b to dest, verifying size and SHA-256 before the final
// rename. A failed check leaves no file at dest.
func (r *Resolver) Download(ctx context.Context, b model.Build, dest string, progress Progress) error {
	if err := checkURL(b.URL); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, b.URL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 phoenix-installer")

	client := &http.Client{Timeout: 0}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s returned HTTP %d", b.URL, resp.StatusCode)
	}

	total := b.Size
	if total <= 0 {
		total = resp.ContentLength
	}

	tmp := dest + ".part"
	_ = os.Remove(tmp)
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	ok := false
	defer func() {
		f.Close()
		if !ok {
			_ = os.Remove(tmp)
		}
	}()

	hash := sha256.New()
	buf := make([]byte, 1<<20)
	var done int64
	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			if _, err := f.Write(buf[:n]); err != nil {
				return err
			}
			hash.Write(buf[:n])
			done += int64(n)
			if progress != nil {
				progress(done, total)
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return readErr
		}
	}

	if total > 0 && done != total {
		return fmt.Errorf("download ended at %d bytes, expected %d", done, total)
	}
	got := hex.EncodeToString(hash.Sum(nil))
	if b.SHA256 != "" && !strings.EqualFold(got, b.SHA256) {
		return fmt.Errorf("SHA-256 mismatch: got %s, expected %s", got, strings.ToLower(b.SHA256))
	}

	if err := f.Sync(); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp, dest); err != nil {
		return err
	}
	ok = true
	return nil
}

func checkURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return err
	}
	if u.Scheme == "https" {
		return nil
	}
	if u.Scheme == "http" && (u.Hostname() == "127.0.0.1" || u.Hostname() == "localhost") {
		return nil
	}
	return fmt.Errorf("refusing non-HTTPS download: %s", raw)
}
