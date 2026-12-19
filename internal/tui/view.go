package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/viewport"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func (m *Model) chromeHeight() int {
	h := 1 + 1 + m.input.Height() + 1
	h += len(m.sugg)
	if len(m.pending) > 0 {
		h++
	}
	if m.overlay == overlayPermission && len(m.perms) > 0 {
		h += lipgloss.Height(m.viewPermission(m.width))
	}
	return h
}

func (m *Model) layout() {
	if m.width == 0 {
		return
	}
	m.input.SetWidth(m.width - 2)
	vh := max(m.height-m.chromeHeight(), 3)
	if !m.ready {
		m.vp = viewport.New(m.width, vh)
		m.vp.KeyMap = viewport.KeyMap{}
		m.vp.MouseWheelDelta = 3
		m.ready = true
	} else {
		m.vp.Width, m.vp.Height = m.width, vh
	}
	m.tr.setWidth(m.width)
	m.refresh()
}

// refresh re-renders the transcript, following the bottom only when the user
// has not scrolled up.
func (m *Model) refresh() {
	if !m.ready {
		return
	}
	follow := m.vp.AtBottom()
	m.vp.SetContent(m.tr.render())
	if follow {
		m.vp.GotoBottom()
	}
}

func (m *Model) View() string {
	if !m.ready {
		return "\n  Conectando ao agy…"
	}
	var b strings.Builder
	b.WriteString(m.header())
	b.WriteString("\n")

	switch m.overlay {
	case overlaySkills:
		b.WriteString(m.viewPicker(m.width, m.vp.Height))
	case overlaySessions:
		b.WriteString(m.viewSessions(m.width, m.vp.Height))
	default:
		b.WriteString(m.vp.View())
	}
	b.WriteString("\n")

	if m.overlay == overlayPermission && len(m.perms) > 0 {
		b.WriteString(m.viewPermission(m.width))
		b.WriteString("\n")
	}
	for i, s := range m.sugg {
		prefix := "  "
		name := "/" + s.Name
		if i == m.suggIdx {
			prefix = styleAccent.Render("› ")
			name = styleSelected.Render(name)
		}
		tag := ""
		if m.isSkill(s.Name) {
			tag = styleOK.Render(" skill")
		}
		desc := styleMuted.Render(ansi.Truncate(s.Description, max(m.width-len(s.Name)-14, 0), "…"))
		b.WriteString(prefix + name + tag + "  " + desc + "\n")
	}
	if len(m.pending) > 0 {
		chips := make([]string, len(m.pending))
		for i, n := range m.pending {
			chips[i] = styleChip.Render(n)
		}
		line := styleMuted.Render("  na próxima mensagem: ") + strings.Join(chips, " ")
		b.WriteString(ansi.Truncate(line, m.width, "…") + "\n")
	}
	b.WriteString(styleFaint.Render(strings.Repeat("─", m.width)))
	b.WriteString("\n")
	b.WriteString(m.input.View())
	b.WriteString("\n")
	b.WriteString(m.statusBar())
	return b.String()
}

func (m *Model) header() string {
	left := styleTitle.Render("orbita") + "  " + styleMuted.Render(shortPath(m.opts.Cwd))
	title := m.title
	if title == "" && m.sessionID == "" {
		title = "abrindo sessão…"
	}
	right := styleMuted.Render(title)
	gap := m.width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 2 {
		return ansi.Truncate(left+"  "+right, m.width, "…")
	}
	return left + strings.Repeat(" ", gap) + right
}

func (m *Model) statusBar() string {
	var parts []string
	if m.busy {
		parts = append(parts, styleWarn.Render("trabalhando "+elapsed(time.Since(m.started)))+styleFaint.Render(" esc cancela"))
	}
	if m.notice != "" {
		parts = append(parts, styleAccent.Render(m.notice))
	}
	model := m.model
	if m.effort != "" {
		model += " (" + m.effort + ")"
	}
	if model != "" {
		parts = append(parts, "modelo "+model)
	}
	if m.mode != "" {
		parts = append(parts, "modo "+m.mode+styleFaint.Render(" shift+tab"))
	}
	if m.size > 0 {
		parts = append(parts, fmt.Sprintf("contexto %.0f%%", float64(m.used)*100/float64(m.size)))
	}
	if !m.busy && m.notice == "" {
		parts = append(parts, styleFaint.Render("ctrl+s skills  ctrl+r sessões  ctrl+n nova"))
	}
	return ansi.Truncate(styleStatus.Render("  "+strings.Join(parts, "   ")), m.width, "…")
}
