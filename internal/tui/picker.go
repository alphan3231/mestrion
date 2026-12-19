package tui

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

type pickerTab int

const (
	tabSkills pickerTab = iota
	tabPresets
)

type pickerState struct {
	tab     pickerTab
	filter  textinput.Model
	naming  bool
	name    textinput.Model
	cursor  int
	matches []int
	presets []string
}

func newPickerState() pickerState {
	f := textinput.New()
	f.Prompt = "⌕ "
	f.PromptStyle = styleAccent
	f.Placeholder = tr("filter", "filtrar")
	f.PlaceholderStyle = styleFaint
	n := textinput.New()
	n.Prompt = tr("save as  ", "salvar como  ")
	n.PromptStyle = styleAccent
	n.Placeholder = tr("preset name", "nome do preset")
	n.PlaceholderStyle = styleFaint
	n.CharLimit = 40
	return pickerState{filter: f, name: n}
}

func (m *Model) openPicker() {
	m.pk.tab = tabSkills
	m.pk.naming = false
	m.pk.cursor = 0
	m.pk.filter.SetValue("")
	m.pk.filter.Focus()
	m.input.Blur()
	m.overlay = overlaySkills
	m.refilterPicker()
}

func (m *Model) refilterPicker() {
	q := strings.TrimSpace(m.pk.filter.Value())
	m.pk.presets = m.presets.Names()
	m.pk.matches = m.pk.matches[:0]
	if m.pk.tab == tabPresets {
		for i := range m.pk.presets {
			m.pk.matches = append(m.pk.matches, i)
		}
		if q != "" {
			m.pk.matches = fuzzyIdx(q, m.pk.presets)
		}
	} else {
		if q == "" {
			for i := range m.allSkills {
				m.pk.matches = append(m.pk.matches, i)
			}
		} else {
			names := make([]string, len(m.allSkills))
			for i, s := range m.allSkills {
				names[i] = s.Name
			}
			m.pk.matches = fuzzyIdx(q, names)
			if len(m.pk.matches) == 0 {
				for i, s := range m.allSkills {
					names[i] = s.Name + " " + s.Description
				}
				m.pk.matches = fuzzyIdx(q, names)
			}
		}
	}
	if m.pk.cursor >= len(m.pk.matches) {
		m.pk.cursor = max(len(m.pk.matches)-1, 0)
	}
}
func (m *Model) updatePicker(msg tea.KeyMsg) tea.Cmd {
	if m.pk.naming {
		switch msg.String() {
		case "esc":
			m.pk.naming = false
			m.pk.filter.Focus()
		case "enter":
			name := strings.TrimSpace(m.pk.name.Value())
			if name != "" {
				if err := m.presets.Set(name, m.pending); err != nil {
					m.flash(err.Error())
				} else {
					m.flash(trf("Preset %q saved with %d skills.", "Preset %q salvo com %d skills.", name, len(m.pending)))
				}
			}
			m.pk.naming = false
			m.pk.filter.Focus()
			m.refilterPicker()
		default:
			var cmd tea.Cmd
			m.pk.name, cmd = m.pk.name.Update(msg)
			return cmd
		}
		return nil
	}

	switch msg.String() {
	case "esc", "enter":
		if msg.String() == "enter" && m.pk.tab == tabPresets {
			m.applyPreset()
		}
		m.closeOverlay()
		return nil
	case "tab", "shift+tab":
		m.pk.tab = 1 - m.pk.tab
		m.pk.cursor = 0
		m.pk.filter.SetValue("")
		m.refilterPicker()
		return nil
	case "up", "ctrl+p":
		if m.pk.cursor > 0 {
			m.pk.cursor--
		}
		return nil
	case "down", "ctrl+n":
		if m.pk.cursor < len(m.pk.matches)-1 {
			m.pk.cursor++
		}
		return nil
	case " ":
		if m.pk.tab == tabSkills && len(m.pk.matches) > 0 {
			m.togglePending(m.allSkills[m.pk.matches[m.pk.cursor]].Name)
		} else if m.pk.tab == tabPresets {
			m.applyPreset()
		}
		return nil
	case "ctrl+a":
		if len(m.pending) == 0 {
			m.flash(tr("Select skills before saving a preset.", "Selecione skills antes de salvar um preset."))
			return nil
		}
		m.pk.naming = true
		m.pk.name.SetValue("")
		m.pk.name.Focus()
		m.pk.filter.Blur()
		return nil
	case "ctrl+x":
		if m.pk.tab == tabPresets && len(m.pk.matches) > 0 {
			name := m.pk.presets[m.pk.matches[m.pk.cursor]]
			if err := m.presets.Delete(name); err != nil {
				m.flash(err.Error())
			}
			m.refilterPicker()
		} else if m.pk.tab == tabSkills {
			m.pending = nil
		}
		return nil
	}
	var cmd tea.Cmd
	m.pk.filter, cmd = m.pk.filter.Update(msg)
	m.refilterPicker()
	return cmd
}

