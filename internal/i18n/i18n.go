// Package i18n selects the interface language from the environment.
//
// English is the default. Portuguese (pt-BR) is enabled when MESTRION_LANG
// or the POSIX locale variables (LC_ALL, LC_MESSAGES, LANG) start with "pt".
// MESTRION_LANG takes precedence, so the language can be changed for a single
// command, for example: MESTRION_LANG=pt_BR mestrion backup.
package i18n

import (
	"fmt"
	"os"
	"strings"
	"sync"
)

// Lang is a supported interface language.
type Lang string

const (
	// EN is the default interface language.
	EN Lang = "en"
	// PTBR is Brazilian Portuguese.
	PTBR Lang = "pt-BR"
)

var (
	overrideMu sync.RWMutex
	override   Lang
)

// SetOverride sets a per-process language selection. An empty value restores
// environment-based detection.
func SetOverride(value string) error {
	value = normalize(value)
	var lang Lang
	switch value {
	case "":
	case "en":
		lang = EN
	case "pt", "pt-br":
		lang = PTBR
	default:
		return fmt.Errorf("unsupported language %q (available: en, pt-BR)", value)
	}
	overrideMu.Lock()
	override = lang
	overrideMu.Unlock()
	return nil
}

// Current returns the interface language selected by --lang or the environment.
func Current() Lang {
	overrideMu.RLock()
	selected := override
	overrideMu.RUnlock()
	if selected != "" {
		return selected
	}
	for _, key := range []string{"MESTRION_LANG", "LC_ALL", "LC_MESSAGES", "LANG"} {
		v := normalize(os.Getenv(key))
		if v == "" {
			continue
		}
		switch {
		case v == "pt" || strings.HasPrefix(v, "pt-"):
			return PTBR
		case v == "c" || v == "posix" || strings.HasPrefix(v, "c.") || strings.HasPrefix(v, "posix."):
			return EN
		case strings.HasPrefix(v, "en"):
			return EN
		}
	}
	return EN
}

func normalize(value string) string {
	value = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(value), "_", "-"))
	if i := strings.IndexAny(value, ".@"); i >= 0 {
		value = value[:i]
	}
	return value
}

// IsPT reports whether Brazilian Portuguese is active.
func IsPT() bool { return Current() == PTBR }

// T returns the active translation for a pair of English and Portuguese
// strings.
func T(en, pt string) string {
	if IsPT() {
		return pt
	}
	return en
}

// F formats the active translation for a pair of English and Portuguese
// format strings.
func F(en, pt string, args ...any) string {
	if IsPT() {
		return fmt.Sprintf(pt, args...)
	}
	return fmt.Sprintf(en, args...)
}

// N picks singular/plural English and Portuguese forms for count n. The
// templates are formatted with n followed by the remaining arguments.
func N(n int, enOne, enMany, ptOne, ptMany string, args ...any) string {
	all := append([]any{n}, args...)
	if IsPT() {
		if n == 1 {
			return fmt.Sprintf(ptOne, all...)
		}
		return fmt.Sprintf(ptMany, all...)
	}
	if n == 1 {
		return fmt.Sprintf(enOne, all...)
	}
	return fmt.Sprintf(enMany, all...)
}
