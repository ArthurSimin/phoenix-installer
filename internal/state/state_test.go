package state

import "testing"

// isolateState points every platform's state root at a temporary directory.
func isolateState(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dir)
	t.Setenv("HOME", dir)
	t.Setenv("LOCALAPPDATA", dir)
	t.Setenv("APPDATA", dir)
}

func TestSaveLoadRoundTrip(t *testing.T) {
	isolateState(t)
	in := State{
		PhoenixPath:    "/tmp/p",
		PhoenixVersion: "0.1.0.2498",
		SunbirdPath:    "/tmp/s",
		Source:         "pin-2498",
	}
	if err := Save(in); err != nil {
		t.Fatal(err)
	}
	out, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if out != in {
		t.Fatalf("got %+v want %+v", out, in)
	}
}

func TestRendererRoundTrip(t *testing.T) {
	isolateState(t)
	if err := Save(State{PhoenixPath: "/x", Renderer: "opengl"}); err != nil {
		t.Fatal(err)
	}
	got, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if got.Renderer != "opengl" {
		t.Fatalf("Renderer = %q", got.Renderer)
	}
}

func TestNoHardwareVideoRoundTrip(t *testing.T) {
	isolateState(t)
	if err := Save(State{PhoenixPath: "/x", NoHardwareVideo: true}); err != nil {
		t.Fatal(err)
	}
	got, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if !got.NoHardwareVideo {
		t.Fatal("NoHardwareVideo did not round-trip")
	}
}

func TestLoadMissingIsEmpty(t *testing.T) {
	isolateState(t)
	out, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if out != (State{}) {
		t.Fatalf("got %+v", out)
	}
}
