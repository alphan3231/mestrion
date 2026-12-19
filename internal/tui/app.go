package tui

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/win/orbita/internal/acp"
	"github.com/win/orbita/internal/skills"
)

type overlay int

const (
	overlayNone overlay = iota
	overlaySkills
	overlaySessions
	overlayPermission
)

type Options struct {
	Cwd      string
	ResumeID string
	Pick     bool
	Continue bool
	Model    string
	Mode     string
	Preset   string
	Dark     bool
}

type Model struct {
	client  *acp.Client
	opts    Options
	presets *skills.Presets

	sessionID string
	title     string
	model     string
	effort    string
	mode      string
	modes     []acp.Mode
	used      int64
	size      int64

	commands   []acp.Command
	allSkills  []skills.Skill
	skillIndex map[string]skills.Skill
	pending    []string
	loaded     map[string]bool

	tr       *transcript
	vp       viewport.Model
	input    textarea.Model
	ready    bool
	width    int
	height   int
	busy     bool
	started  time.Time
	quitArm  bool
	notice   string
	sugg     []acp.Command
	suggIdx  int
	overlay  overlay
	pk       pickerState
	sessions sessionState
	perms    []acp.PermissionEvent
}

func New(client *acp.Client, opts Options, all []skills.Skill, presets *skills.Presets) *Model {
	ta := textarea.New()
	ta.Placeholder = "Mensagem. /skill anexa skills, ctrl+s abre o seletor"
	ta.ShowLineNumbers = false
	ta.Prompt = "  "
	ta.CharLimit = 0
	ta.SetHeight(3)
	ta.KeyMap.InsertNewline = key.NewBinding(key.WithKeys("alt+enter", "ctrl+j"))
	ta.FocusedStyle.CursorLine = ta.FocusedStyle.CursorLine.UnsetBackground()
	ta.FocusedStyle.Placeholder = styleFaint
	ta.Focus()

	idx := make(map[string]skills.Skill, len(all))
	for _, s := range all {
		idx[s.Name] = s
	}
	m := &Model{
		client:     client,
		opts:       opts,
		presets:    presets,
		allSkills:  all,
		skillIndex: idx,
		loaded:     map[string]bool{},
		tr:         newTranscript(opts.Dark),
		input:      ta,
		pk:         newPickerState(),
		sessions:   newSessionState(),
	}
	if opts.Preset != "" {
		m.addPending(presets.Get(opts.Preset)...)
	}
	return m
}

type (
	eventMsg     struct{ ev acp.Event }
	eventsClosed struct{}
	sessionMsg   struct {
		state  acp.SessionState
		loaded bool
		err    error
	}
	sessionsListMsg struct {
		list []acp.SessionInfo
		err  error
	}
	promptDoneMsg struct {
		res acp.PromptResult
		err error
	}
	opErrMsg     struct{ err error }
	tickMsg      struct{}
	quitResetMsg struct{}
)

func (m *Model) waitEvent() tea.Cmd {
	ch := m.client.Events()
	return func() tea.Msg {
		ev, ok := <-ch
		if !ok {
			return eventsClosed{}
		}
		return eventMsg{ev}
	}
}

func (m *Model) Init() tea.Cmd {
	cmds := []tea.Cmd{m.waitEvent(), textarea.Blink}
	switch {
	case m.opts.ResumeID != "":
		cmds = append(cmds, m.loadSession(m.opts.ResumeID, m.opts.Cwd))
	case m.opts.Continue || m.opts.Pick:
		cmds = append(cmds, m.listSessions())
	default:
		cmds = append(cmds, m.newSession())
	}
	return tea.Batch(cmds...)
}

func (m *Model) newSession() tea.Cmd {
	c, cwd := m.client, m.opts.Cwd
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		st, err := c.NewSession(ctx, cwd)
		return sessionMsg{state: st, err: err}
	}
}

func (m *Model) loadSession(id, cwd string) tea.Cmd {
	m.tr.reset()
	m.loaded = map[string]bool{}
	m.sessionID = id
	m.title = ""
	m.refresh()
	c := m.client
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		st, err := c.LoadSession(ctx, id, cwd)
		return sessionMsg{state: st, loaded: true, err: err}
	}
}

func (m *Model) listSessions() tea.Cmd {
	c := m.client
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		list, err := c.ListSessions(ctx)
		return sessionsListMsg{list: list, err: err}
	}
}

