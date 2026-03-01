package main

import (
	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
)

type ExpandedFiles struct {
	Table table.Model
}

func (m model) UpdateExpanded(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}

	switch key.String() {
	case "right":
		m.PreviewModel.IsEnabled = true
		m.PreviewModel.File = m.SelectedProgram.Files[m.listExpandedIndex]
		m.state = previewView
	case "k", "up":
		if m.listExpandedIndex > 0 {
			m.listExpandedIndex--
		}
	case "j", "down":
		if m.listExpandedIndex < len(m.programs[m.listIndex].Files)-1 {
			m.listExpandedIndex++
		}
	case "esc":
		m.state = listView
		m.programs[m.listIndex].Expanded = false
	case "q":
		return m, tea.Quit
	}

	return m, nil

}
