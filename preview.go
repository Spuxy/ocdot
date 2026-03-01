package main

import (
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

func (m model) UpdatePreview(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}

	switch key.String() {
	case "k", "up":
		var cmd tea.Cmd
		if m.PreviewModel.Offset > 0 {
			m.PreviewModel.Offset--
		}
		m.PreviewModel.ViewPort, cmd = m.PreviewModel.ViewPort.Update(msg)
		return m, cmd
	case "j", "down":
		var cmd tea.Cmd

		content, err := os.ReadFile(m.PreviewModel.File.Path)
		if err != nil {
			// TODO: better handling
			panic(err)
		}
		sl := strings.Split(string(content), "\n")
		if m.PreviewModel.Offset+initialPreviewBuffer >= len(sl) {
			m.PreviewModel.Offset = len(sl) - initialPreviewBuffer
		} else {
			m.PreviewModel.Offset++
		}

		m.PreviewModel.ViewPort, cmd = m.PreviewModel.ViewPort.Update(msg)

		return m, cmd
	case "esc":
		m.PreviewModel.IsEnabled = false
	case "q":
		return m, tea.Quit
	}

	return m, nil
}
