package main

type ConfigFile struct {
	Path string `yaml:"path"`
}

// Find all dotfile entries
type File struct {
	Program  string
	Filename string
	Sync     string
	Path     string
}

type Program struct {
	Name     string
	Files    []File
	Expanded bool
}
