// Port of ref/rich/examples/highlighter.py
//
// This example demonstrates a simple text highlighter.
package main

import rich "github.com/chhongzh/go-rich"

// EmailHighlighter applies a style to anything that looks like an email.
type EmailHighlighter struct {
	*rich.RegexHighlighter
}

// NewEmailHighlighter mirrors the EmailHighlighter class in highlighter.py.
func NewEmailHighlighter() *EmailHighlighter {
	return &EmailHighlighter{
		RegexHighlighter: rich.NewRegexHighlighter(
			[]string{`(?P<email>[\w-]+@([\w-]+\.)+[\w-]+)`},
			"example.",
		),
	}
}

func main() {
	theme := rich.NewTheme(map[string]string{"example.email": "bold magenta"})
	console := rich.NewConsole(
		rich.WithHighlighter(NewEmailHighlighter()),
		rich.WithTheme(theme),
	)

	console.Print("Send funds to money@example.org")
}
