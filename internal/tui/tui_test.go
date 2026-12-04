package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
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
	m.cursor = int(Quit)
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("quit should return a command")
	}
}
