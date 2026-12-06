package compat

import (
	"testing"

	"github.com/ArthurSimin/phoenix-installer/internal/model"
)

func TestLinuxSupportsEverySwitch(t *testing.T) {
	for _, option := range []Option{OpenGL, HardwareVideo, SoftwareGL, ForceX11} {
		got := For(model.Linux, option)
		if got.Availability != Available {
			t.Fatalf("%s on Linux = %v, want Available", option, got.Availability)
		}
		if got.Note == "" {
			t.Fatalf("%s has no note", option)
		}
	}
}

func TestWindowsSoftwareRenderingIsAutomatic(t *testing.T) {
	got := For(model.Windows, SoftwareGL)
	if got.Availability != Automatic {
		t.Fatalf("software rendering on Windows = %v, want Automatic", got.Availability)
	}
	if got.Note == "" {
		t.Fatal("automatic software rendering has no note")
	}
}

func TestUnsupportedSwitchesSayWhy(t *testing.T) {
	cases := []struct {
		os     model.OS
		option Option
	}{
		{model.Windows, OpenGL},
		{model.Windows, ForceX11},
		{model.Darwin, OpenGL},
		{model.Darwin, SoftwareGL},
		{model.Darwin, ForceX11},
		{model.Windows, HardwareVideo},
		{model.Darwin, HardwareVideo},
	}
	for _, tc := range cases {
		got := For(tc.os, tc.option)
		if got.Availability != Unavailable {
			t.Fatalf("%s on %s = %v, want Unavailable", tc.option, tc.os, got.Availability)
		}
		if got.Note == "" {
			t.Fatalf("%s on %s has no reason", tc.option, tc.os)
		}
	}
}
