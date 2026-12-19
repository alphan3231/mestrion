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

var levelRank = map[string]int{"Low": 0, "Medium": 1, "High": 2, "Extra": 3}

func levelLabel(s string) string {
	if s == "XHigh" {
		return "Extra"
	}
	return s
}

func splitModelName(name string) (fam, level string) {
	i := strings.LastIndex(name, " (")
	if i < 0 || !strings.HasSuffix(name, ")") {
		return name, ""
	}
	return name[:i], levelLabel(name[i+2 : len(name)-1])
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
		m.flash("O agente ainda não informou os modelos disponíveis.")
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
	visible := max((h-7)/2, 1)
	start := 0
	if mp.cursor >= visible {
		start = mp.cursor - visible + 1
	}
	end := min(start+visible, len(mp.fams))
	var lines []string
	for i := start; i < end; i++ {
		f := mp.fams[i]
		prefix := "  "
		name := styleBold.Render(f.name)
		if i == mp.cursor {
			prefix = styleAccent.Render("❯ ")
			name = styleSelected.Render(f.name)
		}
		line := prefix + name
		used := f.levels[mp.level[i]].modelID == m.modelID
		if used {
			tag := styleOK.Render("em uso")
			if gap := inner - lipgloss.Width(line) - lipgloss.Width(tag); gap >= 2 {
				line += strings.Repeat(" ", gap) + tag
			}
		}
		lines = append(lines, line)

		if mp.flat {
			continue
		}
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
		levels := "    " + strings.Join(lv, "   ")
		lines = append(lines, ansi.Truncate(levels, inner, "…"))
	}
	if len(lines) == 0 {
		lines = append(lines, styleMuted.Render("Nenhum modelo disponível."))
	}
	helpKeys := []string{"↑ ↓", "modelo", "← →", "raciocínio", "enter", "aplica", "esc", "fecha"}
	if mp.flat {
		helpKeys = []string{"↑ ↓", "modelo", "enter", "aplica", "esc", "fecha"}
	}
	help := ansi.Truncate(keyHints(helpKeys...), inner, "…")
	subtitle := "O nível de raciocínio muda a profundidade e o tempo de resposta."
	if mp.flat {
		subtitle = "Escolha o modelo usado nesta sessão."
	}
	content := []string{
		"  " + styleTitle.Render("Trocar modelo"),
		"  " + ansi.Truncate(styleMuted.Render(subtitle), inner-2, "…"),
		"",
	}
	content = append(content, lines...)
	content = append(content, "", "  "+help)
	return stylePanel.Width(inner + 4).Render(strings.Join(content, "\n"))
}
