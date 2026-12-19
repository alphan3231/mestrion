package agent

import (
	"reflect"
	"testing"

	"github.com/winstonajr/mestrion/internal/acp"
)

func TestAllOrdersBestToWorst(t *testing.T) {
	got := Names()
	want := []string{"opencode", "gemini", "copilot"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Names() = %v, want %v", got, want)
	}
}

func TestLookupEmptyUsesDefault(t *testing.T) {
	p, ok := Lookup("")
	if !ok || p.ID != Default().ID {
		t.Fatalf("Lookup(\"\") = %q, %v; want default %q", p.ID, ok, Default().ID)
	}
}

func TestNormalizeOpenCodeConfigOptions(t *testing.T) {
	st := acp.SessionState{
		SessionID: "ses_1",
		ConfigOptions: []acp.ConfigOption{
			{
				ID: "model", Category: "model", CurrentValue: "opencode/deepseek-v4.1-flash-free",
				Options: []acp.SelectOption{
					{Value: "opencode/big-pickle", Name: "OpenCode API / Big Pickle"},
					{Value: "opencode/deepseek-v4.1-flash-free", Name: "OpenCode API / DeepSeek V4.1 Flash"},
				},
			},
			{ID: "effort", Category: "thought_level", CurrentValue: "default"},
			{
				ID: "mode", Category: "mode", CurrentValue: "build",
				Options: []acp.SelectOption{
					{Value: "build", Name: "Build"},
					{Value: "plan", Name: "Plan"},
				},
			},
		},
	}
	got := OpenCode().Normalize(st)
	if len(got.Models) != 2 || got.CurrentModel != "opencode/deepseek-v4.1-flash-free" {
		t.Fatalf("models = %+v current = %q", got.Models, got.CurrentModel)
	}
	if len(got.Modes) != 2 || got.CurrentMode != "build" || got.Modes[0].Name != "Build" {
		t.Fatalf("modes = %+v current = %q", got.Modes, got.CurrentMode)
	}
}

func TestNormalizeCopilotDedupesModels(t *testing.T) {
	st := acp.SessionState{
		SessionID: "1",
		Models: &struct {
			AvailableModels []acp.Model `json:"availableModels"`
			CurrentModelID  string      `json:"currentModelId"`
		}{
			AvailableModels: []acp.Model{{ModelID: "auto", Name: "Auto"}, {ModelID: "auto", Name: "Auto"}},
			CurrentModelID:  "auto",
		},
	}
	got := Copilot().Normalize(st)
	if len(got.Models) != 1 || got.CurrentModel != "auto" {
		t.Fatalf("models = %+v current = %q", got.Models, got.CurrentModel)
	}
}

func TestApplyConfigGeminiResolvesLevel(t *testing.T) {
	cur := State{
		Models: []acp.Model{
			{ModelID: "gemini-4-neon-high", Name: "Gemini 4 Neon (High)"},
			{ModelID: "gemini-4-neon-low", Name: "Gemini 4 Neon (Low)"},
		},
		CurrentModel: "gemini-4-neon-high",
	}
	got := Gemini().ApplyConfig(cur, []acp.ConfigOption{
		{ID: "model", Category: "model", CurrentValue: "gemini-4-neon"},
		{ID: "thought_level", Category: "thought_level", CurrentValue: "low"},
	})
	if got.CurrentModel != "gemini-4-neon-low" {
		t.Fatalf("CurrentModel = %q", got.CurrentModel)
	}
}

func TestApplyConfigOpenCodeUpdatesCurrent(t *testing.T) {
	cur := State{}
	got := OpenCode().ApplyConfig(cur, []acp.ConfigOption{
		{ID: "model", Category: "model", CurrentValue: "opencode/big-pickle", Options: []acp.SelectOption{{Value: "opencode/big-pickle", Name: "Big Pickle"}}},
		{ID: "mode", Category: "mode", CurrentValue: "plan", Options: []acp.SelectOption{{Value: "plan", Name: "Plan"}}},
	})
	if got.CurrentModel != "opencode/big-pickle" || len(got.Models) != 1 {
		t.Fatalf("models = %+v current = %q", got.Models, got.CurrentModel)
	}
	if got.CurrentMode != "plan" || len(got.Modes) != 1 {
		t.Fatalf("modes = %+v current = %q", got.Modes, got.CurrentMode)
	}
}
