package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	listView = iota
	expandedView
	previewView
)

type model struct {
	programs    []Program
	selectedRow int // legacy, not needed, cursor used
	state       int

	listIndex         int
	listExpandedIndex int

	termWidth  int
	termHeight int

	filePreview       string
	filePreviewOffset int

	rightView          viewport.Model
	isRightViewFocused bool

	listView              list.Model
	isLeftListViewFocused bool
}

func NewModel(programs []Program) model {
	columns := []table.Column{
		{Title: "Name", Width: 36},
		{Title: "Count", Width: 12},
		{Title: "Sync", Width: 6},
	}

	tbl := table.New(
		table.WithColumns(columns),
		table.WithFocused(true),
		table.WithHeight(16),
	)
	tbl.SetStyles(table.DefaultStyles())
	return model{
		programs:  programs,
		state:     0,
		listIndex: 0,
	}
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.termWidth = msg.Width
		m.termHeight = msg.Height
	case tea.KeyMsg:
		switch m.state {
		case listView:
			switch msg.String() {
			case "right":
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
					m.state = expandedView
				}
			}
		case expandedView:
			switch msg.String() {
			case "left":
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
		}
	}
	return m, nil
}

func (m model) View() string {
	// title := lipgloss.NewStyle().
	// 	Bold(true).
	// 	Foreground(lipgloss.Color("205")).
	// 	Render("Dotfile Sync Table — Rollout Groups")
	// status := "↑/↓: Move, Enter/Space: Expand/Collapse, q: Quit"

	// --- 1. Define the Styles (Gruvbox-ish) ---
	orange := lipgloss.Color("#fabd2f")

	// widthPerBox := (m.termWidth / 2) - 3
	// heightPerBox := (m.termHeight - 2)

	totalHeight := m.termHeight - 2
	leftWidth := int(float64(m.termWidth) * 0.3)
	rightWidth := m.termWidth - leftWidth - 2 // Remaining space

	// Style for the left box (The List)
	leftBoxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(orange).
		Width(leftWidth).
		Height(totalHeight).
		Padding(1)

	// Style for the right box (The How-To)
	rightBoxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(orange).
		Width(rightWidth).
		Height(totalHeight).
		Padding(1)

	// --- 2. Build the Left Content (Your existing logic) ---
	var leftContent strings.Builder

	for i := range m.programs {
		var arrow string
		style := lipgloss.NewStyle()

		prog := m.programs[i] // Get pointer to modify in place

		if prog.Expanded {
			arrow = "▼"
		} else {
			arrow = "▶"
		}

		// Render the program line
		if m.state != expandedView {
			if m.programs[m.listIndex].Name == m.programs[i].Name {
				line := fmt.Sprintf("%s %s", arrow, prog.Name)
				leftContent.WriteString(style.Foreground(lipgloss.Color("21")).Render(line) + "\n")
			} else {
				line := fmt.Sprintf("%s %s", arrow, prog.Name)
				leftContent.WriteString(style.Render(line) + "\n")
			}
		}

		// Render files if expanded
		if m.state == expandedView {
			if prog.Expanded {
				for _, f := range prog.Files {
					if f.Filename == prog.Files[m.listExpandedIndex].Filename {

						selectedFile := prog.Files[m.listExpandedIndex].Path
						content, err := os.ReadFile(selectedFile)
						if err == nil {
							m.filePreview = string(content)
						} else {
							m.filePreview = "Error reading file..."
						}

						line := fmt.Sprintf("    %s  %s\n", f.Filename, f.Sync)
						leftContent.WriteString(style.Foreground(lipgloss.Color("31")).Render(line) + "\n")
					} else {
						line := fmt.Sprintf("    %s  %s\n", f.Filename, f.Sync)
						leftContent.WriteString(style.Render(line) + "\n")
					}
				}
			}
		}
	}

	// --- 3. Build the Right Content (The Dynamic Info) ---
	selected := m.programs[m.listIndex]

	// This replicates the "What does this do?" section from the image
	rightContent := lipgloss.JoinVertical(lipgloss.Left,
		lipgloss.NewStyle().Foreground(orange).Bold(true).Render("DETAILS: "+selected.Name),
		"",
		lipgloss.NewStyle().Italic(true).Faint(true).Render("Commands:"),
		"• stow "+selected.Name,
		"• git add .",
		"",
		lipgloss.NewStyle().Foreground(lipgloss.Color("205")).Render("Status:"),
		fmt.Sprintf("Total files: %d", len(selected.Files)),
		"",
		lipgloss.NewStyle().Foreground(lipgloss.Color("205")).Render("Preview:"),
		m.filePreview,
	)

	// --- 4. Join them together ---
	mainLayout := lipgloss.JoinHorizontal(
		lipgloss.Top,
		leftBoxStyle.Render(leftContent.String()),
		rightBoxStyle.Render(rightContent),
	)
	// Title and Status
	title := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205")).Render("DOTFILE MANAGER")
	help := lipgloss.NewStyle().Faint(true).Render("\n↑/↓: Move, Enter: Expand, q: Quit")

	return fmt.Sprintf("%s\n%s\n%s", title, mainLayout, help)
}
