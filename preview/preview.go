package preview

import (
	"github.com/Spuxy/ocdot/file"
	"github.com/charmbracelet/bubbles/viewport"
)

type Model struct {
	IsEnabled bool
	Height    int
	Width     int
	ViewPort  viewport.Model

	File    file.File
	Content string
	Offset  int
}
