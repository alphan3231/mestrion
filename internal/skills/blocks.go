package skills

import (
	"fmt"
	"os"
	"strings"

	"github.com/winstonajr/mestrion/internal/acp"
)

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
