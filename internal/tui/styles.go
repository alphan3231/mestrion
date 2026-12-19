package tui

import "github.com/charmbracelet/lipgloss"

// Palette: warm amber accent on neutral grays; status colors are muted so
// the transcript, not the chrome, carries the attention.
var (
	colorAccent  = lipgloss.AdaptiveColor{Light: "#9A5B00", Dark: "#E0A84E"}
	colorMuted   = lipgloss.AdaptiveColor{Light: "#6B6B6B", Dark: "#8A8A8A"}
	colorFaint   = lipgloss.AdaptiveColor{Light: "#A0A0A0", Dark: "#5C5C5C"}
	colorOK      = lipgloss.AdaptiveColor{Light: "#3D7A3D", Dark: "#8FBF7F"}
	colorWarn    = lipgloss.AdaptiveColor{Light: "#8A6D00", Dark: "#D9C26A"}
	colorErr     = lipgloss.AdaptiveColor{Light: "#A33A3A", Dark: "#D97A7A"}
	colorSurface = lipgloss.AdaptiveColor{Light: "#ECE7DF", Dark: "#2A2724"}
)

var (
	styleAccent   = lipgloss.NewStyle().Foreground(colorAccent)
	styleBold     = lipgloss.NewStyle().Bold(true)
	styleMuted    = lipgloss.NewStyle().Foreground(colorMuted)
	styleFaint    = lipgloss.NewStyle().Foreground(colorFaint)
	styleOK       = lipgloss.NewStyle().Foreground(colorOK)
	styleWarn     = lipgloss.NewStyle().Foreground(colorWarn)
	styleErr      = lipgloss.NewStyle().Foreground(colorErr)
	styleThought  = lipgloss.NewStyle().Foreground(colorMuted).Italic(true)
	styleUserMark = lipgloss.NewStyle().Foreground(colorAccent).Bold(true)
	styleChip     = lipgloss.NewStyle().Foreground(colorAccent).Background(colorSurface).Padding(0, 1)
	styleStatus   = lipgloss.NewStyle().Foreground(colorMuted)
	styleSelected = lipgloss.NewStyle().Foreground(colorAccent).Bold(true)
	stylePanel    = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(colorFaint).Padding(0, 1)
	styleTitle    = lipgloss.NewStyle().Foreground(colorAccent).Bold(true)
)
