package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/winstonajr/mestrion/internal/acp"
	"github.com/winstonajr/mestrion/internal/agent"
)

func TestEnterCompletesFirstSuggestion(t *testing.T) {
	m := New(agent.Claude(), nil, Options{}, nil, nil)
	m.commands = []acp.Command{
		{Name: "skill-alpha", Description: "First skill"},
		{Name: "skill-beta", Description: "Second skill"},
	}
	m.input.SetValue("/skill-")
	m.updateSuggestions()
	if len(m.sugg) != 2 {
		t.Fatalf("suggestions = %d, want 2", len(m.sugg))
	}
	want := "/" + m.sugg[0].Name + " "

	_, cmd := m.handleKey(tea.KeyMsg{Type: tea.KeyEnter})

	if got := m.input.Value(); got != want {
		t.Fatalf("input after Enter = %q, want %q", got, want)
	}
	if cmd != nil {
		t.Fatalf("Enter completion command = %v, want nil", cmd)
	}
	if m.busy {
		t.Fatal("Enter should complete the suggestion, not submit a prompt")
	}
	if len(m.sugg) != 0 {
		t.Fatalf("suggestions after completion = %d, want 0", len(m.sugg))
	}
}
