package tui

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

type paletteState struct {
	filter  textinput.Model
	items   []action
	matches []int
	cursor  int
}

func newPaletteState() paletteState {
	f := textinput.New()
	f.Prompt = "⌕ "
	f.PromptStyle = styleAccent
	f.Placeholder = tr("What do you want to do?", "O que você quer fazer?")
	f.PlaceholderStyle = styleFaint
	return paletteState{filter: f}
}

func (m *Model) openPalette() {
	m.pal.items = m.actions()
	m.pal.cursor = 0
	m.pal.filter.SetValue("")
	m.pal.filter.Focus()
	m.input.Blur()
	m.overlay = overlayPalette
	m.refilterPalette()
}

func (m *Model) refilterPalette() {
	p := &m.pal
	q := strings.TrimSpace(p.filter.Value())
	p.matches = p.matches[:0]
	if q == "" {
		for i := range p.items {
			p.matches = append(p.matches, i)
		}
	} else {
		titles := make([]string, len(p.items))
		for i, a := range p.items {
			titles[i] = a.title
		}
		p.matches = fuzzyIdx(q, titles)
	}
	if p.cursor >= len(p.matches) {
		p.cursor = max(len(p.matches)-1, 0)
	}
}

func (m *Model) updatePalette(msg tea.KeyMsg) tea.Cmd {
	p := &m.pal
	switch msg.String() {
	case "esc":
		m.closeOverlay()
		return nil
	case "enter":
		if len(p.matches) == 0 {
			return nil
		}
		act := p.items[p.matches[p.cursor]]
		m.closeOverlay()
		return act.run(m)
	case "up", "ctrl+p":
		if p.cursor > 0 {
			p.cursor--
		}
		return nil
	case "down", "ctrl+n":
		if p.cursor < len(p.matches)-1 {
			p.cursor++
		}
		return nil
	}
	var cmd tea.Cmd
	p.filter, cmd = p.filter.Update(msg)
	m.refilterPalette()
	return cmd
}

func (m *Model) viewPalette(w, h int) string {
	p := &m.pal
	inner := panelWidth(w)
	rowW := max(inner-2, 12)
	p.filter.Width = max(inner-4, 1)
	rows := make([]string, 0, len(p.matches))
	for _, i := range p.matches {
		a := p.items[i]
		keys := ""
		if a.keys != "" {
			keys = styleFaint.Render(a.keys)
		}
		gap := max(rowW-lipgloss.Width(a.title)-lipgloss.Width(a.keys)-2, 2)
		rows = append(rows, ansi.Truncate(a.title+strings.Repeat(" ", gap)+keys, max(inner-2, 1), "…"))
	}
	if len(rows) == 0 {
		rows = append(rows, styleMuted.Render(tr("No matching command.", "Nenhum comando com esse nome.")))
	}
	head := headerLine("  "+styleTitle.Render(tr("Commands", "Comandos")), styleMuted.Render(trf("%d commands", "%d comandos", len(p.matches))), inner)
	showFilter := h >= 6
	showHelp := h >= 7
	reserved := 1 + 2
	if showFilter {
		reserved++
	}
	if showHelp {
		reserved++
	}
	body := renderList(rows, p.cursor, min(len(rows), max(h-reserved, 1)), len(p.matches) > 0)
	help := "  " + ansi.Truncate(keyHints("enter", tr("run", "executa"), "esc", tr("close", "fecha")), max(inner-2, 1), "…")
	content := []string{head}
	if showFilter {
		content = append(content, "  "+p.filter.View())
	}
	content = append(content, body)
	if showHelp {
		content = append(content, help)
	}
	return stylePanel.Width(inner + 4).Render(strings.Join(content, "\n"))
}
