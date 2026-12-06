package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/ArthurSimin/phoenix-installer/internal/model"
	"github.com/ArthurSimin/phoenix-installer/internal/run"
	"github.com/ArthurSimin/phoenix-installer/internal/state"
)

func TestMenuMovesAndConfirms(t *testing.T) {
	m := NewModel(Options{})
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyDown})
	if m2.(Model).cursor != 1 {
		t.Fatalf("cursor = %d", m2.(Model).cursor)
	}
	m3, _ := m2.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m3.(Model).choice != InstallPhoenix {
		t.Fatalf("choice = %v", m3.(Model).choice)
	}
}

func TestIntroWarningExact(t *testing.T) {
	if !strings.Contains(NewModel(Options{}).View(), "If you're not a Discord employee you WILL need Sunbird") {
		t.Fatal("warning missing")
	}
}

func TestQuit(t *testing.T) {
	m := NewModel(Options{})
	for i, c := range m.menu() {
		if c == Quit {
			m.cursor = i
		}
	}
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("quit should return a command")
	}
}

func TestMenuShowsAncientPCsOnEveryOS(t *testing.T) {
	for _, os := range []model.OS{model.Linux, model.Windows, model.Darwin} {
		found := map[Choice]bool{}
		for _, c := range menuChoices(os) {
			found[c] = true
		}
		if !found[AncientPCs] {
			t.Fatalf("%s menu is missing Ancient PCs: %v", os, found)
		}
		if !found[FAQ] {
			t.Fatalf("%s menu is missing the FAQ", os)
		}
		for _, c := range []Choice{ToggleOpenGL, ToggleHWVideo, ToggleSoftware, ToggleX11} {
			if found[c] {
				t.Fatalf("%s menu shows %v at the top level", os, c)
			}
		}
	}
}

func TestAncientMenuNavigation(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	m := NewModel(Options{Run: run.Options{Platform: model.Platform{OS: model.Linux}}})
	for i, c := range m.menu() {
		if c == AncientPCs {
			m.cursor = i
		}
	}
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if next.(Model).screen != screenAncient {
		t.Fatalf("Enter on Ancient PCs opened screen %v", next.(Model).screen)
	}
	opened := next.(Model)
	for i, c := range opened.ancient() {
		if c == Back {
			opened.cursor = i
		}
	}
	back, _ := opened.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if back.(Model).screen != screenMenu {
		t.Fatalf("Back returned to screen %v", back.(Model).screen)
	}
}

func TestAncientMenuShowsLinuxOptions(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	t.Setenv("LOCALAPPDATA", t.TempDir())
	t.Setenv("APPDATA", t.TempDir())
	m := NewModel(Options{Run: run.Options{Platform: model.Platform{OS: model.Linux}}})
	m.screen = screenAncient
	view := m.View()
	for _, want := range []string{
		"Software rendering",
		"Force X11",
		"OpenGL renderer",
		"hardware video acceleration",
		"alternatives",
	} {
		if !strings.Contains(view, want) {
			t.Fatalf("Ancient PCs menu is missing %q:\n%s", want, view)
		}
	}
}

func TestAncientMenuExplainsOtherPlatforms(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	t.Setenv("LOCALAPPDATA", t.TempDir())
	t.Setenv("APPDATA", t.TempDir())
	windows := NewModel(Options{Run: run.Options{Platform: model.Platform{OS: model.Windows}}})
	windows.screen = screenAncient
	if view := windows.View(); !strings.Contains(view, "automatic") || !strings.Contains(view, "WARP") || !strings.Contains(view, "X11") {
		t.Fatalf("Windows explanation is incomplete:\n%s", view)
	}
	mac := NewModel(Options{Run: run.Options{Platform: model.Platform{OS: model.Darwin}}})
	mac.screen = screenAncient
	if view := mac.View(); !strings.Contains(view, "Metal") || !strings.Contains(view, "X11") {
		t.Fatalf("macOS explanation is incomplete:\n%s", view)
	}
}

func TestMenuShowsHardwareVideoState(t *testing.T) {
	m := Model{noHWVideo: true}
	if got := m.menuLabel(ToggleHWVideo); got != "Turn hardware video acceleration on" {
		t.Fatalf("label = %q", got)
	}
}

func TestMenuShowsOpenGLState(t *testing.T) {
	m := Model{renderer: "opengl"}
	if got := m.menuLabel(ToggleOpenGL); got != "Use default renderer" {
		t.Fatalf("label = %q", got)
	}
}

func TestStatusLineTracksAncientSwitches(t *testing.T) {
	s := state.State{
		PhoenixPath:    "/x/phoenix",
		PhoenixVersion: "0.1.0.2498",
		SunbirdPath:    "/x/sunbird",
		SoftwareGL:     true,
	}
	got := statusLine(s)
	for _, want := range []string{"0.1.0.2498", "Sunbird ready", "CPU rendering"} {
		if !strings.Contains(got, want) {
			t.Fatalf("status %q is missing %q", got, want)
		}
	}
	s.SoftwareGL = false
	s.ForceX11 = true
	got = statusLine(s)
	if strings.Contains(got, "CPU rendering") || !strings.Contains(got, "X11") {
		t.Fatalf("status did not switch to X11: %q", got)
	}
}

func TestMenuShowsAncientState(t *testing.T) {
	m := Model{softwareGL: true}
	if got := m.menuLabel(ToggleSoftware); got != "Turn software rendering off" {
		t.Fatalf("software label = %q", got)
	}
	m = Model{forceX11: true}
	if got := m.menuLabel(ToggleX11); got != "Use Wayland again (X11 off)" {
		t.Fatalf("X11 label = %q", got)
	}
}
