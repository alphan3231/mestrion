package tui

import (
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/winstonajr/mestrion/internal/acp"
)

type levelOption struct {
	label   string
	modelID string
}

type family struct {
	name   string
	levels []levelOption
}

type modelPicker struct {
	fams   []family
	cursor int
	level  []int
	flat   bool
}

var levelRank = map[string]int{"Minimal": 0, "Low": 1, "Medium": 2, "High": 3, "Extra": 4, "Max": 5, "Ultra": 6}

// canonicalLevel normalizes reasoning-level suffixes such as "high",
// "xhigh" or "ultra" to the labels shown in the picker. It reports false
// for parenthesized text that is not a reasoning level (for example
// "Default (recommended)"), so those names stay flat models.
func canonicalLevel(s string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "minimal":
		return "Minimal", true
	case "low":
		return "Low", true
	case "medium", "med":
		return "Medium", true
	case "high":
		return "High", true
	case "xhigh", "extra", "extra high":
		return "Extra", true
	case "max":
		return "Max", true
	case "ultra":
		return "Ultra", true
	}
	return "", false
}

func splitModelName(name string) (fam, level string) {
	i := strings.LastIndex(name, " (")
	if i < 0 || !strings.HasSuffix(name, ")") {
		return name, ""
	}
	level, ok := canonicalLevel(name[i+2 : len(name)-1])
	if !ok {
		return name, ""
	}
	return name[:i], level
}

func buildFamilies(models []acp.Model) []family {
	var fams []family
	idx := map[string]int{}
	for _, md := range models {
		name, level := splitModelName(md.Name)
		i, ok := idx[name]
		if !ok {
			i = len(fams)
			idx[name] = i
			fams = append(fams, family{name: name})
		}
		fams[i].levels = append(fams[i].levels, levelOption{label: level, modelID: md.ModelID})
	}
	for i := range fams {
		lv := fams[i].levels
		sort.SliceStable(lv, func(a, b int) bool { return levelRank[lv[a].label] < levelRank[lv[b].label] })
	}
	return fams
}

func (m *Model) modelName() (fam, level string) {
	for _, md := range m.models {
		if md.ModelID == m.modelID {
			return splitModelName(md.Name)
		}
	}
	return m.modelID, ""
}

func (m *Model) openModelPicker() tea.Cmd {
	if len(m.models) == 0 {
		m.flash(tr("The agent has not reported available models yet.", "O agente ainda não informou os modelos disponíveis."))
		return nil
	}
	curFam, curLevel := m.modelName()
	mp := modelPicker{fams: buildFamilies(m.models)}
	for _, f := range mp.fams {
		for _, l := range f.levels {
			if l.label != "" {
				mp.flat = false
				goto built
			}
		}
	}
	mp.flat = true
built:
	mp.level = make([]int, len(mp.fams))
	for i, f := range mp.fams {
		pick := -1
		for j, l := range f.levels {
			switch {
			case f.name == curFam && l.label == curLevel:
				pick = j
			case pick < 0 && !mp.flat && l.label == curLevel:
				pick = j
			}
		}
		if pick < 0 {
			for j, l := range f.levels {
				if l.label == "High" {
					pick = j
				}
			}
		}
		mp.level[i] = max(pick, 0)
		if f.name == curFam {
			mp.cursor = i
		}
	}
	m.mp = mp
	m.input.Blur()
	m.overlay = overlayModel
	return nil
}

func (m *Model) updateModelPicker(msg tea.KeyMsg) tea.Cmd {
	mp := &m.mp
	f := mp.fams[mp.cursor]
	switch msg.String() {
	case "esc":
		m.closeOverlay()
	case "up", "k":
		if mp.cursor > 0 {
			mp.cursor--
		}
	case "down", "j":
		if mp.cursor < len(mp.fams)-1 {
			mp.cursor++
		}
	case "left", "h":
		if mp.level[mp.cursor] > 0 {
			mp.level[mp.cursor]--
		}
	case "right", "l":
		if mp.level[mp.cursor] < len(f.levels)-1 {
			mp.level[mp.cursor]++
		}
	case "enter":
		id := f.levels[mp.level[mp.cursor]].modelID
		m.closeOverlay()
		return m.setModel(id)
	}
	return nil
}

