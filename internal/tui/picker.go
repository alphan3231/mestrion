package tui

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/sahilm/fuzzy"

	"github.com/win/orbita/internal/acp"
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
	f.Prompt = "filtro: "
	f.PromptStyle = styleMuted
	n := textinput.New()
	n.Prompt = "nome do preset: "
	n.PromptStyle = styleAccent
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

func fuzzyIdx(q string, list []string) []int {
	res := fuzzy.Find(q, list)
	out := make([]int, len(res))
	for i, r := range res {
		out[i] = r.Index
	}
	return out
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
					m.flash(fmt.Sprintf("Preset %q salvo com %d skills.", name, len(m.pending)))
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
			m.flash("Selecione skills antes de salvar um preset.")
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
	m.flash(fmt.Sprintf("Preset %q: %d skills adicionadas.", name, len(m.pending)-before))
}

func (m *Model) viewPicker(w, h int) string {
	inner := max(w-4, 20)
	tabs := []string{"skills", "presets"}
	for i, t := range tabs {
		if pickerTab(i) == m.pk.tab {
			tabs[i] = styleSelected.Render("[" + t + "]")
		} else {
			tabs[i] = styleMuted.Render(" " + t + " ")
		}
	}
	head := strings.Join(tabs, " ") + "   " + styleMuted.Render(fmt.Sprintf("%d selecionadas", len(m.pending)))

	var help string
	if m.pk.tab == tabSkills {
		help = "espaço marca   enter confirma   tab presets   ctrl+a salva preset   ctrl+x limpa   esc fecha"
	} else {
		help = "enter aplica e fecha   espaço aplica   ctrl+x apaga preset   tab skills"
	}
	filterLine := m.pk.filter.View()
	if m.pk.naming {
		filterLine = m.pk.name.View()
	}

	listH := max(h-6, 3)
	var rows []string
	if m.pk.tab == tabSkills {
		for _, i := range m.pk.matches {
			s := m.allSkills[i]
			mark := "[ ]"
			if contains(m.pending, s.Name) {
				mark = styleAccent.Render("[x]")
			}
			tag := ""
			if m.loaded[s.Name] {
				tag = styleOK.Render(" carregada")
			}
			name := styleBold.Render(s.Name)
			desc := styleMuted.Render(ansi.Truncate(s.Description, max(inner-len(s.Name)-18, 0), "…"))
			rows = append(rows, mark+" "+name+tag+"  "+desc)
		}
		if len(rows) == 0 {
			rows = append(rows, styleMuted.Render("Nenhuma skill encontrada."))
		}
	} else {
		for _, i := range m.pk.matches {
			name := m.pk.presets[i]
			list := strings.Join(m.presets.Get(name), ", ")
			rows = append(rows, styleBold.Render(name)+"  "+styleMuted.Render(ansi.Truncate(list, max(inner-len(name)-4, 0), "…")))
		}
		if len(rows) == 0 {
			rows = append(rows, styleMuted.Render("Nenhum preset. Marque skills e use ctrl+a para salvar."))
		}
	}
	body := renderList(rows, m.pk.cursor, listH, len(m.pk.matches) > 0)
	content := strings.Join([]string{head, filterLine, body, styleFaint.Render(ansi.Truncate(help, inner, "…"))}, "\n")
	return stylePanel.Width(inner + 2).Height(max(h-2, 3)).Render(content)
}

// renderList draws rows with a cursor marker, scrolling to keep it visible.
func renderList(rows []string, cursor, height int, selectable bool) string {
	start := 0
	if cursor >= height {
		start = cursor - height + 1
	}
	end := min(start+height, len(rows))
	out := make([]string, 0, height)
	for i := start; i < end; i++ {
		prefix := "  "
		if selectable && i == cursor {
			prefix = styleAccent.Render("› ")
		}
		out = append(out, prefix+rows[i])
	}
	return strings.Join(out, "\n")
}

type sessionState struct {
	filter  textinput.Model
	all     []acp.SessionInfo
	matches []int
	cursor  int
}

func newSessionState() sessionState {
	f := textinput.New()
	f.Prompt = "filtro: "
	f.PromptStyle = styleMuted
	return sessionState{filter: f}
}

func (s *sessionState) open(list []acp.SessionInfo, cwd string) {
	sort.SliceStable(list, func(i, j int) bool {
		a, b := list[i].Cwd == cwd, list[j].Cwd == cwd
		if a != b {
			return a
		}
		return list[i].UpdatedAt > list[j].UpdatedAt
	})
	s.all = list
	s.cursor = 0
	s.filter.SetValue("")
	s.filter.Focus()
	s.refilter()
}

