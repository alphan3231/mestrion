package tui

import (
	"strings"
	"time"
)

type mood int

const (
	moodIdle mood = iota
	moodBlink
	moodBusy
	moodAsk
	moodErr
	moodDone
)

func (m *Model) mood() mood {
	switch {
	case len(m.perms) > 0:
		return moodAsk
	case m.busy || m.sessionID == "":
		return moodBusy
	case m.failed:
		return moodErr
	case time.Now().Before(m.doneUntil):
		return moodDone
	case m.frame%12 == 0:
		return moodBlink
	}
	return moodIdle
}

var spinnerFrames = []rune("⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏")

func spinner(frame int) string {
	return styleSol.Render(string(spinnerFrames[frame%len(spinnerFrames)]))
}

// keyHint renders a key cap and its action label in the shared hint style.
func keyHint(key, label string) string {
	return styleKey.Render(key) + " " + styleFaint.Render(label)
}

// keyHints joins key/action pairs with subtle separators.
func keyHints(pairs ...string) string {
	parts := make([]string, 0, len(pairs)/2)
	for i := 0; i+1 < len(pairs); i += 2 {
		parts = append(parts, keyHint(pairs[i], pairs[i+1]))
	}
	return strings.Join(parts, styleRule.Render(" · "))
}
