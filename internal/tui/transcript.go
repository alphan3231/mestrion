package tui

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/reflow/wordwrap"

	"github.com/win/orbita/internal/acp"
	"github.com/win/orbita/internal/skills"
)

type entryKind int

const (
	kindUser entryKind = iota
	kindAgent
	kindThought
	kindTool
	kindPlan
	kindInfo
	kindError
)

type entry struct {
	kind     entryKind
	id       string
	text     string
	skills   []string
	title    string
	toolKind string
	status   string
	output   string
	plan     []acp.PlanEntry
	final    bool
	cache    string
}

// transcript owns the conversation entries and their cached rendering.
type transcript struct {
	entries     []*entry
	tools       map[string]*entry
	width       int
	dark        bool
	md          *glamour.TermRenderer
	showThought bool
	showOutput  bool
}

func newTranscript(dark bool) *transcript {
	return &transcript{tools: map[string]*entry{}, dark: dark}
}

func (t *transcript) reset() {
	t.entries = nil
	t.tools = map[string]*entry{}
}

func (t *transcript) setWidth(w int) {
	if w == t.width {
		return
	}
	t.width = w
	style := "light"
	if t.dark {
		style = "dark"
	}
	md, err := glamour.NewTermRenderer(glamour.WithStandardStyle(style), glamour.WithWordWrap(max(w-4, 20)))
	if err == nil {
		t.md = md
	}
	t.invalidate()
}

func (t *transcript) invalidate() {
	for _, e := range t.entries {
		e.cache = ""
	}
}

func (t *transcript) last() *entry {
	if len(t.entries) == 0 {
		return nil
	}
	return t.entries[len(t.entries)-1]
}

func (t *transcript) push(e *entry) *entry {
	t.finalize()
	t.entries = append(t.entries, e)
	return e
}

// finalize marks streaming text entries as complete so they get rendered as
// markdown once.
func (t *transcript) finalize() {
	if l := t.last(); l != nil && !l.final && (l.kind == kindAgent || l.kind == kindThought || l.kind == kindUser) {
		l.final = true
		l.cache = ""
	}
}

func (t *transcript) info(s string)  { t.push(&entry{kind: kindInfo, text: s, final: true}) }
func (t *transcript) error(s string) { t.push(&entry{kind: kindError, text: s, final: true}) }

func (t *transcript) addUser(text string, skillNames []string) {
	t.push(&entry{kind: kindUser, text: text, skills: skillNames})
	t.finalize()
}

func (t *transcript) appendText(kind entryKind, id, text string) {
	if l := t.last(); l != nil && l.kind == kind && !l.final && (id == "" || l.id == "" || l.id == id) {
		l.text += text
		l.cache = ""
		return
	}
	t.push(&entry{kind: kind, id: id, text: text})
}

// apply folds one session/update into the transcript.
func (t *transcript) apply(u acp.SessionUpdate) {
	switch u.Kind {
	case "agent_message_chunk", "agent_thought_chunk":
		b, ok := u.Chunk()
		if !ok || b.Text == "" {
			return
		}
		kind := kindAgent
		if u.Kind == "agent_thought_chunk" {
			kind = kindThought
		}
		t.appendText(kind, u.MessageID, b.Text)
	case "user_message_chunk":
		t.applyUserChunk(u)
	case "tool_call", "tool_call_update":
		e, ok := t.tools[u.ToolCallID]
		if !ok {
			e = t.push(&entry{kind: kindTool, id: u.ToolCallID, final: true})
			t.tools[u.ToolCallID] = e
		}
		if u.Title != "" {
			e.title = u.Title
		}
		if u.ToolKind != "" {
			e.toolKind = u.ToolKind
		}
		if u.Status != "" {
			e.status = u.Status
		}
		if out := u.ToolText(); out != "" {
			e.output = out
		}
		e.cache = ""
	case "plan":
		for i := len(t.entries) - 1; i >= 0; i-- {
			if t.entries[i].kind == kindPlan {
				t.entries[i].plan = u.Entries
				t.entries[i].cache = ""
				return
			}
		}
		t.push(&entry{kind: kindPlan, plan: u.Entries, final: true})
	}
}

