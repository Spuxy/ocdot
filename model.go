package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/Spuxy/ocdot/preview"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/table"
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

	PreviewModel preview.Model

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

	previewModel := preview.Model{}

	return model{
		programs:     programs,
		PreviewModel: previewModel,
		state:        0,
		listIndex:    0,
	}
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		switch m.state {
		case previewView:
			m.PreviewModel.Height = msg.Height
			m.PreviewModel.Width = msg.Width
		case listView:
			m.termWidth = msg.Width
			m.termHeight = msg.Height
		}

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
					m.state = expandedView
				}
			}
		case expandedView:
			switch m.PreviewModel.IsEnabled {
			case true:
				switch msg.String() {
				case "k", "up":
					var cmd tea.Cmd
					m.PreviewModel.FilePreviewOffset--
					m.PreviewModel.ViewPort, cmd = m.PreviewModel.ViewPort.Update(msg)
					return m, cmd
				case "j", "down":
					var cmd tea.Cmd
					m.PreviewModel.FilePreviewOffset++
					m.PreviewModel.ViewPort, cmd = m.PreviewModel.ViewPort.Update(msg)
					return m, cmd
				case "esc":
					m.PreviewModel.IsEnabled = false
				case "q":
					return m, tea.Quit
				}
			case false:
				switch msg.String() {
				case "right":
					m.PreviewModel.IsEnabled = true
					// m.state = previewView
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

	leftWidth = 100
	rightWidth = 100
	totalHeight = 30

	// Style for the left box (The List)
	leftBoxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(orange).
		Width(leftWidth).
		Height(totalHeight).
		Padding(3).
		Margin(1)

	// Style for the right box (The How-To)
	rightBoxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(orange).
		Width(rightWidth).
		Height(totalHeight - 10).
		Padding(3).
		Margin(1)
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
							wtf := strings.SplitAfter(string(content), "\n")
							if len(wtf) <= 20 {
								wtf = wtf[0:]
							} else {
								wtf = wtf[m.PreviewModel.FilePreviewOffset : m.PreviewModel.FilePreviewOffset+10]
							}
							m.PreviewModel.FilePreview = strings.Join(wtf, "")
						} else {
							m.PreviewModel.FilePreview = "Error reading file..."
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
		m.PreviewModel.FilePreview,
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
