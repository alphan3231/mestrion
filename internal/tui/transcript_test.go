package tui

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/winstonajr/mestrion/internal/acp"
)

func update(t *testing.T, raw string) acp.SessionUpdate {
	t.Helper()
	var u acp.SessionUpdate
	if err := json.Unmarshal([]byte(raw), &u); err != nil {
		t.Fatal(err)
	}
	return u
}

func TestAgentChunksMergeAndFinalize(t *testing.T) {
	tr := newTranscript(true)
	tr.setWidth(80)
	tr.apply(update(t, `{"sessionUpdate":"agent_message_chunk","content":{"type":"text","text":"Ol"}}`))
	tr.apply(update(t, `{"sessionUpdate":"agent_message_chunk","content":{"type":"text","text":"a **mundo**"}}`))
	if len(tr.entries) != 1 || tr.entries[0].text != "Ola **mundo**" {
		t.Fatalf("entries = %+v", tr.entries)
	}
	if out := tr.render(); !strings.Contains(out, "**mundo**") {
		t.Errorf("streaming text should render without parsing incomplete markdown: %q", out)
	}
	tr.finalize()
	if out := tr.render(); !strings.Contains(out, "mundo") || strings.Contains(out, "**") {
		t.Errorf("markdown not rendered: %q", out)
	}
}

func TestToolCallLifecycle(t *testing.T) {
	tr := newTranscript(true)
	tr.setWidth(80)
	tr.apply(update(t, `{"sessionUpdate":"tool_call","toolCallId":"1","title":"ls","kind":"execute","status":"in_progress"}`))
	tr.apply(update(t, `{"sessionUpdate":"tool_call_update","toolCallId":"1","status":"failed","content":[{"type":"content","content":{"type":"text","text":"erro x"}}]}`))
	if len(tr.entries) != 1 {
		t.Fatalf("tool call duplicated: %d entries", len(tr.entries))
	}
	out := tr.render()
	if !strings.Contains(out, "✗") || !strings.Contains(out, "erro x") {
		t.Errorf("failed tool should show error output: %q", out)
	}
}

func TestReplayedUserMessageShowsSkillChips(t *testing.T) {
	tr := newTranscript(true)
	tr.setWidth(80)
	tr.apply(update(t, `{"sessionUpdate":"user_message_chunk","content":{"type":"text","text":"Ative e siga as instruções das skills anexadas nesta tarefa:\n- golang-testing (arquivos relativos ficam em /x)"}}`))
	tr.apply(update(t, `{"sessionUpdate":"user_message_chunk","content":{"type":"resource_link","uri":"file:///x/golang-testing/SKILL.md","name":"SKILL.md"}}`))
	tr.apply(update(t, `{"sessionUpdate":"user_message_chunk","content":{"type":"text","text":"escreva testes"}}`))
	e := tr.entries[0]
	if len(tr.entries) != 1 || len(e.skills) != 1 || e.skills[0] != "golang-testing" || e.text != "escreva testes" {
		t.Fatalf("entry = %+v", e)
	}
}

func TestThoughtCollapsedByDefault(t *testing.T) {
	tr := newTranscript(true)
	tr.setWidth(80)
	tr.apply(update(t, `{"sessionUpdate":"agent_thought_chunk","content":{"type":"text","text":"segredo interno"}}`))
	if out := tr.render(); strings.Contains(out, "segredo") {
		t.Errorf("thought leaked while collapsed: %q", out)
	}
	tr.showThought = true
	tr.invalidate()
	if out := tr.render(); !strings.Contains(out, "segredo") {
		t.Errorf("thought hidden when expanded: %q", out)
	}
}