func (m *Model) applyPreset() {
	if len(m.pk.matches) == 0 {
		return
	}
	name := m.pk.presets[m.pk.matches[m.pk.cursor]]
	before := len(m.pending)
	m.addPending(m.presets.Get(name)...)
	m.flash(trf("Preset %q: %d skills added.", "Preset %q: %d skills adicionadas.", name, len(m.pending)-before))
}

func padRight(s string, width int) string {
	if w := ansi.StringWidth(s); w < width {
		return s + strings.Repeat(" ", width-w)
	}
	return s
}

func tabHeader(tabs []string, active int) string {
	parts := make([]string, len(tabs))
	for i, t := range tabs {
		if i == active {
			parts[i] = styleTitle.Underline(true).Render(t)
		} else {
			parts[i] = styleMuted.Render(t)
		}
	}
	return "  " + strings.Join(parts, "    ")
}

// headerLine joins a left label and right-aligned aside within width.
func headerLine(left, right string, width int) string {
	if right == "" {
		return left
	}
	gap := width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 2 {
		return ansi.Truncate(left, width, "…")
	}
	return left + strings.Repeat(" ", gap) + right
}

func (m *Model) viewPicker(w, h int) string {
	inner := panelWidth(w)
	rowW := max(inner-2, 6)
	tabs := []string{"skills", "presets"}
	active := int(m.pk.tab)
	head := tabHeader(tabs, active)
	count := trf("%d selected", "%d selecionadas", len(m.pending))
	head = headerLine(head, styleMuted.Render(count), inner)

	m.pk.filter.Width = max(inner-4, 1)
	m.pk.name.Width = max(inner-4, 1)
	filterLine := "  " + m.pk.filter.View()
	help := keyHints("space", tr("mark", "marca"), "enter", tr("confirm", "confirma"), "tab", "presets", "ctrl+a", tr("save", "salva"), "ctrl+x", tr("clear", "limpa"), "esc", tr("close", "fecha"))
	if m.pk.tab == tabPresets {
		help = keyHints("enter", tr("apply and close", "aplica e fecha"), "space", tr("apply", "aplica"), "ctrl+x", tr("delete preset", "apaga preset"), "tab", "skills", "esc", tr("close", "fecha"))
	}
	if m.pk.naming {
		filterLine = "  " + m.pk.name.View()
		help = keyHints("enter", tr("save", "salva"), "esc", tr("cancel", "cancela"))
	}
	help = "  " + ansi.Truncate(help, max(inner-2, 10), "…")

	var rows []string
	if m.pk.tab == tabSkills {
		nameW := 0
		for _, s := range m.allSkills {
			nameW = max(nameW, lipgloss.Width(s.Name))
		}
		tagW := 12
		if rowW < 50 {
			tagW = 0
		}
		nameW = min(nameW, 26, max(rowW-tagW-12, 6))
		descW := max(rowW-nameW-tagW-4, 4)
		for _, i := range m.pk.matches {
			s := m.allSkills[i]
			mark := styleFaint.Render("○")
			if contains(m.pending, s.Name) {
				mark = styleAccent.Render("●")
			}
			name := styleBold.Render(padRight(s.Name, nameW))
			desc := padRight(ansi.Truncate(s.Description, descW, "…"), descW)
			tag := ""
			if m.loaded[s.Name] && tagW > 0 {
				tag = padRight(styleOK.Render(tr("✓ loaded", "✓ carregada")), tagW)
			} else if tagW > 0 {
				tag = strings.Repeat(" ", tagW)
			}
			rows = append(rows, mark+" "+name+"  "+styleMuted.Render(desc)+tag)
		}
		if len(rows) == 0 {
			rows = append(rows, styleMuted.Render(tr("No skills found.", "Nenhuma skill encontrada.")))
		}
	} else {
		nameW := 0
		for _, p := range m.pk.presets {
			nameW = max(nameW, lipgloss.Width(p))
		}
		nameW = min(nameW, 26, max(rowW-12, 6))
		for _, i := range m.pk.matches {
			name := m.pk.presets[i]
			list := ansi.Truncate(strings.Join(m.presets.Get(name), ", "), max(rowW-nameW-2, 4), "…")
			rows = append(rows, styleBold.Render(padRight(name, nameW))+"  "+styleMuted.Render(list))
		}
		if len(rows) == 0 {
			rows = append(rows, styleMuted.Render(tr("No presets. Mark skills and press ctrl+a to save.", "Nenhum preset. Marque skills e use ctrl+a para salvar.")))
		}
	}
	for i := range rows {
		rows[i] = ansi.Truncate(rows[i], max(inner-2, 1), "…")
	}
	showFilter := h >= 6
	showHelp := h >= 7
	reserved := 1 + 2
	if showFilter {
		reserved++
	}
	if showHelp {
		reserved++
	}
	listH := min(max(len(rows), 1), max(h-reserved, 1))
	body := renderList(rows, m.pk.cursor, listH, len(m.pk.matches) > 0)
	content := []string{head}
	if showFilter {
		content = append(content, filterLine)
	}
	content = append(content, body)
	if showHelp {
		content = append(content, help)
	}
	return stylePanel.Width(inner + 4).Render(strings.Join(content, "\n"))
}
