package tui

import (
	"strings"

	"github.com/sahilm/fuzzy"
)

func fuzzyIdx(q string, list []string) []int {
	res := fuzzy.Find(q, list)
	out := make([]int, len(res))
	for i, r := range res {
		out[i] = r.Index
	}
	return out
}

func renderList(rows []string, cursor, height int, selectable bool) string {
	start := 0
	if cursor >= height {
		start = cursor - height + 1
	}
	end := min(start+height, len(rows))
	out := make([]string, 0, height)
	for i := start; i < end; i++ {
		prefix := "  "
		if selectable && i == cursor {
			prefix = styleAccent.Render("❯ ")
		}
		out = append(out, prefix+rows[i])
	}
	return strings.Join(out, "\n")
}