func (s *sessionState) refilter() {
	q := strings.TrimSpace(s.filter.Value())
	s.matches = s.matches[:0]
	if q == "" {
		for i := range s.all {
			s.matches = append(s.matches, i)
		}
	} else {
		keys := make([]string, len(s.all))
		for i, x := range s.all {
			keys[i] = x.Title + " " + x.Cwd
		}
		s.matches = fuzzyIdx(q, keys)
	}
	if s.cursor >= len(s.matches) {
		s.cursor = max(len(s.matches)-1, 0)
	}
}

func (m *Model) updateSessions(msg tea.KeyMsg) tea.Cmd {
	s := &m.sessions
	switch msg.String() {
	case "esc":
		m.closeOverlay()
		if m.sessionID == "" {
			return m.newSession()
		}
		return nil
	case "enter":
		if len(s.matches) == 0 {
			return nil
		}
		info := s.all[s.matches[s.cursor]]
		m.closeOverlay()
		return m.loadSession(info.SessionID, info.Cwd)
	case "up", "ctrl+p":
		if s.cursor > 0 {
			s.cursor--
		}
		return nil
	case "down", "ctrl+n":
		if s.cursor < len(s.matches)-1 {
			s.cursor++
		}
		return nil
	}
	var cmd tea.Cmd
	s.filter, cmd = s.filter.Update(msg)
	s.refilter()
	return cmd
}

func (m *Model) viewSessions(w, h int) string {
	inner := max(w-4, 20)
	s := &m.sessions
	head := styleTitle.Render("Retomar sessão") + "   " + styleMuted.Render(fmt.Sprintf("%d sessões", len(s.all)))
	var rows []string
	for _, i := range s.matches {
		x := s.all[i]
		title := x.Title
		if title == "" {
			title = x.SessionID
		}
		when := relTime(x.UpdatedAt)
		where := ""
		if x.Cwd != m.opts.Cwd {
			where = "  " + shortPath(x.Cwd)
		}
		meta := styleMuted.Render(when + where)
		rows = append(rows, ansi.Truncate(title, max(inner-len(when)-len(where)-6, 10), "…")+"  "+meta)
	}
	if len(rows) == 0 {
		rows = append(rows, styleMuted.Render("Nenhuma sessão encontrada."))
	}
	body := renderList(rows, s.cursor, max(h-6, 3), len(s.matches) > 0)
	help := styleFaint.Render("enter retoma   setas navegam   esc fecha")
	content := strings.Join([]string{head, s.filter.View(), body, help}, "\n")
	return stylePanel.Width(inner + 2).Height(max(h-2, 3)).Render(content)
}

func relTime(ts string) string {
	t, err := time.Parse(time.RFC3339, ts)
	if err != nil {
		return ts
	}
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "agora"
	case d < time.Hour:
		return fmt.Sprintf("há %d min", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("há %d h", int(d.Hours()))
	case d < 30*24*time.Hour:
		return fmt.Sprintf("há %d dias", int(d.Hours()/24))
	}
	return t.Local().Format("02/01/2006")
}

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

func (m *Model) viewPermission(w int) string {
	inner := max(w-4, 20)
	req := m.perms[0].Params
	title := req.ToolCall.Title
	if title == "" {
		title = req.ToolCall.ToolCallID
	}
	lines := []string{
		styleWarn.Render("O agente pede permissão") + "  " + styleMuted.Render(req.ToolCall.Kind),
		ansi.Truncate(strings.ReplaceAll(title, "\n", " "), inner, "…"),
		"",
	}
	for i, o := range req.Options {
		st := styleBold
		if strings.HasPrefix(o.Kind, "reject") {
			st = styleErr
		}
		lines = append(lines, fmt.Sprintf("%s %s", styleAccent.Render(fmt.Sprintf("%d", i+1)), st.Render(o.Name)))
	}
	more := ""
	if n := len(m.perms) - 1; n > 0 {
		more = fmt.Sprintf("   +%d na fila", n)
	}
	lines = append(lines, "", styleFaint.Render("número escolhe   y permite uma vez   n rejeita   esc cancela"+more))
	return stylePanel.Width(inner + 2).Render(strings.Join(lines, "\n"))
}
