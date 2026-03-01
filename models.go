package main

import "github.com/Spuxy/ocdot/file"

type ConfigFile struct {
	Path string `yaml:"path"`
}

// Find all dotfile entries

type Program struct {
	Name     string
	Files    []file.File
	Expanded bool
}
