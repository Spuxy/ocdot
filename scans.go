package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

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
