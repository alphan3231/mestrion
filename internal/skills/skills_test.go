package skills

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeSkill(t *testing.T, root, dir, content string) {
	t.Helper()
	p := filepath.Join(root, dir)
	if err := os.MkdirAll(p, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(p, "SKILL.md"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestDiscoverPrecedenceAndParsing(t *testing.T) {
	high, low := t.TempDir(), t.TempDir()
	writeSkill(t, high, "go", "---\nname: golang\ndescription: >-\n  Alta\n  prioridade\n---\n# Go\n")
	writeSkill(t, low, "go-dup", "---\nname: golang\ndescription: baixa\n---\n")
	writeSkill(t, low, "no_front", "# Sem frontmatter\n")
	writeSkill(t, low, "crlf", "---\r\nname: windows\r\ndescription: crlf\r\n---\r\nbody")

	got := Discover([]string{high, filepath.Join(high, "missing"), low})

	want := map[string]string{"golang": "Alta prioridade", "no_front": "", "windows": "crlf"}
	if len(got) != len(want) {
		t.Fatalf("got %d skills, want %d: %+v", len(got), len(want), got)
	}
	for _, s := range got {
		d, ok := want[s.Name]
		if !ok || d != s.Description {
			t.Errorf("skill %q description %q, want %q", s.Name, s.Description, d)
		}
		if s.Name == "golang" && !strings.HasPrefix(s.Path, high) {
			t.Errorf("golang should come from high priority root, got %s", s.Path)
		}
	}
}

func TestBlocks(t *testing.T) {
	root := t.TempDir()
	writeSkill(t, root, "a", "---\nname: a\n---\nconteudo A")
	writeSkill(t, root, "b", "---\nname: b\n---\nconteudo B")
	selected := Discover([]string{root})

	blocks, err := Blocks(selected)
	if err != nil {
		t.Fatal(err)
	}
	if len(blocks) != 3 || blocks[0].Type != "text" {
		t.Fatalf("unexpected blocks: %+v", blocks)
	}
	if !strings.Contains(blocks[0].Text, "- a") || !strings.Contains(blocks[0].Text, "- b") {
		t.Errorf("header misses skill names: %q", blocks[0].Text)
	}
	if blocks[2].Resource == nil || !strings.Contains(blocks[2].Resource.Text, "conteudo B") {
		t.Errorf("resource content missing: %+v", blocks[2])
	}

	if b, err := Blocks(nil); err != nil || b != nil {
		t.Errorf("empty selection should yield nil, got %v %v", b, err)
	}

	names, ok := ParseHeader(blocks[0].Text)
	if !ok || len(names) != 2 || names[0] != "a" || names[1] != "b" {
		t.Errorf("ParseHeader = %v, %v", names, ok)
	}
	if _, ok := ParseHeader("texto comum"); ok {
		t.Error("ParseHeader accepted plain text")
	}
}

func TestPresetsRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "presets.json")
	p, err := LoadPresets(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Set("backend", []string{"golang", "eng-standards"}); err != nil {
		t.Fatal(err)
	}
	if err := p.Set("front", []string{"impeccable"}); err != nil {
		t.Fatal(err)
	}
	if err := p.Delete("front"); err != nil {
		t.Fatal(err)
	}

	again, err := LoadPresets(path)
	if err != nil {
		t.Fatal(err)
	}
	if names := again.Names(); len(names) != 1 || names[0] != "backend" {
		t.Fatalf("names = %v", names)
	}
	if got := again.Get("backend"); len(got) != 2 || got[1] != "eng-standards" {
		t.Errorf("backend = %v", got)
	}
}
