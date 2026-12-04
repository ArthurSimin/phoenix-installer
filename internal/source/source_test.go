package source

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/ArthurSimin/phoenix-installer/internal/model"
)

func TestPinsCoverSixDesktopTargets(t *testing.T) {
	pins := Pinned2498()
	for _, key := range []string{"linux-x64", "linux-arm64", "win-x64", "win-arm64", "osx-x64", "osx-arm64"} {
		b, ok := pins[key]
		if !ok {
			t.Fatalf("missing %s", key)
		}
		if b.Version != "0.1.0.2498" || len(b.SHA256) != 64 || b.Size <= 0 || b.URL == "" {
			t.Fatalf("bad pin %s: %+v", key, b)
		}
	}
}

func TestCandidatesFallBackWhenJSONDies(t *testing.T) {
	r := New()
	r.Fetch = func(context.Context, string) ([]byte, error) { return nil, errors.New("dead") }
	got, errs := r.Candidates(context.Background(), model.Platform{OS: model.Linux, Arch: "x64"})
	if len(got) == 0 {
		t.Fatal("no fallback candidates")
	}
	if got[0].Origin != "pin-2498" {
		t.Fatalf("first origin = %s", got[0].Origin)
	}
	if len(errs) == 0 {
		t.Fatal("expected recorded fetch errors")
	}
}

func TestCandidatesPreferLiveSunbirdJSON(t *testing.T) {
	r := New()
	r.Fetch = func(context.Context, string) ([]byte, error) {
		return []byte(`{"distros":{"linux-x86_64":{"version":"0.1.0.2498","url":"https://example.test/x","sha256":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","size":1}}}`), nil
	}
	got, _ := r.Candidates(context.Background(), model.Platform{OS: model.Linux, Arch: "x64"})
	if got[0].Origin != "sunbird-pinned" || got[0].URL != "https://example.test/x" {
		t.Fatalf("first = %+v", got[0])
	}
}

func TestArchiveUsesReleaseURL(t *testing.T) {
	r := New()
	r.Fetch = func(context.Context, string) ([]byte, error) { return nil, errors.New("dead") }
	got, _ := r.Candidates(context.Background(), model.Platform{OS: model.Darwin, Arch: "arm64"})
	var found bool
	for _, b := range got {
		if b.Origin == "archive-2498" {
			found = true
			want := "https://github.com/ArthurSimin/phoenix-installer/releases/download/phoenix-2498/osx-arm64.distro"
			if b.URL != want {
				t.Fatalf("url = %s", b.URL)
			}
		}
	}
	if !found {
		t.Fatal("archive candidate missing")
	}
}

func TestDownloadVerifies(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte("hello"))
	}))
	defer srv.Close()

	r := New()
	b := model.Build{
		URL:    srv.URL,
		Size:   5,
		SHA256: "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824",
	}
	dest := filepath.Join(t.TempDir(), "x")
	if err := r.Download(context.Background(), b, dest, nil); err != nil {
		t.Fatal(err)
	}
}

func TestDownloadRejectsBadHash(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte("hello"))
	}))
	defer srv.Close()

	r := New()
	b := model.Build{URL: srv.URL, Size: 5, SHA256: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}
	if err := r.Download(context.Background(), b, filepath.Join(t.TempDir(), "x"), nil); err == nil {
		t.Fatal("bad hash accepted")
	}
}