func (m *Model) viewModelPicker(w, h int) string {
	mp := &m.mp
	inner := panelWidth(w)
	showSubtitle := h >= 5
	showHelp := h >= 7
	reserved := 1 + 2
	if showSubtitle {
		reserved++
	}
	if showHelp {
		reserved++
	}
	rowBudget := max(h-reserved, 1)
	blocks := make([][]string, len(mp.fams))
	for i, f := range mp.fams {
		prefix := "  "
		name := styleBold.Render(f.name)
		if i == mp.cursor {
			prefix = styleAccent.Render("❯ ")
			name = styleSelected.Render(f.name)
		}
		line := prefix + name
		used := f.levels[mp.level[i]].modelID == m.modelID
		if used {
			tag := styleOK.Render(tr("in use", "em uso"))
			if gap := inner - lipgloss.Width(line) - lipgloss.Width(tag) - 2; gap >= 1 {
				line += strings.Repeat(" ", gap) + tag
			}
		}
		if !mp.flat && inner < 60 && f.levels[mp.level[i]].label != "" {
			line += "  " + styleSelected.Render("["+f.levels[mp.level[i]].label+"]")
		}
		blocks[i] = []string{ansi.Truncate(line, max(inner-2, 1), "…")}
		if !mp.flat && inner >= 60 {
			var lv []string
			for j, l := range f.levels {
				if l.label == "" {
					continue
				}
				if j == mp.level[i] {
					lv = append(lv, styleSelected.Render("● "+l.label))
				} else {
					lv = append(lv, styleMuted.Render("○ "+l.label))
				}
			}
			blocks[i] = append(blocks[i], ansi.Truncate("    "+strings.Join(lv, "   "), max(inner-2, 1), "…"))
		}
	}
	start, end, usedRows := mp.cursor, mp.cursor+1, 0
	if len(blocks) > 0 {
		usedRows = min(len(blocks[mp.cursor]), rowBudget)
		for i := mp.cursor - 1; i >= 0; i-- {
			if usedRows+len(blocks[i]) > rowBudget {
				break
			}
			start = i
			usedRows += len(blocks[i])
		}
		for i := mp.cursor + 1; i < len(blocks); i++ {
			if usedRows+len(blocks[i]) > rowBudget {
				break
			}
			end = i + 1
			usedRows += len(blocks[i])
		}
	}
	var lines []string
	for i := start; i < end; i++ {
		block := blocks[i]
		if len(block) > rowBudget {
			block = block[:rowBudget]
		}
		lines = append(lines, block...)
	}
	if len(lines) == 0 {
		lines = append(lines, styleMuted.Render(tr("No models available.", "Nenhum modelo disponível.")))
	}
	helpKeys := []string{"↑ ↓", tr("model", "modelo"), "← →", tr("reasoning", "raciocínio"), "enter", tr("apply", "aplica"), "esc", tr("close", "fecha")}
	if mp.flat {
		helpKeys = []string{"↑ ↓", tr("model", "modelo"), "enter", tr("apply", "aplica"), "esc", tr("close", "fecha")}
	}
	help := ansi.Truncate(keyHints(helpKeys...), max(inner-4, 1), "…")
	subtitle := tr("The reasoning level changes depth and response time.", "O nível de raciocínio muda a profundidade e o tempo de resposta.")
	if mp.flat {
		subtitle = tr("Choose the model used in this session.", "Escolha o modelo usado nesta sessão.")
	}
	content := []string{"  " + styleTitle.Render(tr("Switch model", "Trocar modelo"))}
	if showSubtitle {
		content = append(content, "  "+ansi.Truncate(styleMuted.Render(subtitle), max(inner-4, 1), "…"))
	}
	content = append(content, lines...)
	if showHelp {
		content = append(content, "  "+help)
	}
	return stylePanel.Width(inner + 4).Render(strings.Join(content, "\n"))
}
