package main

import (
	"bufio"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

func Log(text string) {
	f, err := os.OpenFile("ocdot.log", os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		panic(err)
	}

	defer f.Close()

	w := bufio.NewWriter(f)

	_, err = w.WriteString(text)
	if err != nil {
		panic(err)
	}

	err = w.Flush()
	if err != nil {
		fmt.Println("Error flushing buffer:", err)
		return
	}
}

func LogIt(text string) {
	f, err := tea.LogToFile("debug.log", "debug")
	if err != nil {
		fmt.Println("fatal:", err)
		os.Exit(1)
	}
	defer f.Close()

	f.WriteString(text + "\n")
}