func (m *Model) applySessionOptions() tea.Cmd {
	c, sid, model, mode := m.client, m.sessionID, m.opts.Model, m.opts.Mode
	m.opts.Model, m.opts.Mode = "", ""
	if model == "" && mode == "" {
		return nil
	}
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if model != "" {
			if err := c.SetModel(ctx, sid, model); err != nil {
				return opErrMsg{err}
			}
		}
		if mode != "" {
			if err := c.SetMode(ctx, sid, mode); err != nil {
				return opErrMsg{err}
			}
		}
		return nil
	}
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.layout()
		return m, nil
	case eventMsg:
		m.handleEvent(msg.ev)
		return m, m.waitEvent()
	case eventsClosed:
		return m, nil
	case sessionMsg:
		return m, m.handleSession(msg)
	case sessionsListMsg:
		return m, m.handleSessionsList(msg)
	case promptDoneMsg:
		m.busy = false
		m.tr.finalize()
		switch {
		case msg.err != nil:
			m.tr.error("Erro no turno: " + msg.err.Error())
		case msg.res.StopReason == "cancelled":
			m.tr.info("Turno cancelado.")
		case msg.res.StopReason != "" && msg.res.StopReason != "end_turn":
			m.tr.info("Turno encerrado: " + msg.res.StopReason)
		}
		m.refresh()
		return m, nil
	case opErrMsg:
		if msg.err != nil {
			m.tr.error(msg.err.Error())
			m.refresh()
		}
		return m, nil
	case tickMsg:
		if m.busy {
			return m, tick()
		}
		return m, nil
	case quitResetMsg:
		m.quitArm = false
		m.notice = ""
		return m, nil
	case tea.MouseMsg:
		var cmd tea.Cmd
		m.vp, cmd = m.vp.Update(msg)
		return m, cmd
	case tea.KeyMsg:
		return m.handleKey(msg)
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func tick() tea.Cmd {
	return tea.Tick(time.Second, func(time.Time) tea.Msg { return tickMsg{} })
}

func (m *Model) handleSession(msg sessionMsg) tea.Cmd {
	if msg.err != nil {
		m.tr.error("Falha ao abrir sessão: " + msg.err.Error())
		m.refresh()
		return nil
	}
	m.sessionID = msg.state.SessionID
	if s := msg.state.Models; s != nil && m.model == "" {
		m.model = s.CurrentModelID
	}
	if s := msg.state.Modes; s != nil {
		m.mode = s.CurrentModeID
		m.modes = s.AvailableModes
	}
	m.tr.finalize()
	if msg.loaded {
		m.markReplayedSkills()
		m.tr.info("Sessão retomada.")
	}
	m.refresh()
	return m.applySessionOptions()
}

func (m *Model) markReplayedSkills() {
	for _, e := range m.tr.entries {
		for _, s := range e.skills {
			m.loaded[s] = true
		}
	}
}

func (m *Model) handleSessionsList(msg sessionsListMsg) tea.Cmd {
	if msg.err != nil {
		m.tr.error("Falha ao listar sessões: " + msg.err.Error())
		m.refresh()
		if m.sessionID == "" {
			return m.newSession()
		}
		return nil
	}
	if m.opts.Continue {
		m.opts.Continue = false
		for _, s := range msg.list {
			if s.Cwd == m.opts.Cwd {
				return m.loadSession(s.SessionID, s.Cwd)
			}
		}
		m.tr.info("Nenhuma sessão anterior neste diretório; iniciando uma nova.")
		return m.newSession()
	}
	m.sessions.open(msg.list, m.opts.Cwd)
	m.overlay = overlaySessions
	m.input.Blur()
	return nil
}

func (m *Model) handleEvent(ev acp.Event) {
	switch ev := ev.(type) {
	case acp.UpdateEvent:
		if ev.SessionID != "" && m.sessionID != "" && ev.SessionID != m.sessionID {
			return
		}
		m.applyUpdate(ev.Update)
	case acp.PermissionEvent:
		m.perms = append(m.perms, ev)
		m.overlay = overlayPermission
		m.input.Blur()
	case acp.ExitEvent:
		m.busy = false
		text := "O agy encerrou a conexão."
		if ev.Err != nil {
			text += " " + ev.Err.Error()
		}
		m.tr.error(text)
	}
	m.refresh()
}

func (m *Model) applyUpdate(u acp.SessionUpdate) {
	switch u.Kind {
	case "available_commands_update":
		m.commands = u.AvailableCommands
	case "config_option_update":
		m.applyConfig(u.ConfigOptions)
	case "current_mode_update":
		m.mode = u.CurrentModeID
	case "session_info_update":
		if u.Title != "" {
			m.title = u.Title
		}
	case "usage_update":
		m.used, m.size = u.Used, u.Size
	default:
		m.tr.apply(u)
	}
}

