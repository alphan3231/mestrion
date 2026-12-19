// Package skills discovers coding-agent skills on disk and turns a selection
// of them into ACP prompt blocks.
package skills

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

type Skill struct {
	Name        string
	Description string
	Path        string
}

func (s Skill) Dir() string { return filepath.Dir(s.Path) }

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
