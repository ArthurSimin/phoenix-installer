package gui

import (
	"testing"

	"github.com/ArthurSimin/phoenix-installer/internal/model"
	"github.com/ArthurSimin/phoenix-installer/internal/state"
)

func TestStatusLabel(t *testing.T) {
	cases := []struct {
		name      string
		installed string
		supported string
		want      string
	}{
		{"not installed", "", "0.1.0.2498", "not installed"},
		{"no supported version", "0.1.0.2498", "", "installed"},
		{"up to date", "0.1.0.2498", "0.1.0.2498", "Up to date"},
		{"older", "0.1.0.2383", "0.1.0.2498", "older than Sunbird"},
		{"newer", "2.0.2", "0.1.0.2498", "newer than Sunbird"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := statusLabel(state.State{PhoenixVersion: tc.installed}, tc.supported)
			if got != tc.want {
				t.Fatalf("statusLabel = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestStatusLabelWithoutVersion(t *testing.T) {
	if got := statusLabel(state.State{PhoenixPath: "/x/phoenix.appimage"}, "0.1.0.2498"); got != "installed" {
		t.Fatalf("statusLabel = %q, want installed", got)
	}
	if got := statusLabel(state.State{}, "0.1.0.2498"); got != "not installed" {
		t.Fatalf("statusLabel = %q, want not installed", got)
	}
}

func TestSupportedLabel(t *testing.T) {
	if got := supportedLabel(""); got != "unknown" {
		t.Fatalf("supportedLabel(\"\") = %q", got)
	}
	if got := supportedLabel("0.1.0.2498"); got != "0.1.0.2498" {
		t.Fatalf("supportedLabel = %q", got)
	}
}

func TestSourceDetail(t *testing.T) {
	b := model.Build{
		Version: "0.1.0.2498",
		URL:     "https://development.dl2.discordapp.net/distro/app/stable/linux/x86_64/0.1.0/full.distro",
		Kind:    model.DistroTar,
	}
	got := sourceDetail(b)
	want := "0.1.0.2498  \u2022  development.dl2.discordapp.net  \u2022  distro package"
	if got != want {
		t.Fatalf("sourceDetail = %q, want %q", got, want)
	}
}

func TestKindName(t *testing.T) {
	cases := map[model.Kind]string{
		model.AppImage:     "AppImage",
		model.WindowsSetup: "Windows installer",
		model.MacZip:       "macOS zip",
		model.DistroTar:    "distro package",
	}
	for kind, want := range cases {
		if got := kindName(kind); got != want {
			t.Fatalf("kindName(%v) = %q, want %q", kind, got, want)
		}
	}
}

func TestHumanBytes(t *testing.T) {
	cases := map[int64]string{
		0:        "0 B",
		512:      "512 B",
		1024:     "1.0 KB",
		1536:     "1.5 KB",
		1048576:  "1.0 MB",
		13631488: "13.0 MB",
	}
	for n, want := range cases {
		if got := humanBytes(n); got != want {
			t.Fatalf("humanBytes(%d) = %q, want %q", n, got, want)
		}
	}
}
