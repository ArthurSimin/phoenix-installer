package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/ArthurSimin/phoenix-installer/internal/model"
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

func TestMenuHidesOpenGLOnNonLinux(t *testing.T) {
	for _, c := range menuChoices(model.Windows) {
		if c == ToggleOpenGL {
			t.Fatal("ToggleOpenGL shown on Windows")
		}
	}
	found := false
	for _, c := range menuChoices(model.Linux) {
		if c == ToggleOpenGL {
			found = true
		}
	}
	if !found {
		t.Fatal("ToggleOpenGL missing on Linux")
	}
}

func TestMenuShowsOpenGLState(t *testing.T) {
	m := Model{renderer: "opengl"}
	if got := m.menuLabel(ToggleOpenGL); got != "Use default renderer (Linux)" {
		t.Fatalf("label = %q", got)
	}
}
