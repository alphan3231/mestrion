package tui

import "github.com/charmbracelet/lipgloss"

var (
	colorAccent    = currentTheme.palette.accent
	colorSecondary = currentTheme.palette.secondary
	colorSol       = currentTheme.palette.attention
	colorMuted     = lipgloss.AdaptiveColor{Light: "#5B6675", Dark: "#8B97A6"}
	colorFaint     = lipgloss.AdaptiveColor{Light: "#6B7785", Dark: "#7A8794"}
	colorOK        = lipgloss.AdaptiveColor{Light: "#2E7D45", Dark: "#7BCB8B"}
	colorErr       = lipgloss.AdaptiveColor{Light: "#B3392F", Dark: "#EF7B7B"}
	colorBorder    = lipgloss.AdaptiveColor{Light: "#C3CCD5", Dark: "#3A444F"}
)

var (
	styleAccent    lipgloss.Style
	styleSecondary lipgloss.Style
	styleSol       lipgloss.Style
	styleBold      lipgloss.Style
	styleMuted     lipgloss.Style
	styleFaint     lipgloss.Style
	styleOK        lipgloss.Style
	styleWarn      lipgloss.Style
	styleErr       lipgloss.Style
	styleThought   lipgloss.Style
	styleKey       lipgloss.Style
	styleSelected  lipgloss.Style
	styleTitle     lipgloss.Style
	styleRule      lipgloss.Style
	stylePanel     lipgloss.Style
)

func init() {
	rebuildStyles()
}

func rebuildStyles() {
	styleAccent = lipgloss.NewStyle().Foreground(colorAccent)
	styleSecondary = lipgloss.NewStyle().Foreground(colorSecondary)
	styleSol = lipgloss.NewStyle().Foreground(colorSol)
	styleBold = lipgloss.NewStyle().Bold(true)
	styleMuted = lipgloss.NewStyle().Foreground(colorMuted)
	styleFaint = lipgloss.NewStyle().Foreground(colorFaint)
	styleOK = lipgloss.NewStyle().Foreground(colorOK)
	styleWarn = styleSol
	styleErr = lipgloss.NewStyle().Foreground(colorErr)
	styleThought = lipgloss.NewStyle().Foreground(colorMuted).Italic(true)
	styleKey = lipgloss.NewStyle().Foreground(colorAccent).Bold(true)
	styleSelected = lipgloss.NewStyle().Foreground(colorAccent).Bold(true)
	styleTitle = lipgloss.NewStyle().Foreground(colorAccent).Bold(true)
	styleRule = lipgloss.NewStyle().Foreground(colorBorder)
	stylePanel = lipgloss.NewStyle().Border(lipgloss.NormalBorder()).BorderForeground(colorBorder).Padding(0, 2)
}

func panelWidth(width int) int {
	return max(width-6, 20)
}

func inputBox(c lipgloss.AdaptiveColor, width int) lipgloss.Style {
	return lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(c).
		Padding(0, 1).
		Width(width - 2)
}
