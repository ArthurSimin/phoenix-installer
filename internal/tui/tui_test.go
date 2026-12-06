package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/ArthurSimin/phoenix-installer/internal/model"
	"github.com/ArthurSimin/phoenix-installer/internal/run"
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

func TestMenuHidesLinuxTogglesOnNonLinux(t *testing.T) {
	for _, c := range menuChoices(model.Windows) {
		if c == ToggleOpenGL || c == ToggleHWVideo {
			t.Fatalf("%v shown on Windows", c)
		}
	}
	found := map[Choice]bool{}
	for _, c := range menuChoices(model.Linux) {
		found[c] = true
	}
	if !found[ToggleOpenGL] || !found[ToggleHWVideo] {
		t.Fatalf("Linux menu missing toggles: %v", found)
	}
	if !found[FAQ] {
		t.Fatal("FAQ missing from the menu")
	}
}

func TestMenuShowsCompatibilityOptions(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	t.Setenv("LOCALAPPDATA", t.TempDir())
	t.Setenv("APPDATA", t.TempDir())
	m := NewModel(Options{Run: run.Options{Platform: model.Platform{OS: model.Linux}}})
	view := m.View()
	for _, want := range []string{
		"Turn hardware video acceleration off",
		"Use OpenGL renderer",
		"Common problems (Q&A)",
	} {
		if !strings.Contains(view, want) {
			t.Fatalf("menu is missing %q:\n%s", want, view)
		}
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
	if got := m.menuLabel(ToggleOpenGL); got != "Use default renderer (Linux)" {
		t.Fatalf("label = %q", got)
	}
}
