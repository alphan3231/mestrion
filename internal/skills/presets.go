package skills

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// Presets maps a preset name to skill names and persists as JSON.
type Presets struct {
	path  string
	items map[string][]string
}

func PresetsPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("skills: config dir: %w", err)
	}
	return filepath.Join(dir, "mestrion", "presets.json"), nil
}

func LoadPresets(path string) (*Presets, error) {
	p := &Presets{path: path, items: map[string][]string{}}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return p, nil
	}
	if err != nil {
		return nil, fmt.Errorf("skills: read presets: %w", err)
	}
	if err := json.Unmarshal(data, &p.items); err != nil {
		return nil, fmt.Errorf("skills: parse presets %s: %w", path, err)
	}
	return p, nil
}

func (p *Presets) Names() []string {
	names := make([]string, 0, len(p.items))
	for n := range p.items {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

func (p *Presets) Get(name string) []string { return p.items[name] }

func (p *Presets) Set(name string, skillNames []string) error {
	p.items[name] = append([]string(nil), skillNames...)
	return p.save()
}

func (p *Presets) Delete(name string) error {
	delete(p.items, name)
	return p.save()
}

func (p *Presets) save() error {
	if err := os.MkdirAll(filepath.Dir(p.path), 0o755); err != nil {
		return fmt.Errorf("skills: create presets dir: %w", err)
	}
	data, err := json.MarshalIndent(p.items, "", "  ")
	if err != nil {
		return fmt.Errorf("skills: encode presets: %w", err)
	}
	tmp := p.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return fmt.Errorf("skills: write presets: %w", err)
	}
	if err := os.Rename(tmp, p.path); err != nil {
		return fmt.Errorf("skills: replace presets: %w", err)
	}
	return nil
}
