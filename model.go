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

const (
	initialPreviewBuffer int = 30
	initialListBuffer    int = 50
)

type model struct {
	programs        []Program
	SelectedProgram Program
	selectedRow     int // legacy, not needed, cursor used
	state           int

	listIndex         int
	listExpandedIndex int

	TermWidth  int
	TermHeight int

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
	// Getting actual size
	if v, ok := msg.(tea.WindowSizeMsg); ok {
		m.TermHeight = v.Height
		m.TermWidth = v.Width
	}

	switch m.state {
	case listView:
		return m.UpdateList(msg)
	case expandedView:
		return m.UpdateExpanded(msg)
	case previewView:
		return m.UpdatePreview(msg)
	}
	return m, nil
}

func (m model) View() string {
	orange := lipgloss.Color("#fabd2f")

	totalHeight := m.TermHeight - 20
	leftWidth := int(float64(m.TermWidth) * 0.3)
	rightWidth := m.TermWidth - leftWidth - 10 // Remaining space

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
		Height(totalHeight).
		Padding(3).
		Margin(1)
	// --- 2. Build the Left Content (Your existing logic) ---
	var leftContent strings.Builder
	columns := []table.Column{
		{Title: "Filename", Width: 15},
		{Title: "Sync", Width: 10},
	}
	var rows []table.Row

	for i := range m.programs {
		var arrow string
		style := lipgloss.NewStyle()

		prog := m.programs[i] // Get pointer to modify in place

		if prog.Expanded {
			arrow = "▼"
		} else {
			arrow = "▶"
		}

		// Render the list
		if m.state == listView {
			if m.programs[m.listIndex].Name == m.programs[i].Name {
				line := fmt.Sprintf("%s %s", arrow, prog.Name)
				leftContent.WriteString(style.Foreground(lipgloss.Color("35")).Render(line) + "\n")
			} else {
				line := fmt.Sprintf("%s %s", arrow, prog.Name)
				leftContent.WriteString(style.Render(line) + "\n")
			}
		}

		// Renders list and file content
		if m.state == expandedView || m.state == previewView {
			if prog.Expanded {
				for _, f := range prog.Files[m.listExpandedIndex : m.listExpandedIndex+initialListBuffer] {
					if f.Filename == prog.Files[m.listExpandedIndex].Filename {

						selectedFile := prog.Files[m.listExpandedIndex].Path
						content, err := os.ReadFile(selectedFile)
						if err == nil {
							lines := strings.SplitAfter(string(content), "\n")

							if len(lines[m.PreviewModel.Offset:]) < initialPreviewBuffer {
								lines = lines[m.PreviewModel.Offset:]
							} else {
								lines = lines[m.PreviewModel.Offset : m.PreviewModel.Offset+initialPreviewBuffer-1]
							}

							content := strings.Join(lines, "")

							m.PreviewModel.Content = highlight(selectedFile, content)
						} else {
							m.PreviewModel.Content = "Error reading file..."
						}

						// line := fmt.Sprintf("%s\t%s\n", f.Filename, f.Sync)
						// leftContent.WriteString(style.Foreground(lipgloss.Color("31")).Background(lipgloss.Color("14")).Render(line))
						rows = append(rows, table.Row{f.Filename, f.Sync})
					} else {
						// line := fmt.Sprintf("%s\t%s\n", f.Filename, f.Sync)
						// leftContent.WriteString(style.Foreground(lipgloss.Color("3")).Render(line))
						rows = append(rows, table.Row{f.Filename, f.Sync})
					}
				}
			}
		}
	}

	if m.state == expandedView || m.state == previewView {
		t := table.New(
			table.WithColumns(columns),
			table.WithRows(rows),
			table.WithFocused(true),
			table.WithHeight(initialListBuffer),
			table.WithWidth(42),
		)
		s := table.DefaultStyles()
		s.Header = s.Header.
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(lipgloss.Color("240")).
			BorderBottom(true).
			Bold(false)
		s.Selected = s.Selected.
			Foreground(lipgloss.Color("229")).
			Background(lipgloss.Color("57")).
			Bold(false)
		t.SetStyles(s)
		leftContent.WriteString(t.View())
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
		m.PreviewModel.Content,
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
