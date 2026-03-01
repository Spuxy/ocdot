package main

import (
	"bytes"

	"github.com/alecthomas/chroma/v2/formatters"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
)

func highlight(filename, contents string) string {
	// 1. Determine the language from the filename
	lexer := lexers.Match(filename)
	if lexer == nil {
		lexer = lexers.Analyse(contents)
		if lexer == nil {
			lexer = lexers.Fallback
		}
	}

	// 2. Choose a theme (e.g., "monokai", "gruvbox", "dracula")
	style := styles.Get("monokai")
	if style == nil {
		style = styles.Fallback
	}

	// 3. Use the terminal256 formatter (Bubble Tea handles these codes perfectly)
	formatter := formatters.Get("terminal256")
	if formatter == nil {
		formatter = formatters.Fallback
	}

	// 4. Tokenize and format
	iterator, err := lexer.Tokenise(nil, contents)
	if err != nil {
		return contents
	}

	var buf bytes.Buffer
	err = formatter.Format(&buf, style, iterator)
	if err != nil {
		return contents
	}

	return buf.String()
}
