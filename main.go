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
)

const DEBUG bool = false
const VERBOSE_OUTPUT bool = false
const AIMED_PROGRAM string = ""

const DOTFILES_DIR string = "dot.files.bak"
const ERR_MISSING_HOME int = 339
const ERR_UNKNOWN_DIR int = 340
const ERR_SCAN_FAILED int = 341

var IGNORED_DIRS []string = []string{".git"}

// Find all dotfile entries
type File struct {
	Program  string
	Filename string
	Sync     string
}

func GetDotfilesPath() string {
	env_home, ok := os.LookupEnv("HOME")
	if !ok {
		os.Exit(ERR_MISSING_HOME)
	}
	return fmt.Sprintf("%v/%v", env_home, DOTFILES_DIR) // /home/filip.boye-kofi/dot.files.bak
}

func GetRealDotfileByFile(file string) string {
	env_home, ok := os.LookupEnv("HOME")
	if !ok {
		os.Exit(ERR_MISSING_HOME)
	}
	return fmt.Sprintf("%v/%v", env_home, file)
}

func ScanDotfiles() ([]table.Row, error) {
	var files []File

	dirs, err := os.ReadDir(GetDotfilesPath())
	if err != nil {
		os.Exit(ERR_UNKNOWN_DIR)
	}

	for i := 0; i < len(dirs); i++ {
		// Skip .git folder, its not part of dotfiles
		isIgnored := false
		for _, v := range IGNORED_DIRS {
			if dirs[i].Name() == v {
				isIgnored = true
				continue
			}
		}

		if isIgnored {
			if VERBOSE_OUTPUT {
				fmt.Printf("SKIP ignoring dir: %v", dirs[i].Name())
			}
			continue
		}

		if DEBUG {
			fmt.Println("Program ", dirs[i])
		}

		// var realPath string
		var programName string = dirs[i].Name()                                                    // Kvantum/
		var dotfiles_program_path string = fmt.Sprintf("%v/%v", GetDotfilesPath(), dirs[i].Name()) // /home/filip.boye-kofi/dot.files.bak/Kvantum/

		if AIMED_PROGRAM != "" && programName != AIMED_PROGRAM {
			continue
		}

		err := filepath.WalkDir(dotfiles_program_path, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}

			trimedShit := strings.TrimPrefix(path, fmt.Sprintf("%v/", dotfiles_program_path))
			if trimedShit == dotfiles_program_path {
				if DEBUG {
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
				files = append(files, dotfileEntry)

				if VERBOSE_OUTPUT {
					fmt.Printf("File: %v \t Sync:🟥 \n", trimedShit)
				}
				return nil
			}

			if realFile.IsDir() {
				if DEBUG {
					fmt.Println("SKIP: we dont care about folders but files")
				}
				return nil
			}

			// FIX: i need to distinguish if its symlinked or there is just file because:
			// if its just file, then the file is not versioned
			// GNU stow does not create symlinks in sub-files, just parent dirs

			if VERBOSE_OUTPUT {
				fmt.Printf("File %v really exists in system\n", realFile.Name())
				fmt.Printf("Name: %v, Is File?: %v, Mode: %v\n", realFile.Name(), !realFile.IsDir())
				fmt.Println("Trimed: ", trimedShit)
				fmt.Println("=============================")
				fmt.Printf("File: %v \t Sync:🟩 \n", realFile.Name())
			}

			dotfileEntry.Filename = realFile.Name()
			dotfileEntry.Sync = "🟩"
			files = append(files, dotfileEntry)

			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	rows := []table.Row{}

	for _, v := range files {
		rows = append(rows, table.Row{v.Program, v.Filename, v.Sync})

	}

	return rows, nil

}

type model struct {
	table table.Model
}

func NewModel(rows []table.Row) model {
	columns := []table.Column{
		{Title: "Program", Width: 14},
		{Title: "Dotfile", Width: 28},
		{Title: "Sync", Width: 6},
	}
	t := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithFocused(true),
	)
	t.SetStyles(table.DefaultStyles())

	return model{table: t}
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

func (m model) View() string {
	title := lipgloss.NewStyle().Bold(true).Render("Dotfile Sync Table")
	return fmt.Sprintf("%s\n\n%s\n\nPress q to quit.", title, m.table.View())
}

func main() {

	files, err := ScanDotfiles()
	if err != nil {
		os.Exit(ERR_SCAN_FAILED)
	}
	m := NewModel(files)
	if _, err := tea.NewProgram(m).Run(); err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}

}
