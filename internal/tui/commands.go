package tui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/winstonajr/mestrion/internal/acp"
)

type action struct {
	slash string
	title string
	keys  string
	run   func(*Model) tea.Cmd
}

var modeLabels = map[string]string{
	"default":      "Perguntar",
	"accept-edits": "Aceitar edições",
	"auto":         "Automático",
	"plan":         "Planejar",
}

func (m *Model) modeLabel(id string) string {
	if l, ok := modeLabels[id]; ok {
		return l
	}
	for _, md := range m.modes {
		if md.ID == id && md.Name != "" {
			return md.Name
		}
	}
	return id
}

func (m *Model) actions() []action {
	acts := []action{
		{"modelo", "Trocar modelo", "ctrl+l", (*Model).openModelPicker},
		{"skills", "Anexar skills", "ctrl+s", func(m *Model) tea.Cmd { m.openPicker(); return nil }},
		{"sessoes", "Retomar sessão", "ctrl+r", (*Model).openSessions},
		{"novo", "Nova sessão", "ctrl+n", (*Model).resetSession},
	}
	for _, md := range m.modes {
		id := md.ID
		acts = append(acts, action{"", "Modo: " + m.modeLabel(id), "shift+tab", func(m *Model) tea.Cmd { return m.setMode(id) }})
	}
	return append(acts,
		action{"pensamentos", "Mostrar ou ocultar pensamentos", "ctrl+t", func(m *Model) tea.Cmd { m.toggleThoughts(); return nil }},
		action{"saidas", "Mostrar ou ocultar saídas das ferramentas", "ctrl+o", func(m *Model) tea.Cmd { m.toggleOutput(); return nil }},
		action{"", "Sair", "ctrl+d", func(*Model) tea.Cmd { return tea.Quit }},
	)
}

func (m *Model) localCommands() []acp.Command {
	var out []acp.Command
	for _, a := range m.actions() {
		if a.slash != "" {
			out = append(out, acp.Command{Name: a.slash, Description: a.title})
		}
	}
	return out
}

func (m *Model) isLocal(name string) bool {
	for _, a := range m.actions() {
		if a.slash == name {
			return true
		}
	}
	return false
}

func (m *Model) toggleThoughts() {
	m.tr.showThought = !m.tr.showThought
	m.tr.invalidate()
	m.refresh()
}

func (m *Model) toggleOutput() {
	m.tr.showOutput = !m.tr.showOutput
	m.tr.invalidate()
	m.refresh()
}

func (m *Model) openSessions() tea.Cmd {
	if m.busy {
		m.flash("Aguarde o turno terminar para trocar de sessão.")
		return nil
	}
	return m.listSessions()
}
