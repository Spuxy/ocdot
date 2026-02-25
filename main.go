package main

import (
	"fmt"
	"os"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	Debug         bool   = false
	VerboseOutput bool   = false
	AimedProgram  string = ""
)

const (
	DotfilesDir    string = "dot.files"
	ErrMissingHome int    = 339
	ErrUnknownDir  int    = 340
	ErrScanFailed  int    = 341
)

var IgnoredDirs []string = []string{".git"}

// step 2: visible rows calculation
func buildVisibleRows(programs []Program) []table.Row {
	var rows []table.Row
	for i := range programs {
		prog := &programs[i] // Get pointer to modify in place
		arrow := "▶"
		if prog.Expanded {
			arrow = "▼"
		}
		rows = append(rows, table.Row{
			lipgloss.NewStyle().Bold(true).Render(fmt.Sprintf("%s %s", arrow, prog.Name)),
			lipgloss.NewStyle().Faint(true).Render(fmt.Sprintf("(%d files)", len(prog.Files))),
			"", // program name
		})
		if prog.Expanded {
			for _, f := range prog.Files {
				dotfile := "  " + f.Filename // indent
				sync := f.Sync
				rows = append(rows, table.Row{
					dotfile, "", sync,
				})
			}
		}
	}
	return rows
}

func main() {
	programs, err := ScanDotfiles()
	if err != nil {
		os.Exit(ErrScanFailed)
	}
	m := NewModel(programs)
	if _, err := tea.NewProgram(m).Run(); err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
}
