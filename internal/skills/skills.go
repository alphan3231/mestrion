// Package skills discovers Antigravity skills on disk and turns a selection of
// them into ACP prompt blocks.
package skills

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/win/orbita/internal/acp"
)

type Skill struct {
	Name        string
	Description string
	Path        string
}

func (s Skill) Dir() string { return filepath.Dir(s.Path) }

var workspaceDirs = []string{".agents", ".agent", "_agents", "_agent"}

// Roots lists skill directories from highest to lowest priority, mirroring
// Antigravity: workspace ancestors up to the repo root, then global config,
// then built-ins.
func Roots(cwd, home string) []string {
	var roots []string
	dir := cwd
	for {
		for _, d := range workspaceDirs {
			roots = append(roots, filepath.Join(dir, d, "skills"))
		}
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			break
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return append(roots,
		filepath.Join(home, ".gemini", "config", "skills"),
		filepath.Join(home, ".gemini", "antigravity-cli", "skills"),
		filepath.Join(home, ".gemini", "antigravity-cli", "builtin", "skills"),
	)
}

// Discover reads every <root>/<dir>/SKILL.md; the first root that defines a
// name wins.
func Discover(roots []string) []Skill {
	seen := map[string]bool{}
	var out []Skill
	for _, root := range roots {
		entries, err := os.ReadDir(root)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.IsDir() && e.Type()&os.ModeSymlink == 0 {
				continue
			}
			path := filepath.Join(root, e.Name(), "SKILL.md")
			s, err := parse(path)
			if err != nil {
				continue
			}
			if s.Name == "" {
				s.Name = e.Name()
			}
			if seen[s.Name] {
				continue
			}
			seen[s.Name] = true
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func parse(path string) (Skill, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Skill{}, err
	}
	fm, ok := frontmatter(data)
	if !ok {
		return Skill{Path: path}, nil
	}
	var meta struct {
		Name        string `yaml:"name"`
		Description string `yaml:"description"`
	}
	if err := yaml.Unmarshal(fm, &meta); err != nil {
		return Skill{}, fmt.Errorf("skills: frontmatter %s: %w", path, err)
	}
	return Skill{
		Name:        strings.TrimSpace(meta.Name),
		Description: strings.Join(strings.Fields(meta.Description), " "),
		Path:        path,
	}, nil
}

func frontmatter(data []byte) ([]byte, bool) {
	data = bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
	if !bytes.HasPrefix(data, []byte("---\n")) {
		return nil, false
	}
	rest := data[4:]
	end := bytes.Index(rest, []byte("\n---"))
	if end < 0 {
		return nil, false
	}
	return rest[:end], true
}

// Blocks embeds each skill's SKILL.md as a resource so the agent receives the
// full instructions deterministically, plus a header naming them. Sending
// `/skill` text through ACP only references the skill without loading it.
func Blocks(selected []Skill) ([]acp.ContentBlock, error) {
	if len(selected) == 0 {
		return nil, nil
	}
	blocks := make([]acp.ContentBlock, 0, len(selected)+1)
	var lines []string
	for _, s := range selected {
		data, err := os.ReadFile(s.Path)
		if err != nil {
			return nil, fmt.Errorf("skills: read %s: %w", s.Name, err)
		}
		blocks = append(blocks, acp.ResourceBlock("file://"+s.Path, "text/markdown", string(data)))
		lines = append(lines, fmt.Sprintf("- %s (arquivos relativos ficam em %s)", s.Name, s.Dir()))
	}
	header := headerPrefix + strings.Join(lines, "\n")
	return append([]acp.ContentBlock{acp.TextBlock(header)}, blocks...), nil
}

const headerPrefix = "Ative e siga as instruções das skills anexadas nesta tarefa:\n"

// ParseHeader recognizes the header produced by Blocks when a session is
// replayed, returning the skill names it lists.
func ParseHeader(text string) ([]string, bool) {
	body, ok := strings.CutPrefix(text, headerPrefix)
	if !ok {
		return nil, false
	}
	var names []string
	for _, line := range strings.Split(body, "\n") {
		name, _, _ := strings.Cut(strings.TrimPrefix(line, "- "), " (")
		if name = strings.TrimSpace(name); name != "" {
			names = append(names, name)
		}
	}
	return names, true
}
