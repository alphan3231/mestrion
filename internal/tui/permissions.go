package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func (m *Model) updatePermission(msg tea.KeyMsg) tea.Cmd {
	if len(m.perms) == 0 {
		m.closeOverlay()
		return nil
	}
	opts := m.perms[0].Params.Options
	k := msg.String()
	switch k {
	case "esc":
		return m.answerPermission("")
	case "y", "enter":
		for _, o := range opts {
			if o.Kind == "allow_once" {
				return m.answerPermission(o.OptionID)
			}
		}
	case "n":
		for _, o := range opts {
			if o.Kind == "reject_once" {
				return m.answerPermission(o.OptionID)
			}
		}
	}
	if len(k) == 1 && k[0] >= '1' && k[0] <= '9' {
		if i := int(k[0] - '1'); i < len(opts) {
			return m.answerPermission(opts[i].OptionID)
		}
	}
	return nil
}

// answerPermission replies to the oldest request; an empty option cancels it.
func (m *Model) answerPermission(optionID string) tea.Cmd {
	if len(m.perms) == 0 {
		m.closeOverlay()
		return nil
	}
	req := m.perms[0]
	m.perms = m.perms[1:]
	var err error
	if optionID == "" {
		err = m.client.CancelPermission(req.ID)
	} else {
		err = m.client.SelectPermission(req.ID, optionID)
	}
	if len(m.perms) == 0 {
		m.closeOverlay()
	}
	if err != nil {
		return func() tea.Msg { return opErrMsg{err} }
	}
	return nil
}

func (m *Model) viewPermission(w, h int) string {
	inner := panelWidth(w)
	req := m.perms[0].Params
	title := strings.ReplaceAll(req.ToolCall.Title, "\n", " ")
	if title == "" {
		title = req.ToolCall.ToolCallID
	}
	head := headerLine("  "+styleWarn.Bold(true).Render(tr("Permission required", "Permissão necessária")), styleMuted.Render(req.ToolCall.Kind), inner)
	lines := []string{head, "  " + ansi.Truncate(title, max(inner-4, 1), "…")}
	opts := req.Options
	rows := max(h-5, 1)
	showMore := len(opts) > rows
	if showMore && rows > 1 {
		rows--
	}
	for i, o := range opts[:min(len(opts), rows)] {
		glyph, glyphStyle := "•", styleMuted
		nameStyle := styleBold
		switch {
		case strings.HasPrefix(o.Kind, "allow"):
			glyph, glyphStyle = "✓", styleOK
		case strings.HasPrefix(o.Kind, "reject"):
			glyph, glyphStyle, nameStyle = "✗", styleErr, styleErr
		}
		line := fmt.Sprintf("%s %s %s", styleKey.Render(fmt.Sprintf("%d", i+1)), glyphStyle.Render(glyph), nameStyle.Render(o.Name))
		lines = append(lines, ansi.Truncate("  "+line, max(inner-4, 1), "…"))
	}
	if showMore {
		lines = append(lines, ansi.Truncate(styleFaint.Render(trf("… %d more options; use 1–9 to choose.", "… mais %d opções; use 1–9 para escolher.", len(opts)-rows)), max(inner-2, 1), "…"))
	}
	if h >= 6 {
		help := keyHints("1-9", tr("choose", "escolhe"), "y", tr("allow once", "permite uma vez"), "n", tr("reject", "rejeita"), "esc", tr("cancel", "cancela"))
		if n := len(m.perms) - 1; n > 0 {
			help += "   " + styleFaint.Render(trf("+%d queued", "+%d na fila", n))
		}
		lines = append(lines, "  "+ansi.Truncate(help, max(inner-4, 1), "…"))
	}
	return stylePanel.BorderForeground(colorSol).Width(inner + 4).Render(strings.Join(lines, "\n"))
}
