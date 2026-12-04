package model

import "testing"

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"0.1.0.2498", "0.1.0.2498", 0},
		{"0.1.0.2383", "0.1.0.2498", -1},
		{"2.0.2", "0.1.0.2498", 1},
		{"v0.1.0.2498", "0.1.0.2498", 0},
		{"nope", "0.1.0.2498", 0},
	}
	for _, c := range cases {
		if got := CompareVersions(c.a, c.b); got != c.want {
			t.Fatalf("%s vs %s: got %d want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestBuildKey(t *testing.T) {
	cases := []struct {
		build Build
		want  string
	}{
		{Build{OS: Linux, Arch: "x64"}, "linux-x64"},
		{Build{OS: Windows, Arch: "arm64"}, "win-arm64"},
		{Build{OS: Darwin, Arch: "arm64"}, "osx-arm64"},
	}
	for _, c := range cases {
		if got := c.build.Key(); got != c.want {
			t.Fatalf("got %q want %q", got, c.want)
		}
	}
}

func TestDetect(t *testing.T) {
	p, err := Detect()
	if err != nil {
		t.Fatal(err)
	}
	if p.Arch != "x64" && p.Arch != "arm64" {
		t.Fatalf("bad arch %q", p.Arch)
	}
}
