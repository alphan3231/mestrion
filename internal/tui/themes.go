package tui

import "github.com/charmbracelet/lipgloss"

const defaultThemeID = "ion"

type themePalette struct {
	accent    lipgloss.AdaptiveColor
	secondary lipgloss.AdaptiveColor
	attention lipgloss.AdaptiveColor
}

type themeChoice struct {
	id      string
	name    string
	palette themePalette
}

var themeChoices = []themeChoice{
	{
		id:   "ion",
		name: "Ion",
		palette: themePalette{
			accent:    lipgloss.AdaptiveColor{Light: "#0E7C8B", Dark: "#5CC8D7"},
			secondary: lipgloss.AdaptiveColor{Light: "#6D4AC4", Dark: "#B49CFF"},
			attention: lipgloss.AdaptiveColor{Light: "#9A6700", Dark: "#F4B942"},
		},
	},
	{
		id:   "ember",
		name: "Ember",
		palette: themePalette{
			accent:    lipgloss.AdaptiveColor{Light: "#A8432B", Dark: "#FF9A7A"},
			secondary: lipgloss.AdaptiveColor{Light: "#176B83", Dark: "#7CD5E5"},
			attention: lipgloss.AdaptiveColor{Light: "#8E5B00", Dark: "#FFD070"},
		},
	},
	{
		id:   "grove",
		name: "Grove",
		palette: themePalette{
			accent:    lipgloss.AdaptiveColor{Light: "#2E7552", Dark: "#8BD0A5"},
			secondary: lipgloss.AdaptiveColor{Light: "#526AAB", Dark: "#A8B9FF"},
			attention: lipgloss.AdaptiveColor{Light: "#946200", Dark: "#EFC65A"},
		},
	},
	{
		id:   "paper",
		name: "Paper",
		palette: themePalette{
			accent:    lipgloss.AdaptiveColor{Light: "#244D7A", Dark: "#ABCFFF"},
			secondary: lipgloss.AdaptiveColor{Light: "#6B4E82", Dark: "#CBB0E8"},
			attention: lipgloss.AdaptiveColor{Light: "#815200", Dark: "#F2C46E"},
		},
	},
}

var currentTheme = themeChoices[0]

func selectTheme(id string) bool {
	for _, theme := range themeChoices {
		if theme.id == id {
			activateTheme(theme)
			return true
		}
	}
	return false
}

func selectDefaultTheme() {
	activateTheme(themeChoices[0])
}

func activateTheme(theme themeChoice) {
	currentTheme = theme
	colorAccent = theme.palette.accent
	colorSecondary = theme.palette.secondary
	colorSol = theme.palette.attention
	rebuildStyles()
}

func (t themeChoice) description() string {
	switch t.id {
	case "ion":
		return tr("Teal signals, violet structure, solar amber for attention.", "Sinais em teal, estrutura violeta e âmbar para atenção.")
	case "ember":
		return tr("Warm coral focus with a cool blue counterpoint.", "Foco em coral quente com contraste azul frio.")
	case "grove":
		return tr("Leaf green focus with a calm indigo structure.", "Foco verde-folha com estrutura índigo serena.")
	case "paper":
		return tr("Quiet graphite surfaces with crisp blue and plum.", "Superfícies grafite com azul nítido e ameixa.")
	default:
		return ""
	}
}