func (m *Model) applyConfig(opts []acp.ConfigOption) {
	for _, o := range opts {
		name := o.CurrentValue
		for _, v := range o.Options {
			if v.Value == o.CurrentValue {
				name = v.Name
			}
		}
		switch o.ID {
		case "model":
			m.model = name
		case "thought_level":
			m.effort = name
		case "mode":
			m.mode = o.CurrentValue
		}
	}
}

func (m *Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.String() == "ctrl+c" {
		return m.handleCtrlC()
	}
	if m.overlay != overlayNone {
		var cmd tea.Cmd
		switch m.overlay {
		case overlaySkills:
			cmd = m.updatePicker(msg)
		case overlaySessions:
			cmd = m.updateSessions(msg)
		case overlayPermission:
			cmd = m.updatePermission(msg)
		}
		m.layout()
		return m, cmd
	}

	switch msg.String() {
	case "ctrl+d":
		if strings.TrimSpace(m.input.Value()) == "" {
			return m, tea.Quit
		}
	case "esc":
		if len(m.sugg) > 0 {
			m.sugg = nil
			return m, nil
		}
		if m.busy {
			m.cancelTurn()
		}
		return m, nil
	case "ctrl+s":
		m.openPicker()
		return m, nil
	case "ctrl+r":
		if m.busy {
			m.flash("Aguarde o turno terminar para trocar de sessão.")
			return m, nil
		}
		return m, m.listSessions()
	case "ctrl+n":
		if m.busy {
			return m, nil
		}
		m.tr.reset()
		m.loaded = map[string]bool{}
		m.title = ""
		m.refresh()
		return m, m.newSession()
	case "ctrl+t":
		m.tr.showThought = !m.tr.showThought
		m.tr.invalidate()
		m.refresh()
		return m, nil
	case "ctrl+o":
		m.tr.showOutput = !m.tr.showOutput
		m.tr.invalidate()
		m.refresh()
		return m, nil
	case "shift+tab":
		return m, m.cycleMode()
	case "pgup":
		m.vp.HalfViewUp()
		return m, nil
	case "pgdown":
		m.vp.HalfViewDown()
		return m, nil
	case "tab":
		if len(m.sugg) > 0 {
			m.completeSuggestion()
		}
		return m, nil
	case "up", "down":
		if len(m.sugg) > 0 {
			if msg.String() == "up" {
				m.suggIdx = (m.suggIdx - 1 + len(m.sugg)) % len(m.sugg)
			} else {
				m.suggIdx = (m.suggIdx + 1) % len(m.sugg)
			}
			return m, nil
		}
	case "enter":
		return m, m.submit()
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	m.updateSuggestions()
	m.layout()
	return m, cmd
}

func (m *Model) handleCtrlC() (tea.Model, tea.Cmd) {
	if m.overlay == overlayPermission {
		return m, m.answerPermission("")
	}
	if m.overlay != overlayNone {
		m.closeOverlay()
		return m, nil
	}
	if m.busy {
		m.cancelTurn()
		return m, nil
	}
	if m.input.Value() != "" {
		m.input.Reset()
		m.updateSuggestions()
		return m, nil
	}
	if m.quitArm {
		return m, tea.Quit
	}
	m.quitArm = true
	m.notice = "Pressione ctrl+c de novo para sair."
	return m, tea.Tick(2*time.Second, func(time.Time) tea.Msg { return quitResetMsg{} })
}

func (m *Model) flash(s string) {
	m.notice = s
}

func (m *Model) cancelTurn() {
	if m.sessionID == "" {
		return
	}
	if err := m.client.Cancel(m.sessionID); err != nil {
		m.tr.error("Falha ao cancelar: " + err.Error())
	}
	m.notice = "Cancelando…"
}

func (m *Model) cycleMode() tea.Cmd {
	if len(m.modes) == 0 || m.sessionID == "" {
		return nil
	}
	next := m.modes[0].ID
	for i, md := range m.modes {
		if md.ID == m.mode {
			next = m.modes[(i+1)%len(m.modes)].ID
		}
	}
	m.mode = next
	c, sid := m.client, m.sessionID
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		return opErrMsg{c.SetMode(ctx, sid, next)}
	}
}

func (m *Model) closeOverlay() {
	m.overlay = overlayNone
	m.input.Focus()
	m.layout()
}

