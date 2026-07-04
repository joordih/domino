package tui

import (
	_ "embed"
	"strings"
)

//go:embed logo.txt
var logoArt string

const logoMinWidth = 80

func renderLogo() string {
	return logoStyle.Render(strings.TrimRight(logoArt, "\n"))
}
