package tui

import (
	"testing"

	"github.com/winstonajr/mestrion/internal/agent"
)

func TestThemesHaveUniqueIDsAndAdaptiveAccents(t *testing.T) {
	seen := map[string]bool{}
	accents := map[string]bool{}
	for _, theme := range themeChoices {
		if theme.id == "" || seen[theme.id] {
			t.Fatalf("theme ID is empty or duplicated: %q", theme.id)
		}
		seen[theme.id] = true
		if theme.palette.accent.Light == "" || theme.palette.accent.Dark == "" {
			t.Fatalf("theme %q has no light/dark accent pair", theme.id)
		}
		if accents[theme.palette.accent.Light] {
			t.Fatalf("theme %q reuses a light accent", theme.id)
		}
		accents[theme.palette.accent.Light] = true
	}
	if len(themeChoices) < 3 {
		t.Fatalf("only %d themes are available", len(themeChoices))
	}
}

func TestSelectThemeUpdatesMarkdownAccent(t *testing.T) {
	original := currentTheme.id
	t.Cleanup(func() {
		selectTheme(original)
	})
	if !selectTheme("ember") {
		t.Fatal("ember theme was not found")
	}
	style := markdownStyle(true)
	if style.Code.Color == nil || *style.Code.Color != currentTheme.palette.accent.Dark {
		t.Fatalf("markdown code accent = %v, want %s", style.Code.Color, currentTheme.palette.accent.Dark)
	}
	if selectTheme("missing") {
		t.Fatal("unknown theme was accepted")
	}
}

func TestModelThemeSelectionSavesPreference(t *testing.T) {
	original := currentTheme.id
	t.Cleanup(func() {
		selectTheme(original)
	})
	saved := ""
	m := New(agent.Profile{}, nil, Options{
		Theme: defaultThemeID,
		SaveTheme: func(id string) error {
			saved = id
			return nil
		},
	}, nil, nil)
	m.applyTheme("grove")
	if m.themeID != "grove" || saved != "grove" {
		t.Fatalf("theme ID = %q, saved = %q", m.themeID, saved)
	}
}

func TestUnknownSavedThemeFallsBackWithNotice(t *testing.T) {
	original := currentTheme.id
	t.Cleanup(func() {
		selectTheme(original)
	})
	m := New(agent.Profile{}, nil, Options{Theme: "unknown"}, nil, nil)
	if m.themeID != defaultThemeID || m.notice == "" {
		t.Fatalf("theme ID = %q, notice = %q", m.themeID, m.notice)
	}
}