func (t *transcript) applyUserChunk(u acp.SessionUpdate) {
	b, ok := u.Chunk()
	if !ok {
		return
	}
	l := t.last()
	if l == nil || l.kind != kindUser || l.final {
		l = t.push(&entry{kind: kindUser})
	}
	switch b.Type {
	case "text":
		if names, ok := skills.ParseHeader(b.Text); ok {
			l.skills = append(l.skills, names...)
		} else {
			l.text += b.Text
		}
	case "resource_link", "resource":
		uri := b.URI
		if b.Resource != nil {
			uri = b.Resource.URI
		}
		if strings.HasSuffix(uri, "/SKILL.md") {
			name := filepath.Base(filepath.Dir(uri))
			if !contains(l.skills, name) {
				l.skills = append(l.skills, name)
			}
		} else {
			l.text += "[" + filepath.Base(uri) + "]"
		}
	}
	l.cache = ""
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

func (t *transcript) render() string {
	var b strings.Builder
	for i, e := range t.entries {
		if e.cache == "" {
			e.cache = t.renderEntry(e)
		}
		if e.cache == "" {
			continue
		}
		if i > 0 {
			b.WriteString("\n")
		}
		b.WriteString(e.cache)
	}
	return b.String()
}

func (t *transcript) wrap(s string, indent int) string {
	w := max(t.width-indent, 10)
	pad := strings.Repeat(" ", indent)
	lines := strings.Split(wordwrap.String(s, w), "\n")
	return pad + strings.Join(lines, "\n"+pad)
}

func (t *transcript) renderEntry(e *entry) string {
	switch e.kind {
	case kindUser:
		var parts []string
		if len(e.skills) > 0 {
			chips := make([]string, len(e.skills))
			for i, s := range e.skills {
				chips[i] = styleChip.Render(s)
			}
			parts = append(parts, "  "+strings.Join(chips, " "))
		}
		if txt := strings.TrimSpace(e.text); txt != "" {
			wrapped := t.wrap(txt, 2)
			parts = append(parts, styleUserMark.Render("›")+wrapped[1:])
		}
		return "\n" + strings.Join(parts, "\n")
	case kindAgent:
		txt := strings.TrimSpace(e.text)
		if e.final && t.md != nil {
			if out, err := t.md.Render(txt); err == nil {
				return strings.TrimRight(out, "\n")
			}
		}
		return t.wrap(txt, 2)
	case kindThought:
		txt := strings.TrimSpace(e.text)
		if !t.showThought {
			n := strings.Count(txt, "\n") + 1
			return styleFaint.Render(fmt.Sprintf("  ∴ pensamento (%d linhas, ctrl+t mostra)", n))
		}
		return styleThought.Render(t.wrap(txt, 4))
	case kindTool:
		return t.renderTool(e)
	case kindPlan:
		var lines []string
		lines = append(lines, styleMuted.Render("  plano"))
		for _, p := range e.plan {
			mark, st := "[ ]", styleMuted
			switch p.Status {
			case "completed":
				mark, st = "[x]", styleOK
			case "in_progress":
				mark, st = "[>]", styleAccent
			}
			lines = append(lines, st.Render("  "+mark+" "+p.Content))
		}
		return strings.Join(lines, "\n")
	case kindInfo:
		return styleMuted.Render(t.wrap(e.text, 2))
	case kindError:
		return styleErr.Render(t.wrap(e.text, 2))
	}
	return ""
}

func (t *transcript) renderTool(e *entry) string {
	icon, st := "…", styleWarn
	switch e.status {
	case "completed":
		icon, st = "✓", styleOK
	case "failed":
		icon, st = "✗", styleErr
	case "pending":
		icon, st = "○", styleMuted
	}
	title := e.title
	if title == "" {
		title = e.id
	}
	maxTitle := max(t.width-len(e.toolKind)-8, 10)
	title = ansi.Truncate(strings.ReplaceAll(title, "\n", " "), maxTitle, "…")
	line := "  " + st.Render(icon) + " " + styleFaint.Render(e.toolKind) + " " + title
	limit := 0
	switch {
	case t.showOutput:
		limit = 12
	case e.status == "failed":
		limit = 2
	}
	if limit == 0 || strings.TrimSpace(e.output) == "" {
		return line
	}
	out := strings.Split(strings.TrimSpace(e.output), "\n")
	extra := ""
	if len(out) > limit {
		extra = fmt.Sprintf("\n      … +%d linhas", len(out)-limit)
		out = out[:limit]
	}
	body := t.wrap(strings.Join(out, "\n"), 6)
	return line + "\n" + styleFaint.Render(body+extra)
}
