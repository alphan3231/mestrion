package skills

import (
	"os"
	"path/filepath"
	"sort"
)

// Roots lists skill directories from highest to lowest priority: the
// workspace directories at every ancestor up to the repo root, then the given
// global roots (absolute paths, already in priority order).
func Roots(cwd string, workspaceDirs, globalRoots []string) []string {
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
	return append(roots, globalRoots...)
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
