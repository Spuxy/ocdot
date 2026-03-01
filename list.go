package main

import (
	tea "github.com/charmbracelet/bubbletea"
)

func (m model) UpdateList(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}

	switch key.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "k", "up":
		if m.listIndex > 0 {
			m.listIndex--
		}
	case "j", "down":
		if m.listIndex < len(m.programs)-1 {
			m.listIndex++
		}
	case "enter", " ":
		if m.programs[m.listIndex].Expanded {
			m.programs[m.listIndex].Expanded = false
		} else {
			m.programs[m.listIndex].Expanded = true
			m.SelectedProgram = m.programs[m.listIndex]
			m.state = expandedView
		}
	}

	return m, nil
}
