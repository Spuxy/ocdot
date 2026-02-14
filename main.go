package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"gopkg.in/yaml.v2"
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

type ConfigFile struct {
	Path string `yaml:"path"`
}

// Find all dotfile entries
type File struct {
	Program  string
	Filename string
	Sync     string
}

type Program struct {
	Name     string
	Files    []File
	Expanded bool
}

func GetDotfilesPath() string {
	configHome, ok := os.LookupEnv("XDG_CONFIG_HOME")
	if !ok {
		os.Exit(ErrMissingHome)
	}

	f, err := os.OpenFile(fmt.Sprintf("%s/ocdot/%s", configHome, "config.yaml"), os.O_RDONLY, 0o644)
	if err != nil {
		// TODO: better then ErrMissingHome
		os.Exit(ErrMissingHome)
	}

	config := ConfigFile{}
	encoderYaml := yaml.NewDecoder(f)
	err = encoderYaml.Decode(&config)
	if err != nil {
		fmt.Println("Error encoding YAML:", err)
		os.Exit(1)
	}

	if config.Path == "" {
		os.Exit(ErrMissingHome)
	}

	return config.Path
}

func GetRealDotfileByFile(file string) string {
	envHome, ok := os.LookupEnv("HOME")
	if !ok {
		os.Exit(ErrMissingHome)
	}
	return fmt.Sprintf("%v/%v", envHome, file)
}

func ScanDotfiles() ([]Program, error) {
	grouped := make(map[string][]File)
	var programOrder []string // Track order of programs

	dirs, err := os.ReadDir(GetDotfilesPath())
	if err != nil {
		os.Exit(ErrUnknownDir)
	}

	for i := 0; i < len(dirs); i++ {
		// Skip .git folder, its not part of dotfiles
		isIgnored := false
		for _, v := range IgnoredDirs {
			if dirs[i].Name() == v {
				isIgnored = true
				continue
			}
		}

		if isIgnored {
			if VerboseOutput {
				fmt.Printf("SKIP ignoring dir: %v", dirs[i].Name())
			}
			continue
		}

		if Debug {
			fmt.Println("Program ", dirs[i])
		}

		var programName string = dirs[i].Name()                                                    // Kvantum/
		var dotfiles_program_path string = fmt.Sprintf("%v/%v", GetDotfilesPath(), dirs[i].Name()) // /home/filip.boye-kofi/dot.files.bak/Kvantum/

		if AimedProgram != "" && programName != AimedProgram {
			continue
		}

		// Track program order on first encounter
		if _, exists := grouped[programName]; !exists {
			programOrder = append(programOrder, programName)
		}

		err := filepath.WalkDir(dotfiles_program_path, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}

			trimedShit := strings.TrimPrefix(path, fmt.Sprintf("%v/", dotfiles_program_path))
			if trimedShit == dotfiles_program_path {
				if Debug {
					fmt.Println("SKIP: trimedShit is same as program", programName)
				}
				return nil
			}

			// init empty struct
			dotfileEntry := struct {
				Program  string
				Filename string
				Sync     string
			}{
				Program: programName,
			}

			realFile, err := os.Stat(GetRealDotfileByFile(trimedShit))
			if err != nil {
				dotfileEntry.Sync = "🟥"
				dotfileEntry.Filename = trimedShit

				if VerboseOutput {
					fmt.Printf("File: %v \t Sync:🟥 \n", trimedShit)
				}
				return nil
			}

			if realFile.IsDir() {
				if Debug {
					fmt.Println("SKIP: we dont care about folders but files")
				}
				return nil
			}

			// FIX: i need to distinguish if its symlinked or there is just file because:
			// if its just file, then the file is not versioned
			// GNU stow does not create symlinks in sub-files, just parent dirs

			if VerboseOutput {
				fmt.Printf("File %v really exists in system\n", realFile.Name())
				fmt.Printf("Name: %v, Is File?: %v, Mode: %v\n", realFile.Name(), !realFile.IsDir())
				fmt.Println("Trimed: ", trimedShit)
				fmt.Println("=============================")
				fmt.Printf("File: %v \t Sync:🟩 \n", realFile.Name())
			}

			dotfileEntry.Filename = realFile.Name()
			dotfileEntry.Sync = "🟩"
			// files = append(files, dotfileEntry)
			grouped[programName] = append(grouped[programName], dotfileEntry)

			return nil
		})
		if err != nil {
			return nil, err
		}
	}

	// Convert map to ordered slice of Programs
	programs := make([]Program, 0, len(programOrder))
	for _, progName := range programOrder {
		programs = append(programs, Program{
			Name:     progName,
			Files:    grouped[progName],
			Expanded: false,
		})
	}

	return programs, nil
}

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
			"",
			"programheader", // magic marker for program line
			prog.Name,       // program name
		})
		if prog.Expanded {
			for _, f := range prog.Files {
				dotfile := "  " + f.Filename // indent
				sync := f.Sync
				rows = append(rows, table.Row{
					dotfile, "", sync, "filerow", prog.Name,
				})
			}
		}
	}
	return rows
}

type model struct {
	programs    []Program
	tableModel  table.Model
	selectedRow int // legacy, not needed, cursor used
}

func NewModel(programs []Program) model {
	columns := []table.Column{
		{Title: "Name", Width: 36},
		{Title: "Count", Width: 12},
		{Title: "Sync", Width: 6},
		{Title: "", Width: 0}, // hidden col: "programheader" or "filerow"
		{Title: "", Width: 0}, // hidden col: program name for lookup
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
	}
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "enter", " ":
			cursor := m.tableModel.Cursor()
			if cursor < len(m.tableModel.Rows()) &&
				m.tableModel.Rows()[cursor][3] == "programheader" {
				progName := m.tableModel.Rows()[cursor][4]
				// Find and toggle the program's Expanded state
				for i := range m.programs {
					if m.programs[i].Name == progName {
						m.programs[i].Expanded = !m.programs[i].Expanded
						break
					}
				}
				m.tableModel.SetRows(buildVisibleRows(m.programs))
				// preserve cursor within same program, if possible
				m.tableModel.SetCursor(cursor)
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
