package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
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

func main() {
	programs, err := ScanDotfiles()
	if err != nil {
		os.Exit(ErrScanFailed)
	}
	m := NewModel(programs)
	if _, err := tea.NewProgram(m, tea.WithAltScreen()).Run(); err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
}
