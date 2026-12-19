package tui

import (
	"context"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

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

// rpc runs a short agent call off the UI goroutine, surfacing any error in
// the transcript.
func (m *Model) rpc(call func(ctx context.Context) error) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		return opErrMsg{call(ctx)}
	}
}

func (m *Model) applySessionOptions() tea.Cmd {
	model, mode := m.opts.Model, m.opts.Mode
	m.opts.Model, m.opts.Mode = "", ""
	var cmds []tea.Cmd
	if model != "" {
		cmds = append(cmds, m.setModel(model))
	}
	if mode != "" {
		cmds = append(cmds, m.setMode(mode))
	}
	return tea.Batch(cmds...)
}

func (m *Model) handleSession(msg sessionMsg) tea.Cmd {
	if msg.err != nil {
		m.failed = true
		text := tr("Failed to open session: ", "Falha ao abrir sessão: ") + msg.err.Error()
		if m.profile.LoginHint != "" && isAuthError(msg.err) {
			text += tr(" — log in with: ", " — faça login com: ") + m.profile.LoginHint
		}
		m.tr.error(text)
		m.refresh()
		return nil
	}
	m.sessionID = msg.state.SessionID
	st := m.profile.Normalize(msg.state)
	m.models, m.modelID = st.Models, st.CurrentModel
	m.modes, m.mode = st.Modes, st.CurrentMode
	m.tr.finalize()
	if msg.loaded {
		m.markReplayedSkills()
		m.tr.info(tr("Session resumed.", "Sessão retomada."))
	}
	m.refresh()
	return tea.Batch(m.applySessionOptions(), m.applySkipPermissions())
}

func isAuthError(err error) bool {
	s := strings.ToLower(err.Error())
	for _, k := range []string{"auth", "login", "logged", "unauthor", "credential", "token", "sign in"} {
		if strings.Contains(s, k) {
			return true
		}
	}
	return false
}

func (m *Model) applySkipPermissions() tea.Cmd {
	if !m.opts.SkipPermissions || len(m.profile.SkipPermissionsConfig) == 0 || m.sessionID == "" {
		return nil
	}
	p, c, sid := m.profile, m.client, m.sessionID
	return m.rpc(func(ctx context.Context) error { return p.ApplySkipPermissions(ctx, c, sid) })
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
		m.tr.error(tr("Failed to list sessions: ", "Falha ao listar sessões: ") + msg.err.Error())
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
		m.tr.info(tr("No previous session in this directory; starting a new one.", "Nenhuma sessão anterior neste diretório; iniciando uma nova."))
		return m.newSession()
	}
	m.sessions.open(msg.list, m.opts.Cwd)
	m.overlay = overlaySessions
	m.input.Blur()
	return nil
}

func (m *Model) resetSession() tea.Cmd {
	if m.busy {
		m.flash(tr("Wait for the turn to finish before opening another session.", "Aguarde o turno terminar para abrir outra sessão."))
		return nil
	}
	m.tr.reset()
	m.loaded = map[string]bool{}
	m.title = ""
	m.sessionID = ""
	m.refresh()
	return m.newSession()
}

func (m *Model) setModel(id string) tea.Cmd {
	m.modelID = id
	fam, level := m.modelName()
	label := strings.TrimSpace(fam + " " + level)
	m.flash(tr("Model: ", "Modelo: ") + label)
	p, c, sid := m.profile, m.client, m.sessionID
	if sid == "" {
		m.opts.Model = id
		return nil
	}
	return m.rpc(func(ctx context.Context) error { return p.SetModel(ctx, c, sid, id) })
}

func (m *Model) setMode(id string) tea.Cmd {
	m.mode = id
	p, c, sid := m.profile, m.client, m.sessionID
	if sid == "" {
		m.opts.Mode = id
		return nil
	}
	return m.rpc(func(ctx context.Context) error { return p.SetMode(ctx, c, sid, id) })
}
