package main

import (
	"fmt"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	listView = iota
	expandedView
)

type model struct {
	programs    []Program
	tableModel  table.Model
	selectedRow int // legacy, not needed, cursor used
	state       int
	listIndex   int
}

func NewModel(programs []Program) model {
	columns := []table.Column{
		{Title: "Name", Width: 36},
		{Title: "Count", Width: 12},
		{Title: "Sync", Width: 6},
	}
	rows := buildVisibleRows(programs)

	tbl := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithFocused(true),
		table.WithHeight(16),
	)
	tbl.SetStyles(table.DefaultStyles())
	return model{
		programs:   programs,
		tableModel: tbl,
		state:      0,
		listIndex:  0,
	}
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch m.state {
		case listView:
			switch msg.String() {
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
				}
				m.tableModel.SetRows(buildVisibleRows(m.programs))
			}
		}
	}
	m.tableModel, cmd = m.tableModel.Update(msg)
	return m, cmd
}

func (m model) View() string {
	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("205")).
		Render("Dotfile Sync Table — Rollout Groups")
	status := "↑/↓: Move, Enter/Space: Expand/Collapse, q: Quit"

	return fmt.Sprintf(
		"%s\n\n%s\n\n%s\n",
		title,
		m.tableModel.View(),
		status,
	)
}
