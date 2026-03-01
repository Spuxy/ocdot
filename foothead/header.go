package foothead

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var titleStyle = lipgloss.NewStyle().
	MarginLeft(2).
	Foreground(lipgloss.Color("#AD58B4")).
	Bold(true)

func (m Model) Header() string {
	thisNeedsToBeReplaces := 100
	title := titleStyle.Render("Můj Dlouhý Text")
	line := strings.Repeat("─", max(0, thisNeedsToBeReplaces-lipgloss.Width(title)))
	return lipgloss.JoinHorizontal(lipgloss.Center, title, line)
}
