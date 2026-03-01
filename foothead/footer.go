package foothead

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var infoStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color("#626262")).
	Render

func (m Model) footerView() string {

	thisNeedsToBeReplaces := 100
	// info := infoStyle(fmt.Sprintf(" %3.f%% ", m.rightView.ScrollPercent()*100))
	info := infoStyle("fuck you mate")
	line := strings.Repeat("─", max(0, thisNeedsToBeReplaces-lipgloss.Width(info)))
	return lipgloss.JoinHorizontal(lipgloss.Center, line, info)
}
