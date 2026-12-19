package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

type themePicker struct {
	cursor int
}

func (m *Model) openThemePicker() {
	for i, theme := range themeChoices {
		if theme.id == m.themeID {
			m.themes.cursor = i
			break
		}
	}
	m.input.Blur()
	m.overlay = overlayThemes
}

func (m *Model) updateThemePicker(msg tea.KeyMsg) {
	switch msg.String() {
	case "esc":
		m.closeOverlay()
	case "up", "ctrl+p":
		if m.themes.cursor > 0 {
			m.themes.cursor--
		}
	case "down", "ctrl+n":
		if m.themes.cursor < len(themeChoices)-1 {
			m.themes.cursor++
		}
	case "enter":
		m.applyTheme(themeChoices[m.themes.cursor].id)
		m.closeOverlay()
	}
}

func (m *Model) applyTheme(id string) {
	if !selectTheme(id) {
		return
	}
	m.themeID = id
	m.updateThemeStyles()
	m.tr.restyle()
	m.refresh()

	var selected themeChoice
	for _, choice := range themeChoices {
		if choice.id == id {
			selected = choice
			break
		}
	}
	if m.opts.SaveTheme != nil {
		if err := m.opts.SaveTheme(id); err != nil {
			m.flash(trf("Theme changed, but could not save the preference: %v", "Tema alterado, mas não foi possível salvar a preferência: %v", err))
			return
		}
	}
	m.flash(trf("Theme: %s", "Tema: %s", selected.name))
}

func (m *Model) updateThemeStyles() {
	m.input.FocusedStyle.Prompt = styleAccent
	m.input.BlurredStyle.Prompt = styleAccent
	m.input.FocusedStyle.Placeholder = styleFaint
	m.input.BlurredStyle.Placeholder = styleFaint
	m.pk.filter.PromptStyle = styleAccent
	m.pk.filter.PlaceholderStyle = styleFaint
	m.pk.name.PromptStyle = styleAccent
	m.pk.name.PlaceholderStyle = styleFaint
	m.pal.filter.PromptStyle = styleAccent
	m.pal.filter.PlaceholderStyle = styleFaint
	m.sessions.filter.PromptStyle = styleAccent
	m.sessions.filter.PlaceholderStyle = styleFaint
	m.agents.filter.PromptStyle = styleAccent
	m.agents.filter.PlaceholderStyle = styleFaint
}

func (m *Model) viewThemePicker(w, h int) string {
	inner := panelWidth(w)
	rows := make([]string, 0, len(themeChoices))
	for i, theme := range themeChoices {
		name := styleBold.Render(theme.name)
		if i == m.themes.cursor {
			name = styleSelected.Render(theme.name)
		}
		if theme.id == m.themeID {
			name += "  " + styleOK.Render(tr("active", "ativo"))
		}
		swatches := lipgloss.NewStyle().Foreground(theme.palette.accent).Render("●") +
			lipgloss.NewStyle().Foreground(theme.palette.secondary).Render("●") +
			lipgloss.NewStyle().Foreground(theme.palette.attention).Render("●")
		row := swatches + " " + name
		if inner >= 60 {
			row += "  " + styleMuted.Render(theme.description())
		}
		rows = append(rows, ansi.Truncate(row, max(inner-2, 1), "…"))
	}
	head := headerLine("  "+styleTitle.Render(tr("Choose a theme", "Escolha um tema")),
		styleMuted.Render(tr("Colors adapt to your terminal", "As cores se adaptam ao terminal")), inner)
	help := "  " + keyHints("enter", tr("apply", "aplicar"), "esc", tr("close", "fechar"))
	showHelp := h >= 6
	reserved := 1 + 2
	if showHelp {
		reserved++
	}
	body := renderList(rows, m.themes.cursor, min(len(rows), max(h-reserved, 1)), true)
	content := []string{head, body}
	if showHelp {
		content = append(content, help)
	}
	return stylePanel.Width(inner + 4).Render(strings.Join(content, "\n"))
}