func (m *Model) addPending(names ...string) {
	for _, n := range names {
		if _, ok := m.skillIndex[n]; ok && !contains(m.pending, n) {
			m.pending = append(m.pending, n)
		}
	}
}

func (m *Model) togglePending(name string) {
	for i, n := range m.pending {
		if n == name {
			m.pending = append(m.pending[:i], m.pending[i+1:]...)
			return
		}
	}
	m.pending = append(m.pending, name)
}

// extractSkills removes `/skill` tokens that name a known skill from the
// message, returning the remaining text and the skill names found.
func (m *Model) extractSkills(text string) (string, []string) {
	var found []string
	var kept []string
	for _, line := range strings.Split(text, "\n") {
		words := strings.Fields(line)
		var rest []string
		for _, w := range words {
			if name, ok := strings.CutPrefix(w, "/"); ok {
				if _, isSkill := m.skillIndex[name]; isSkill {
					found = append(found, name)
					continue
				}
			}
			rest = append(rest, w)
		}
		if len(words) == 0 || len(rest) > 0 {
			kept = append(kept, strings.Join(rest, " "))
		}
	}
	return strings.TrimSpace(strings.Join(kept, "\n")), found
}

func (m *Model) submit() tea.Cmd {
	raw := strings.TrimSpace(m.input.Value())
	if raw == "" && len(m.pending) == 0 {
		return nil
	}
	if m.busy {
		m.flash("O agente ainda está trabalhando. esc cancela o turno.")
		return nil
	}
	if m.sessionID == "" {
		m.flash("Sessão ainda não está pronta.")
		return nil
	}
	text, inline := m.extractSkills(raw)
	m.addPending(inline...)

	var attach []skills.Skill
	var names []string
	for _, n := range m.pending {
		names = append(names, n)
		if !m.loaded[n] {
			attach = append(attach, m.skillIndex[n])
		}
	}
	blocks, err := skills.Blocks(attach)
	if err != nil {
		m.tr.error(err.Error())
		m.refresh()
		return nil
	}
	if text == "" {
		text = "Skills carregadas. Aguarde minha próxima instrução."
	}
	blocks = append(blocks, acp.TextBlock(text))
	for _, s := range attach {
		m.loaded[s.Name] = true
	}

	m.tr.addUser(text, names)
	m.pending = nil
	m.input.Reset()
	m.sugg = nil
	m.busy = true
	m.started = time.Now()
	m.notice = ""
	m.layout()
	m.vp.GotoBottom()

	c, sid := m.client, m.sessionID
	return tea.Batch(tick(), func() tea.Msg {
		res, err := c.Prompt(context.Background(), sid, blocks)
		return promptDoneMsg{res: res, err: err}
	})
}

func (m *Model) updateSuggestions() {
	m.sugg = nil
	val := m.input.Value()
	if val == "" || strings.HasSuffix(val, " ") || strings.HasSuffix(val, "\n") {
		return
	}
	fields := strings.Fields(val)
	tok := fields[len(fields)-1]
	prefix, ok := strings.CutPrefix(tok, "/")
	if !ok {
		return
	}
	var exact bool
	for _, c := range m.commands {
		if strings.HasPrefix(c.Name, prefix) {
			m.sugg = append(m.sugg, c)
			exact = exact || c.Name == prefix
		}
	}
	if exact && len(m.sugg) == 1 {
		m.sugg = nil
	}
	if len(m.sugg) > 6 {
		m.sugg = m.sugg[:6]
	}
	if m.suggIdx >= len(m.sugg) {
		m.suggIdx = 0
	}
}

func (m *Model) completeSuggestion() {
	val := m.input.Value()
	i := strings.LastIndex(val, "/")
	if i < 0 || m.suggIdx >= len(m.sugg) {
		return
	}
	m.input.SetValue(val[:i] + "/" + m.sugg[m.suggIdx].Name + " ")
	m.input.CursorEnd()
	m.sugg = nil
	m.layout()
}

func (m *Model) isSkill(name string) bool {
	_, ok := m.skillIndex[name]
	return ok
}

func shortPath(p string) string {
	if home, err := os.UserHomeDir(); err == nil && strings.HasPrefix(p, home) {
		return "~" + strings.TrimPrefix(p, home)
	}
	return p
}

func elapsed(d time.Duration) string {
	d = d.Round(time.Second)
	if d < time.Minute {
		return fmt.Sprintf("%ds", int(d.Seconds()))
	}
	return fmt.Sprintf("%dm%02ds", int(d.Minutes()), int(d.Seconds())%60)
}
