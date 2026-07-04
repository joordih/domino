package tui

import "github.com/charmbracelet/lipgloss"

var (
	colorAccent = lipgloss.Color("205")
	colorSubtle = lipgloss.Color("244")
	colorFaint  = lipgloss.Color("240")
	colorOK     = lipgloss.Color("42")
	colorBad    = lipgloss.Color("203")
	colorFg     = lipgloss.Color("252")

	appStyle = lipgloss.NewStyle().Padding(1, 2)

	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("231")).
			Background(colorAccent).
			Padding(0, 1)

	subtitleStyle = lipgloss.NewStyle().Foreground(colorSubtle)

	cursorStyle = lipgloss.NewStyle().Foreground(colorAccent).Bold(true)

	selectedItemStyle = lipgloss.NewStyle().Foreground(colorAccent).Bold(true)

	itemStyle = lipgloss.NewStyle().Foreground(colorFg)

	itemDescStyle = lipgloss.NewStyle().Foreground(colorFaint)

	helpStyle = lipgloss.NewStyle().Foreground(colorFaint)

	errStyle = lipgloss.NewStyle().Foreground(colorBad).Bold(true)

	okBadge  = lipgloss.NewStyle().Foreground(colorOK).Bold(true)
	badBadge = lipgloss.NewStyle().Foreground(colorBad).Bold(true)

	outputTitleStyle = lipgloss.NewStyle().Foreground(colorAccent).Bold(true)

	logoStyle = lipgloss.NewStyle().Foreground(colorAccent)
)
