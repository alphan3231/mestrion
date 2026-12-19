package i18n

import "testing"

func TestCurrentLanguageDetection(t *testing.T) {
	if err := SetOverride(""); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := SetOverride(""); err != nil {
			t.Fatal(err)
		}
	})
	cases := []struct {
		name string
		env  map[string]string
		want Lang
	}{
		{"default", map[string]string{"MESTRION_LANG": "", "LC_ALL": "", "LC_MESSAGES": "", "LANG": ""}, EN},
		{"explicit pt", map[string]string{"MESTRION_LANG": "pt-BR", "LANG": "en_US.UTF-8"}, PTBR},
		{"locale pt_BR", map[string]string{"MESTRION_LANG": "", "LC_ALL": "", "LC_MESSAGES": "", "LANG": "pt_BR.UTF-8"}, PTBR},
		{"LC_ALL overrides LANG", map[string]string{"MESTRION_LANG": "", "LC_ALL": "pt_BR.UTF-8", "LC_MESSAGES": "", "LANG": "en_US.UTF-8"}, PTBR},
		{"C locale is English", map[string]string{"MESTRION_LANG": "", "LC_ALL": "", "LC_MESSAGES": "", "LANG": "C.UTF-8"}, EN},
		{"explicit en overrides pt locale", map[string]string{"MESTRION_LANG": "en", "LANG": "pt_BR.UTF-8"}, EN},
		{"unsupported locale falls back to English", map[string]string{"MESTRION_LANG": "", "LC_ALL": "", "LC_MESSAGES": "", "LANG": "fr_FR.UTF-8"}, EN},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for k, v := range tc.env {
				t.Setenv(k, v)
			}
			if got := Current(); got != tc.want {
				t.Fatalf("Current() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestLanguageOverride(t *testing.T) {
	t.Setenv("MESTRION_LANG", "pt-BR")
	if err := SetOverride("en"); err != nil {
		t.Fatal(err)
	}
	if got := Current(); got != EN {
		t.Fatalf("Current() = %q, want %q", got, EN)
	}
	if err := SetOverride("pt_BR"); err != nil {
		t.Fatal(err)
	}
	if got := Current(); got != PTBR {
		t.Fatalf("Current() = %q, want %q", got, PTBR)
	}
	if err := SetOverride("fr"); err == nil {
		t.Fatal("SetOverride(fr) should fail")
	}
	if got := Current(); got != PTBR {
		t.Fatalf("failed override changed current language to %q", got)
	}
	if err := SetOverride(""); err != nil {
		t.Fatal(err)
	}
}

func TestTranslations(t *testing.T) {
	if err := SetOverride(""); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MESTRION_LANG", "en")
	if got := T("Hello", "Olá"); got != "Hello" {
		t.Fatalf("T(en) = %q", got)
	}
	if got := F("%d files", "%d arquivos", 3); got != "3 files" {
		t.Fatalf("F(en) = %q", got)
	}
	if got := N(1, "%d file", "%d files", "%d arquivo", "%d arquivos"); got != "1 file" {
		t.Fatalf("N(en,1) = %q", got)
	}
	if got := N(2, "%d file", "%d files", "%d arquivo", "%d arquivos"); got != "2 files" {
		t.Fatalf("N(en,2) = %q", got)
	}

	t.Setenv("MESTRION_LANG", "pt-BR")
	if got := T("Hello", "Olá"); got != "Olá" {
		t.Fatalf("T(pt) = %q", got)
	}
	if got := F("%d files", "%d arquivos", 3); got != "3 arquivos" {
		t.Fatalf("F(pt) = %q", got)
	}
	if got := N(1, "%d file", "%d files", "%d arquivo", "%d arquivos"); got != "1 arquivo" {
		t.Fatalf("N(pt,1) = %q", got)
	}
	if got := N(2, "%d file", "%d files", "%d arquivo", "%d arquivos"); got != "2 arquivos" {
		t.Fatalf("N(pt,2) = %q", got)
	}
}
