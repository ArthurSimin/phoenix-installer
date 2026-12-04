package run

import (
	"context"
	"errors"
	"testing"

	"github.com/ArthurSimin/phoenix-installer/internal/model"
	"github.com/ArthurSimin/phoenix-installer/internal/source"
)

func resolverWithDeadManifest() *source.Resolver {
	r := source.New()
	r.Fetch = func(context.Context, string) ([]byte, error) { return nil, errors.New("dead") }
	return r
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
