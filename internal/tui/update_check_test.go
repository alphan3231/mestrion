package tui

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/winstonajr/mestrion/internal/agent"
	"github.com/winstonajr/mestrion/internal/i18n"
)

func TestCheckForUpdateCommand(t *testing.T) {
	m := &Model{opts: Options{
		CheckForUpdate: func(context.Context) (string, error) {
			return "v9.8.7", nil
		},
	}}
	msg, ok := m.checkForUpdate()().(updateCheckMsg)
	if !ok {
		t.Fatalf("check message type = %T, want updateCheckMsg", msg)
	}
	if msg.latest != "v9.8.7" || msg.err != nil {
		t.Fatalf("check message = %+v", msg)
	}
}

func TestUpdateCheckNoticeAndError(t *testing.T) {
	if err := i18n.SetOverride("en"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := i18n.SetOverride(""); err != nil {
			t.Error(err)
		}
	})
	m := New(agent.Profile{}, nil, Options{Theme: defaultThemeID}, nil, nil)
	m.Update(updateCheckMsg{latest: "v9.8.7"})
	if !strings.Contains(m.notice, "v9.8.7") || !strings.Contains(m.notice, "installed automatically") {
		t.Fatalf("update notice = %q", m.notice)
	}

	m.Update(updateCheckMsg{err: errors.New("network unavailable")})
	if last := m.tr.last(); last == nil || !strings.Contains(last.text, "network unavailable") {
		t.Fatalf("update check error was not surfaced: %+v", last)
	}
}
