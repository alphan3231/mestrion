package tui

import (
	gansi "github.com/charmbracelet/glamour/ansi"
	"github.com/charmbracelet/glamour/styles"
)

// markdownStyle keeps agent output calm: one accent for code, links and
// headings, bold and italics as plain emphasis, nothing else colored.
func markdownStyle(dark bool) gansi.StyleConfig {
	s, accent, surface := styles.LightStyleConfig, currentTheme.palette.accent.Light, "#E3E9EE"
	if dark {
		s, accent, surface = styles.DarkStyleConfig, currentTheme.palette.accent.Dark, "#222A33"
	}
	yes := true

	s.Document.Margin = nil
	s.Document.BlockPrefix = ""
	s.Document.BlockSuffix = ""

	s.Strong = gansi.StylePrimitive{Bold: &yes}
	s.Emph = gansi.StylePrimitive{Italic: &yes}
	s.Code.Color = &accent
	s.Code.BackgroundColor = &surface
	s.Code.Prefix, s.Code.Suffix = " ", " "
	s.Link = gansi.StylePrimitive{Color: &accent, Underline: &yes}
	s.LinkText = gansi.StylePrimitive{Color: &accent}

	for _, h := range []*gansi.StyleBlock{&s.Heading, &s.H1, &s.H2, &s.H3, &s.H4, &s.H5, &s.H6} {
		h.Color = &accent
		h.BackgroundColor = nil
		h.Bold = &yes
		h.Prefix, h.Suffix = "", ""
	}
	s.CodeBlock.Margin = nil
	return s
}
